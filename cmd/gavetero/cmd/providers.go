// Package cmd: provider registry and runtime resolution for
// Gavetero's optional AI reasoning layer (`gvt connect`,
// `gvt auth`, `gvt setup`, `gvt ask`).
//
// Gavetero is model-agnostic: users can run 100% locally with
// Ollama (no API key), connect OpenAI, OpenRouter, GMI Cloud /
// MiniMax, or any custom OpenAI-compatible chat-completions
// endpoint — or skip AI completely and use CLI + `gvt mcp`.
package cmd

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

type providerPreset struct {
	ID             string
	Name           string
	Description    string
	BaseURL        string
	DefaultModel   string
	FallbackModel  string
	EnvVar         string
	KeyringAccount string
	RequiresAPIKey bool
}

var providerPresets = []providerPreset{
	{
		ID:             "ollama",
		Name:           "Ollama (local)",
		Description:    "100% local on your machine — no API key needed",
		BaseURL:        "http://127.0.0.1:11434/v1/chat/completions",
		DefaultModel:   "qwen2.5:7b",
		FallbackModel:  "",
		EnvVar:         "OLLAMA_API_KEY",
		KeyringAccount: "ollama-api-key",
		RequiresAPIKey: false,
	},
	{
		ID:             "openai",
		Name:           "OpenAI",
		Description:    "GPT-4o / GPT-4.1 via api.openai.com",
		BaseURL:        "https://api.openai.com/v1/chat/completions",
		DefaultModel:   "gpt-4o-mini",
		FallbackModel:  "",
		EnvVar:         "OPENAI_API_KEY",
		KeyringAccount: "openai-api-key",
		RequiresAPIKey: true,
	},
	{
		ID:             "openrouter",
		Name:           "OpenRouter",
		Description:    "Any model (Claude, GPT, Gemini, Llama, DeepSeek) via one key",
		BaseURL:        "https://openrouter.ai/api/v1/chat/completions",
		DefaultModel:   "openai/gpt-4o-mini",
		FallbackModel:  "",
		EnvVar:         "OPENROUTER_API_KEY",
		KeyringAccount: "openrouter-api-key",
		RequiresAPIKey: true,
	},
	{
		ID:             "gmi",
		Name:           "GMI Cloud / MiniMax",
		Description:    "MiniMax M3 / M2.7 via api.gmi-serving.com",
		BaseURL:        "https://api.gmi-serving.com/v1/chat/completions",
		DefaultModel:   "MiniMaxAI/MiniMax-M3",
		FallbackModel:  "MiniMaxAI/MiniMax-M2.7",
		EnvVar:         envVarName,
		KeyringAccount: keyringAccount,
		RequiresAPIKey: true,
	},
	{
		ID:             "custom",
		Name:           "Custom OpenAI-compatible",
		Description:    "LM Studio, vLLM, Groq, Together, or any /v1/chat/completions endpoint",
		BaseURL:        "http://127.0.0.1:1234/v1/chat/completions",
		DefaultModel:   "local-model",
		FallbackModel:  "",
		EnvVar:         "GAVETERO_AI_API_KEY",
		KeyringAccount: "custom-api-key",
		RequiresAPIKey: false,
	},
}

func lookupProvider(id string) (providerPreset, bool) {
	norm := strings.ToLower(strings.TrimSpace(id))
	switch norm {
	case "minimax", "gmi-cloud":
		norm = "gmi"
	case "local":
		norm = "ollama"
	}
	for _, p := range providerPresets {
		if p.ID == norm {
			return p, true
		}
	}
	return providerPreset{}, false
}

func readConfig() (configFile, bool) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return configFile{}, false
	}
	cfgPath := filepath.Join(dir, "gavetero", "config.toml")
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		return configFile{}, false
	}
	var cfg configFile
	if err := toml.Unmarshal(raw, &cfg); err != nil {
		return configFile{}, false
	}
	return cfg, true
}

type providerRuntime struct {
	Provider       string
	BaseURL        string
	Model          string
	FallbackModel  string
	KeyEnv         string
	KeyringAccount string
	APIKey         string
	AllowNoKey     bool
}

func resolveProviderRuntime(modelOverride, fallbackOverride string, modelChanged, fallbackChanged bool) (providerRuntime, error) {
	cfg, hasCfg := readConfig()

	// Determine active provider preset.
	var preset providerPreset
	if hasCfg && cfg.Provider != "" {
		if p, ok := lookupProvider(cfg.Provider); ok {
			preset = p
		}
	}

	// If no provider is pinned in config.toml, detect from well-known env vars
	// (preserving GMI_SERVING_API_KEY precedence for existing setups/tests).
	if preset.ID == "" {
		switch {
		case strings.TrimSpace(os.Getenv(envVarName)) != "":
			preset, _ = lookupProvider("gmi")
		case strings.TrimSpace(os.Getenv("OPENAI_API_KEY")) != "":
			preset, _ = lookupProvider("openai")
		case strings.TrimSpace(os.Getenv("OPENROUTER_API_KEY")) != "":
			preset, _ = lookupProvider("openrouter")
		default:
			preset, _ = lookupProvider("gmi")
		}
	}

	rt := providerRuntime{
		Provider:       preset.ID,
		BaseURL:        preset.BaseURL,
		Model:          preset.DefaultModel,
		FallbackModel:  preset.FallbackModel,
		KeyEnv:         preset.EnvVar,
		KeyringAccount: preset.KeyringAccount,
		AllowNoKey:     !preset.RequiresAPIKey,
	}

	if hasCfg {
		if cfg.BaseURL != "" {
			rt.BaseURL = cfg.BaseURL
		}
		if cfg.Model != "" {
			rt.Model = cfg.Model
		}
		if cfg.Provider != "" {
			rt.FallbackModel = cfg.FallbackModel
		}
		if cfg.KeyEnv != "" {
			rt.KeyEnv = cfg.KeyEnv
		}
		if cfg.NoKey {
			rt.AllowNoKey = true
		}
	}

	if modelChanged && modelOverride != "" {
		rt.Model = modelOverride
	}
	if fallbackChanged {
		rt.FallbackModel = fallbackOverride
	}

	// Resolve optional/required API key: env var > OS keyring.
	if rt.KeyEnv != "" {
		if envKey := strings.TrimSpace(os.Getenv(rt.KeyEnv)); envKey != "" {
			rt.APIKey = envKey
		}
	}
	if rt.APIKey == "" && rt.KeyringAccount != "" {
		if krKey, err := keyringGet(keyringService, rt.KeyringAccount); err == nil && strings.TrimSpace(krKey) != "" {
			rt.APIKey = strings.TrimSpace(krKey)
		}
	}

	if isLoopbackEndpointURL(rt.BaseURL) {
		rt.AllowNoKey = true
	}

	if rt.APIKey == "" && !rt.AllowNoKey {
		return rt, fmt.Errorf(
			"AI provider %q needs an API key.\n"+
				"  - run `gvt connect` to pick a provider (including free local Ollama)\n"+
				"  - or export %s=YOUR_KEY\n"+
				"  - tip: `gvt inspect` and `gvt mcp` work without any API key",
			rt.Provider, rt.KeyEnv,
		)
	}
	return rt, nil
}

func isLoopbackEndpointURL(raw string) bool {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	host := strings.ToLower(parsed.Hostname())
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}
