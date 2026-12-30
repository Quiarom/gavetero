// Package cmd: the detect subcommand. It tries to identify a
// router on the network (default gateway or --host) and report
// what Gavetero can observe about it, even when there is no
// specific adapter for the firmware.
//
// This is the user-facing path for "any modem/router", not
// just the WR841N. It does the best it can with what is
// available today:
//
//  1. If the host responds to the standard userRpm /login.htm
//     path with a router login page, we report a
//     TP-Link-class HTTP UI is reachable (heuristic; not a
//     positive identification).
//  2. We forward to the user the only thing we can really do
//     without a specific adapter: ask the user to add their
//     firmware to the adapter registry, or run with
//     ROUTER_CORE_BIN pointing at a local sidecar that knows
//     the firmware.
//
// Today, detect is honest: it tells the user what we know
// (HTTP UI reachable) and what we don't (adapter-specific
// observations).
package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/Quiarom/gavetero/internal/adapters/upnpigd"
	"github.com/spf13/cobra"
)

const (
	// Heuristic: many TP-Link firmwares (WR841N, Archer C6,
	// C20, C50) serve /login.htm or /userRpm/LoginRpm.htm
	// with a recognizable title. If the response is HTML and
	// the title contains the string "TP-LINK" or
	// "Wireless Router" we treat that as evidence of the
	// userRpm family. This is NOT a positive identification;
	// it is a hint to Gavetero that the userRpm recipe
	// (the only one we ship today) is worth trying.
	tplinkUserRpmProbePath = "/login.htm"
	tplinkUserRpmTimeout   = 3 * time.Second
	availableAdaptersList  = "tplinkwr841v8, sercomm, upnpigd"
)

