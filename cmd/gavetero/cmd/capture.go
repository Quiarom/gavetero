// Package cmd: the capture subcommand.
//
// `gvt capture [host]` is a strictly read-only, 1-command wizard that
// gathers unauthenticated HTTP/HTTPS fingerprints and UPnP IGD metadata
// from a local router, scrubs secrets/cookies/MACs/SSIDs/tokens/public
// IPs with internal/lab/sanitize, and writes a compact JSON bundle that
// users can safely attach to a GitHub "New Router Support" issue without
// writing Go code.
package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/Quiarom/gavetero/internal/adapters/upnpigd"
	"github.com/Quiarom/gavetero/internal/lab/sanitize"
	"github.com/spf13/cobra"
)

const (
	captureMaxReadBytes    = 2 << 20 // 2 MiB hard read cap per response
	captureMaxSnippetBytes = 16 << 10
	captureIssueURL        = "https://github.com/Quiarom/gavetero/issues/new?template=router_capture.yml"
)

var (
	captureProbePaths = []string{
		"/",
		"/login.htm",
		"/webpages/login.html",
		"/data/user_lang.json",
		"/Main_Login.asp",
		"/html/index.html",
	}

	captureSafeHeaders = []string{
		"Content-Type",
		"Server",
		"Location",
		"X-Frame-Options",
	}

	captureBearerRe       = regexp.MustCompile(`(?i)Bearer\s+[A-Za-z0-9._\-+/=]{8,}`)
	captureSensitiveKVRe  = regexp.MustCompile(`(?i)("(?:salt|nonce|csrf|token|session|sessionId|cookie|secret|apiKey|authToken)")\s*:\s*"([^"]*)"`)
	captureSensitiveEqRe  = regexp.MustCompile(`(?i)\b(salt|nonce|csrf|token|session|sessionId|cookie|secret|apiKey|authToken)=([^&\s"'<>]+)`)
	captureIPv4Re         = regexp.MustCompile(`\b(\d{1,3}(?:\.\d{1,3}){3})\b`)
	captureFilenameSafeRe = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)
)

type captureOptions struct {
	Host    string
	Output  string
	Scheme  string
	Timeout time.Duration
}

type capturedProbe struct {
	Path        string            `json:"path"`
	StatusCode  int               `json:"status_code,omitempty"`
	Headers     map[string]string `json:"headers,omitempty"`
	BodySnippet string            `json:"body_snippet,omitempty"`
	Truncated   bool              `json:"truncated,omitempty"`
	Error       string            `json:"error,omitempty"`
}

type captureBundle struct {
	SchemaVersion string          `json:"schema_version"`
	GaveteroVer   string          `json:"gavetero_version"`
	CapturedAt    string          `json:"captured_at"`
	TargetHost    string          `json:"target_host"`
	FamilyHint    string          `json:"family_hint,omitempty"`
	ManagementUI  string          `json:"management_ui,omitempty"`
	UPnPIGD       string          `json:"upnp_igd,omitempty"`
	UPnPXML       string          `json:"upnp_description_xml,omitempty"`
	Endpoints     []capturedProbe `json:"endpoints"`
	RedactionNote string          `json:"redaction_note"`
}

func newCaptureCmd() *cobra.Command {
	opts := captureOptions{
		Timeout: 4 * time.Second,
	}

	cmd := &cobra.Command{
		Use:   "capture [host]",
		Short: "Create a sanitized fingerprint capture for adding new router support",
		Long: `Collect strictly read-only, unauthenticated HTTP/HTTPS fingerprints
and UPnP IGD description metadata from your local router, automatically
redact sensitive values (passwords, cookies, MAC addresses, SSIDs,
session tokens, and public IPs), and write a compact JSON bundle.

Attach the generated file to a "New Router Support" GitHub issue so
Gavetero can add full read-only support for your router model without
you having to write Go code.

Only private LAN (RFC1918) and loopback addresses are allowed.`,
		Example: `  gvt capture
  gvt capture 192.168.0.1
  gvt capture 192.168.1.1 --output my-archer.json
  gvt capture 192.168.1.1 --output -`,
		RunE: func(cmd *cobra.Command, args []string) error {
			target := opts.Host
			if target == "" && len(args) > 0 {
				target = args[0]
			}
			if target == "" {
				gw, err := defaultGateway()
				if err == nil {
					target = strings.TrimSuffix(gw, " (use --host to override)")
				}
			}
			if target == "" {
				return errors.New("no host: pass your router IP as an argument or use --host")
			}
			opts.Host = target
			return runCapture(cmd.Context(), cmd.OutOrStdout(), cmd.ErrOrStderr(), opts)
		},
	}

	cmd.Flags().StringVar(&opts.Host, "host", "",
		"router address (default: system default gateway)")
	cmd.Flags().StringVarP(&opts.Output, "output", "o", "",
		"output file path (use '-' for stdout; default: gavetero-capture-<host>.json)")
	cmd.Flags().StringVar(&opts.Scheme, "scheme", "",
		"force scheme (http or https; default: auto-detect)")
	cmd.Flags().DurationVar(&opts.Timeout, "timeout", 4*time.Second,
		"per-request timeout")
	return cmd
}

