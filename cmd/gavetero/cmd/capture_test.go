package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRunCapture_RefusesPublicHost(t *testing.T) {
	var out, errOut bytes.Buffer
	err := runCapture(context.Background(), &out, &errOut, captureOptions{
		Host:   "8.8.8.8",
		Output: "-",
	})
	if err == nil {
		t.Fatal("expected public host 8.8.8.8 to be rejected")
	}
	if !strings.Contains(err.Error(), "non-private") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCollectSanitizedCapture_RedactsSecretsAndPreservesFingerprint(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Server", "TP-Link HTTP/1.1")
		w.Header().Set("Set-Cookie", "SESSIONID=supersecretcookie123456")
		switch r.URL.Path {
		case "/webpages/login.html":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<html><title>TP-Link Archer AX55</title><script src="su.min.js"></script><p>wan=203.0.113.42 mac=AA:BB:CC:DD:EE:FF ssid=MyHomeNet psk=SuperSecretWifiPass password=RouterAdminPass123</p></html>`))
		case "/data/user_lang.json":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"model":"Archer AX55","salt":"deadbeef98765432","token":"tok_secret_value","Authorization":"Bearer eyJhbGciOiJIUzI1NiJ9.payload.sig"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	host := strings.TrimPrefix(srv.URL, "http://")
	bundle := collectSanitizedCapture(context.Background(), host, srv.URL, 2*time.Second, false)
	raw, err := encodeCaptureBundle(bundle)
	if err != nil {
		t.Fatalf("encode bundle: %v", err)
	}
	text := string(raw)

	// Model fingerprint and family hint must be preserved.
	if !strings.Contains(text, "TP-Link Archer AX55") {
		t.Fatalf("expected router fingerprint to be preserved in capture:\n%s", text)
	}

	// Zero secret leakage.
	forbidden := []string{
		"supersecretcookie123456",
		"Set-Cookie",
		"203.0.113.42",
		"AA:BB:CC:DD:EE:FF",
		"MyHomeNet",
		"SuperSecretWifiPass",
		"RouterAdminPass123",
		"deadbeef98765432",
		"tok_secret_value",
		"eyJhbGciOiJIUzI1NiJ9",
	}
	for _, secret := range forbidden {
		if strings.Contains(text, secret) {
			t.Errorf("sanitized capture leaked sensitive value %q:\n%s", secret, text)
		}
	}

	// Redaction placeholders should be present and unescaped.
	for _, placeholder := range []string{"<PUBLIC_IP>", "<CLIENT_MAC>", "<SSID>", "<AUTH_SECRET>", "<REDACTED_TOKEN>"} {
		if !strings.Contains(text, placeholder) {
			t.Errorf("expected redaction placeholder %q in capture:\n%s", placeholder, text)
		}
	}
}

func TestRunCapture_WritesFileWith0600AndStdoutMode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/login.htm" {
			_, _ = w.Write([]byte(`<html><title>TP-LINK Wireless Router WR841N</title></html>`))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	host := strings.TrimPrefix(srv.URL, "http://")

	// 1. Write to file with 0600 permissions.
	outFile := filepath.Join(t.TempDir(), "capture.json")
	var out, errOut bytes.Buffer
	err := runCapture(context.Background(), &out, &errOut, captureOptions{
		Host:    host,
		Output:  outFile,
		Scheme:  "http",
		Timeout: 2 * time.Second,
	})
	if err != nil {
		t.Fatalf("runCapture file mode: %v", err)
	}
	info, err := os.Stat(outFile)
	if err != nil {
		t.Fatalf("stat output file: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("got file mode %o, want 0600", perm)
	}
	data, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("read output file: %v", err)
	}
	var parsed captureBundle
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("unmarshal capture file: %v", err)
	}
	if parsed.FamilyHint != "tplink-userrpm" {
		t.Errorf("got family_hint %q, want tplink-userrpm", parsed.FamilyHint)
	}
	if !strings.Contains(out.String(), "New Router Support") {
		t.Errorf("expected submission instructions in stdout:\n%s", out.String())
	}

	// 2. Write to stdout with --output -.
	out.Reset()
	errOut.Reset()
	err = runCapture(context.Background(), &out, &errOut, captureOptions{
		Host:    host,
		Output:  "-",
		Scheme:  "http",
		Timeout: 2 * time.Second,
	})
	if err != nil {
		t.Fatalf("runCapture stdout mode: %v", err)
	}
	if !json.Valid(out.Bytes()) {
		t.Fatalf("expected valid JSON on stdout, got:\n%s", out.String())
	}
}