func newDetectCmd() *cobra.Command {
	var host string
	var output string

	cmd := &cobra.Command{
		Use:   "detect [host]",
		Short: "Identify the router on the network",
		Long: `Probe the default gateway (or a host you pass) and
report what Gavetero can observe about it. Checks HTTP/HTTPS
management UI fingerprints and universal read-only UPnP IGD
availability so modern routers can be inspected even without a
vendor-specific adapter.`,
		Example: `  gvt detect
  gvt detect 192.168.0.1
  gvt detect --output json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			target := host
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
				return errors.New("no host: pass one as an argument or use --host")
			}
			return runDetect(cmd.OutOrStdout(), target, output)
		},
	}
	cmd.Flags().StringVar(&host, "host", "",
		"router address (default: system default gateway)")
	cmd.Flags().StringVar(&output, "output", "human",
		"output format: human, json")
	return cmd
}

func runDetect(stdout io.Writer, host, output string) error {
	probe := probeRouter(host)
	switch output {
	case "json":
		b, _ := json.MarshalIndent(probe, "", "  ")
		fmt.Fprintln(stdout, string(b))
	default:
		renderDetectHuman(stdout, host, probe)
	}
	return nil
}

// routerProbe is the user-facing summary of what Gavetero
// knows about a target host. The four states are the
// same vocabulary the HTTP API surface uses, so the
// output here is consistent with gvt inspect.
type routerProbe struct {
	Host             string   `json:"host"`
	Reachable        bool     `json:"reachable"`
	ManagementUI     string   `json:"management_ui,omitempty"`
	FamilyHint       string   `json:"family_hint,omitempty"`
	UPnPIGD          string   `json:"upnp_igd,omitempty"`
	AdapterAvailable string   `json:"adapter_available"`
	Recommended      []string `json:"recommended,omitempty"`
}

func attachUPnPRecommendation(probe *routerProbe, descURL string) {
	if descURL == "" {
		return
	}
	probe.Reachable = true
	probe.UPnPIGD = descURL
	rec := fmt.Sprintf("UPnP IGD detected: run `gvt inspect --live --upnp --host %s` (read-only, no router password required)", probe.Host)
	probe.Recommended = append([]string{rec}, probe.Recommended...)
}

func probeRouter(host string) routerProbe {
	probe := routerProbe{Host: host, AdapterAvailable: availableAdaptersList}
	// Basic reachability check on :80 / :443.
	scheme := "http"
	conn, err := net.DialTimeout("tcp", host+":80", 2*time.Second)
	if err != nil {
		// Try HTTPS on 443.
		conn, err = net.DialTimeout("tcp", host+":443", 2*time.Second)
		if err == nil {
			scheme = "https"
		}
	}
	if err == nil {
		conn.Close()
		probe = probeRouterBaseURL(host, fmt.Sprintf("%s://%s", scheme, host))
	}

	// Probe universal read-only UPnP IGD (bounded timeout).
	ctx, cancel := context.WithTimeout(context.Background(), 2500*time.Millisecond)
	defer cancel()
	if descURL, ok := upnpigd.Discover(ctx, host); ok {
		attachUPnPRecommendation(&probe, descURL)
	}
	return probe
}

func probeRouterBaseURL(host, baseURL string) routerProbe {
	probe := routerProbe{
		Host:             host,
		Reachable:        true,
		AdapterAvailable: availableAdaptersList,
	}
	client := &http.Client{Timeout: tplinkUserRpmTimeout}

	// 1. Check Sercomm gateway JSON endpoint (/data/user_lang.json).
	if body, ok := fetchProbeText(client, baseURL+"/data/user_lang.json"); ok {
		if strings.Contains(body, "fw_version") || strings.Contains(body, "encryption_key") || strings.Contains(body, "salt") {
			probe.ManagementUI = "Sercomm JSON gateway"
			probe.FamilyHint = "sercomm"
			probe.Recommended = []string{
				"Sercomm adapter is built-in (experimental): try `gvt inspect --live --host " + host + " --router-password-stdin`",
				"If your model differs, capture a sanitized fixture and open a 'New Router Support' issue on GitHub",
			}
			return probe
		}
	}

	// 2. Check modern TP-Link (Archer / Deco web UI) at /webpages/login.html or root.
	if body, ok := fetchProbeText(client, baseURL+"/webpages/login.html"); ok {
		if strings.Contains(body, "TP-Link") || strings.Contains(body, "TP-LINK") || strings.Contains(body, "su.min.js") || strings.Contains(body, "Archer") {
			probe.ManagementUI = "modern TP-Link web UI"
			probe.FamilyHint = "tplink-modern"
			probe.Recommended = []string{
				"Modern TP-Link (Archer/Deco) full adapter is on the roadmap — run `gvt capture " + host + "` to create a sanitized capture for GitHub Issue #3",
				"Meanwhile, try `gvt inspect` (built-in sample router) or `gvt mcp` with Claude/Cursor",
			}
			return probe
		}
	}

	// 3. Check classic TP-Link userRpm (/login.htm) and root fallback (/).
	text, ok := fetchProbeText(client, baseURL+tplinkUserRpmProbePath)
	if !ok {
		text, ok = fetchProbeText(client, baseURL+"/")
	}
	if !ok {
		return probe
	}

	lower := strings.ToLower(text)
	switch {
	case strings.Contains(lower, "archer") || (strings.Contains(lower, "tp-link") && strings.Contains(lower, "webpages")):
		probe.ManagementUI = "modern TP-Link web UI"
		probe.FamilyHint = "tplink-modern"
		probe.Recommended = []string{
			"Modern TP-Link (Archer/Deco) full adapter is on the roadmap — run `gvt capture " + host + "` to create a sanitized capture for GitHub Issue #3",
			"Meanwhile, try `gvt inspect` (built-in sample router) or `gvt mcp` with Claude/Cursor",
		}
	case strings.Contains(lower, "tp-link") || strings.Contains(lower, "wr841"):
		probe.ManagementUI = "TP-Link login page"
		probe.FamilyHint = "tplink-userrpm"
		probe.Recommended = []string{
			"Run `gvt inspect --live --host " + host + " --router-password-stdin` (read-only)",
			"Or connect your AI assistant via `gvt mcp --live --host " + host + " --router-password-stdin`",
		}
	case strings.Contains(lower, "asus") || strings.Contains(lower, "asuswrt"):
		probe.ManagementUI = "ASUS router web UI"
		probe.FamilyHint = "asus"
		probe.Recommended = []string{
			"No dedicated ASUS adapter yet — run `gvt capture " + host + "` and attach the sanitized JSON to a 'New Router Support' issue on GitHub",
		}
	case strings.Contains(lower, "huawei"):
		probe.ManagementUI = "Huawei router login page"
		probe.FamilyHint = "huawei"
		probe.Recommended = []string{
			"No dedicated Huawei adapter yet — run `gvt capture " + host + "` and attach the sanitized JSON to a 'New Router Support' issue on GitHub",
		}
	case strings.Contains(lower, "sagemcom") || strings.Contains(lower, "fastweb"):
		probe.ManagementUI = "Sagemcom router login page"
		probe.FamilyHint = "sagemcom"
		probe.Recommended = []string{
			"No dedicated Sagemcom adapter yet — run `gvt capture " + host + "` and attach the sanitized JSON to a 'New Router Support' issue on GitHub",
		}
	default:
		probe.ManagementUI = "unknown router web UI"
		probe.FamilyHint = "unknown"
		probe.Recommended = []string{
			"No dedicated adapter matched yet — run `gvt capture " + host + "` and attach the sanitized JSON to a 'New Router Support' issue on GitHub",
		}
	}
	return probe
}

func fetchProbeText(client *http.Client, targetURL string) (string, bool) {
	resp, err := client.Get(targetURL)
	if err != nil {
		return "", false
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return "", false
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 32<<10))
	if err != nil {
		return "", false
	}
	return string(body), true
}

func renderDetectHuman(stdout io.Writer, host string, p routerProbe) {
	fmt.Fprintf(stdout, "Gavetero Detect: %s\n", host)
	fmt.Fprintln(stdout, "================")
	fmt.Fprintln(stdout)
	if !p.Reachable {
		fmt.Fprintf(stdout, "  reachability:  not reachable on :80 or :443\n")
		fmt.Fprintf(stdout, "  adapters:      %s\n", p.AdapterAvailable)
		fmt.Fprintln(stdout)
		fmt.Fprintf(stdout, "  Make sure your router IP is reachable from this machine (try `ping %s`).\n", host)
		return
	}
	fmt.Fprintf(stdout, "  reachability:  reachable\n")
	if p.ManagementUI != "" {
		fmt.Fprintf(stdout, "  management UI: %s\n", p.ManagementUI)
	}
	if p.FamilyHint != "" {
		fmt.Fprintf(stdout, "  family hint:   %s\n", p.FamilyHint)
	}
	if p.UPnPIGD != "" {
		fmt.Fprintf(stdout, "  UPnP IGD:      %s (read-only, no password needed)\n", p.UPnPIGD)
	}
	fmt.Fprintf(stdout, "  adapters:      %s\n", p.AdapterAvailable)
	if len(p.Recommended) > 0 {
		fmt.Fprintln(stdout, "  next steps:")
		for _, s := range p.Recommended {
			fmt.Fprintf(stdout, "    - %s\n", s)
		}
	}
}
