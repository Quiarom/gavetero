package internal_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestDocsContractGuardrails prevents documentation drift in CI
// (inspired by doc-contract guardrails): ensures README.md and
// skills/gavetero/SKILL.md never advertise retired single-OS /
// single-vendor limitations and always document core read-only
// and MCP surfaces.
func TestDocsContractGuardrails(t *testing.T) {
	root := repoRoot(t)
	files := []string{
		filepath.Join(root, "README.md"),
		filepath.Join(root, "skills", "gavetero", "SKILL.md"),
	}

	retiredPatterns := []struct {
		name string
		re   *regexp.Regexp
	}{
		{"linux-only claim", regexp.MustCompile(`(?i)linux/amd64 only`)},
		{"spanish-only answer claim", regexp.MustCompile(`(?i)synthesises a Spanish answer`)},
		{"single adapter shipped claim", regexp.MustCompile(`(?i)only one shipped today`)},
		{"gmi-only setup claim", regexp.MustCompile(`(?i)store your GMI Cloud API key`)},
	}

	for _, path := range files {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		text := string(raw)
		for _, p := range retiredPatterns {
			if p.re.MatchString(text) {
				t.Errorf("%s contains retired claim (%s)", filepath.Base(path), p.name)
			}
		}
		for _, required := range []string{"gvt mcp", "gvt connect", "gvt capture", "upnp", "read-only"} {
			if !strings.Contains(strings.ToLower(text), required) {
				t.Errorf("%s is missing required capability mention %q", filepath.Base(path), required)
			}
		}
	}
}