func runCapture(ctx context.Context, stdout, stderr io.Writer, opts captureOptions) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if !isPrivateOrLoopbackHost(opts.Host) {
		return fmt.Errorf("capture refuses non-private host %q (only RFC1918 LAN and loopback addresses are allowed)", opts.Host)
	}

	baseURL, err := resolveCaptureBaseURL(opts.Host, opts.Scheme)
	if err != nil {
		return err
	}

	bundle := collectSanitizedCapture(ctx, opts.Host, baseURL, opts.Timeout, true)
	payload, err := encodeCaptureBundle(bundle)
	if err != nil {
		return fmt.Errorf("encode capture bundle: %w", err)
	}

	if opts.Output == "-" {
		_, err = stdout.Write(payload)
		if err != nil {
			return err
		}
		fmt.Fprintf(stderr, "\nCaptured %d endpoint(s). Review before sharing, then paste into:\n  %s\n",
			len(bundle.Endpoints), captureIssueURL)
		return nil
	}

	outPath := opts.Output
	if outPath == "" {
		safeHost := captureFilenameSafeRe.ReplaceAllString(opts.Host, "-")
		safeHost = strings.Trim(safeHost, "-")
		if safeHost == "" {
			safeHost = "router"
		}
		outPath = fmt.Sprintf("gavetero-capture-%s.json", safeHost)
	}
	if err := os.WriteFile(outPath, payload, 0o600); err != nil {
		return fmt.Errorf("write capture file %s: %w", outPath, err)
	}

	fmt.Fprintf(stdout, "Gavetero Capture\n")
	fmt.Fprintf(stdout, "================\n\n")
	fmt.Fprintf(stdout, "  target:      %s\n", bundle.TargetHost)
	if bundle.FamilyHint != "" {
		fmt.Fprintf(stdout, "  family hint: %s (%s)\n", bundle.FamilyHint, bundle.ManagementUI)
	}
	if bundle.UPnPIGD != "" {
		fmt.Fprintf(stdout, "  UPnP IGD:    %s\n", bundle.UPnPIGD)
	}
	fmt.Fprintf(stdout, "  endpoints:   %d captured (read-only GET, sanitized)\n", len(bundle.Endpoints))
	fmt.Fprintf(stdout, "  saved to:    %s (%d bytes, mode 0600)\n\n", outPath, len(payload))
	fmt.Fprintf(stdout, "Next steps:\n")
	fmt.Fprintf(stdout, "  1. Skim %s to confirm nothing personal remains (secrets, cookies, MACs, SSIDs, and public IPs were auto-redacted).\n", outPath)
	fmt.Fprintf(stdout, "  2. Open a 'New Router Support' issue and attach or paste the file:\n")
	fmt.Fprintf(stdout, "     %s\n", captureIssueURL)
	return nil
}

func resolveCaptureBaseURL(host, scheme string) (string, error) {
	scheme = strings.ToLower(strings.TrimSpace(scheme))
	if scheme != "" {
		if scheme != "http" && scheme != "https" {
			return "", fmt.Errorf("unsupported --scheme %q (use http or https)", scheme)
		}
		return fmt.Sprintf("%s://%s", scheme, host), nil
	}

	// If the caller supplied an explicit host:port (e.g. 127.0.0.1:8080),
	// default to http without trying :80/:443.
	if _, _, err := net.SplitHostPort(host); err == nil {
		return "http://" + host, nil
	}

	if conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, "80"), 2*time.Second); err == nil {
		conn.Close()
		return "http://" + host, nil
	}
	if conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, "443"), 2*time.Second); err == nil {
		conn.Close()
		return "https://" + host, nil
	}
	return "http://" + host, nil
}

