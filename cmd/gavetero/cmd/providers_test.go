package cmd

import (
	"bufio"
	"bytes"
	"strings"
	"testing"
)

func TestSelectProviderFromReader_MenuChoices(t *testing.T) {
	t.Run("default selects ollama", func(t *testing.T) {
		var stderr bytes.Buffer
		p, skipped, err := selectProviderFromReader(bufio.NewReader(strings.NewReader("\n")), &stderr)
		if err != nil || skipped || p.ID != "ollama" {
			t.Fatalf("got (%+v, skipped=%v, err=%v), want ollama", p, skipped, err)
		}
		if !strings.Contains(stderr.String(), "Ollama") || !strings.Contains(stderr.String(), "OpenAI") {
			t.Fatalf("menu output missing expected providers:\n%s", stderr.String())
		}
	})

	t.Run("choose openai", func(t *testing.T) {
		p, skipped, err := selectProviderFromReader(bufio.NewReader(strings.NewReader("2\n")), &bytes.Buffer{})
		if err != nil || skipped || p.ID != "openai" {
			t.Fatalf("got (%+v, skipped=%v, err=%v), want openai", p, skipped, err)
		}
	})

	t.Run("choose skip", func(t *testing.T) {
		_, skipped, err := selectProviderFromReader(bufio.NewReader(strings.NewReader("6\n")), &bytes.Buffer{})
		if err != nil || !skipped {
			t.Fatalf("expected skipped=true, got skipped=%v err=%v", skipped, err)
		}
	})
}

func TestConnectOllamaConfigAndResolveKeyless(t *testing.T) {
	cfgHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfgHome)
	t.Setenv("HOME", cfgHome)
	t.Setenv("GMI_SERVING_API_KEY", "")
	t.Setenv("OPENAI_API_KEY", "")
	t.Setenv("OPENROUTER_API_KEY", "")

	var out, errOut bytes.Buffer
	err := runConnect(&out, &errOut, connectOptions{
		Provider: "ollama",
		Model:    "llama3.2",
	})
	if err != nil {
		t.Fatalf("runConnect ollama: %v", err)
	}
	if !strings.Contains(out.String(), "no API key required") {
		t.Fatalf("expected keyless confirmation in output:\n%s", out.String())
	}

	rt, err := resolveProviderRuntime("", "", false, false)
	if err != nil {
		t.Fatalf("resolveProviderRuntime: %v", err)
	}
	if rt.Provider != "ollama" || rt.Model != "llama3.2" || !rt.AllowNoKey {
		t.Fatalf("unexpected runtime: %+v", rt)
	}

	var statusOut bytes.Buffer
	if err := runAuthStatus(&statusOut); err != nil {
		t.Fatalf("runAuthStatus: %v", err)
	}
	if !strings.Contains(statusOut.String(), "ollama") || !strings.Contains(statusOut.String(), "no API key required") {
		t.Fatalf("unexpected status output:\n%s", statusOut.String())
	}
}