func collectSanitizedCapture(ctx context.Context, host, baseURL string, timeout time.Duration, discoverUPnP bool) captureBundle {
	if timeout <= 0 {
		timeout = 4 * time.Second
	}
	client := &http.Client{
		Timeout: timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	probe := probeRouterBaseURL(host, baseURL)
	bundle := captureBundle{
		SchemaVersion: "1",
		GaveteroVer:   version,
		CapturedAt:    time.Now().UTC().Format(time.RFC3339),
		TargetHost:    host,
		FamilyHint:    probe.FamilyHint,
		ManagementUI:  probe.ManagementUI,
		RedactionNote: "Captured read-only (unauthenticated GET). Cookies, passwords, tokens, MACs, SSIDs, and public IPs were automatically redacted; please review before sharing publicly.",
	}

	for _, path := range captureProbePaths {
		cp := fetchSanitizedEndpoint(ctx, client, baseURL, path)
		bundle.Endpoints = append(bundle.Endpoints, cp)
	}

	if discoverUPnP {
		upnpCtx, cancel := context.WithTimeout(ctx, 2500*time.Millisecond)
		defer cancel()
		if descURL, ok := upnpigd.Discover(upnpCtx, host); ok {
			bundle.UPnPIGD = sanitizeCaptureText(descURL)
			if xmlBody, ok := fetchSanitizedRawURL(upnpCtx, client, descURL); ok {
				bundle.UPnPXML = xmlBody
			}
		}
	}

	return bundle
}

func fetchSanitizedEndpoint(ctx context.Context, client *http.Client, baseURL, path string) capturedProbe {
	out := capturedProbe{Path: path}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+path, nil)
	if err != nil {
		out.Error = sanitizeCaptureText(err.Error())
		return out
	}
	resp, err := client.Do(req)
	if err != nil {
		out.Error = sanitizeCaptureText(err.Error())
		return out
	}
	defer resp.Body.Close()

	out.StatusCode = resp.StatusCode
	headers := make(map[string]string)
	for _, name := range captureSafeHeaders {
		if val := strings.TrimSpace(resp.Header.Get(name)); val != "" {
			headers[name] = sanitizeCaptureText(val)
		}
	}
	if len(headers) > 0 {
		out.Headers = headers
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, captureMaxReadBytes))
	if err != nil {
		out.Error = sanitizeCaptureText(err.Error())
		return out
	}
	cleaned := sanitizeCaptureText(string(raw))
	if len(cleaned) > captureMaxSnippetBytes {
		cleaned = cleaned[:captureMaxSnippetBytes]
		out.Truncated = true
	}
	out.BodySnippet = cleaned
	return out
}

func fetchSanitizedRawURL(ctx context.Context, client *http.Client, targetURL string) (string, bool) {
	u, err := url.Parse(targetURL)
	if err != nil || !isPrivateOrLoopbackHost(u.Host) {
		return "", false
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return "", false
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", false
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return "", false
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, captureMaxReadBytes))
	if err != nil {
		return "", false
	}
	cleaned := sanitizeCaptureText(string(raw))
	if len(cleaned) > captureMaxSnippetBytes {
		cleaned = cleaned[:captureMaxSnippetBytes]
	}
	return cleaned, true
}

// sanitizeCaptureText applies Gavetero's standard lab sanitizer plus
// extra capture-wizard redactions (Bearer tokens, sensitive JSON/query
// keys like salt/nonce/csrf/cookie, and public IPv4 addresses).
func sanitizeCaptureText(s string) string {
	if s == "" {
		return s
	}
	s = sanitize.Apply(s, sanitize.Default())
	s = captureBearerRe.ReplaceAllString(s, "Bearer <REDACTED_TOKEN>")
	s = captureSensitiveKVRe.ReplaceAllString(s, `$1:"<REDACTED_TOKEN>"`)
	s = captureSensitiveEqRe.ReplaceAllString(s, `$1=<REDACTED_TOKEN>`)
	s = redactPublicIPv4(s)
	return s
}

func redactPublicIPv4(s string) string {
	return captureIPv4Re.ReplaceAllStringFunc(s, func(match string) string {
		ip := net.ParseIP(match)
		if ip == nil {
			return match
		}
		v4 := ip.To4()
		if v4 == nil {
			return match
		}
		// Keep private LAN, loopback, link-local, unspecified, and subnet masks.
		if v4.IsPrivate() || v4.IsLoopback() || v4.IsLinkLocalUnicast() || v4.IsUnspecified() || v4[0] == 255 || v4[0] == 0 {
			return match
		}
		return "<PUBLIC_IP>"
	})
}

func isPrivateOrLoopbackHost(host string) bool {
	trimmed := strings.TrimSpace(host)
	if trimmed == "" {
		return false
	}
	if h, _, err := net.SplitHostPort(trimmed); err == nil {
		trimmed = h
	}
	trimmed = strings.Trim(trimmed, "[]")
	if strings.EqualFold(trimmed, "localhost") {
		return true
	}
	ip := net.ParseIP(trimmed)
	if ip == nil {
		return false
	}
	return ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast()
}

func encodeCaptureBundle(bundle captureBundle) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(bundle); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
