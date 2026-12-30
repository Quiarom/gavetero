// Package cmd: the setup subcommand. Configures Gavetero's
// non-secret config under XDG, and stores the GMI Cloud
// API key in the OS credential store (Secret Service on
// Linux) when available.
//
// Resolution order for the API key at runtime:
//
//  1. GMI_SERVING_API_KEY environment variable (CI, headless)
//  2. keyring entry "gavetero/gmi-cloud-api-key" (set by setup)
//  3. (none) -> gvt ask prints a clean actionable error
//
// The setup subcommand never accepts --api-key <secret>
// (which would put the secret on argv) and never writes the
// key in plaintext to disk.
package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"github.com/spf13/cobra"
	"github.com/zalando/go-keyring"
	"golang.org/x/term"
)

const (
	// keyringService is the OS keyring "service" name.
	keyringService = "gavetero"
	// keyringAccount is the legacy GMI OS keyring "account" name.
	keyringAccount = "gmi-cloud-api-key"
	// envVarName is the legacy GMI env var override.
	envVarName = "GMI_SERVING_API_KEY"
)

type connectOptions struct {
	Provider      string
	Model         string
	BaseURL       string
	FallbackModel string
	APIKeyStdin   bool
	NoKey         bool
}

func newConnectCmd() *cobra.Command {
	var opts connectOptions

	cmd := &cobra.Command{
		Use:     "connect",
		Aliases: []string{"auth"},
		Short:   "Connect an AI provider (Ollama, OpenAI, OpenRouter, GMI, or custom)",
		Long: `Interactive wizard to connect Gavetero to your preferred AI provider.

Choose from:
  - Ollama (100% local on your machine, no API key required)
  - OpenAI
  - OpenRouter
  - GMI Cloud / MiniMax
  - Any custom OpenAI-compatible endpoint (LM Studio, vLLM, Groq, etc.)

Keys are stored securely in your OS credential store (never plaintext
on disk, never accepted via --api-key on argv).

Note: You do not need to connect an AI provider to use gvt inspect,
gvt detect, or gvt mcp (which uses your AI assistant's own model).`,
		Example: `  gvt connect
  gvt auth
  gvt connect --provider ollama --model qwen2.5:7b
  printf '%s' "$OPENAI_API_KEY" | gvt connect --provider openai --api-key-stdin
  gvt auth status
  gvt auth logout`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runConnect(cmd.OutOrStdout(), cmd.ErrOrStderr(), opts)
		},
	}
	bindConnectFlags(cmd, &opts)
	cmd.AddCommand(newAuthStatusCmd())
	cmd.AddCommand(newAuthLogoutCmd())
	return cmd
}

func newSetupCmd() *cobra.Command {
	var opts connectOptions

	cmd := &cobra.Command{
		Use:   "setup",
		Short: "Configure Gavetero and connect an AI provider (alias for connect)",
		Long: `Configure Gavetero's non-secret config (~/.config/gavetero/config.toml)
and optionally connect an AI provider (Ollama, OpenAI, OpenRouter,
GMI Cloud, or custom OpenAI-compatible endpoint).

API keys are never written in plaintext to disk and never accepted
via --api-key on argv.`,
		Example: `  gvt setup
  gvt setup --provider ollama
  printf '%s' "$KEY" | gvt setup --api-key-stdin`,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Preserve backwards compatibility: `printf KEY | gvt setup --api-key-stdin`
			// without --provider defaults to GMI Cloud just like earlier releases.
			if opts.APIKeyStdin && opts.Provider == "" {
				opts.Provider = "gmi"
			}
			return runConnect(cmd.OutOrStdout(), cmd.ErrOrStderr(), opts)
		},
	}
	bindConnectFlags(cmd, &opts)
	return cmd
}

func bindConnectFlags(cmd *cobra.Command, opts *connectOptions) {
	cmd.Flags().StringVar(&opts.Provider, "provider", "",
		"AI provider preset: ollama, openai, openrouter, gmi, custom")
	cmd.Flags().StringVar(&opts.Model, "model", "",
		"model identifier (defaults to the preset's recommended model)")
	cmd.Flags().StringVar(&opts.BaseURL, "base-url", "",
		"OpenAI-compatible chat-completions URL (overrides preset default)")
	cmd.Flags().StringVar(&opts.FallbackModel, "fallback-model", "",
		"optional fallback model identifier")
	cmd.Flags().BoolVar(&opts.NoKey, "no-key", false,
		"skip storing an API key (for local Ollama / LM Studio endpoints)")
	cmd.Flags().BoolVar(&opts.APIKeyStdin, "api-key-stdin", false,
		"read the API key from stdin (avoids argv, supports piping)")
}

func newAuthStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show the active AI provider and credential status",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runAuthStatus(cmd.OutOrStdout())
		},
	}
}

func newAuthLogoutCmd() *cobra.Command {
	var provider string
	cmd := &cobra.Command{
		Use:   "logout",
		Short: "Remove stored API keys from the OS credential store",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runAuthLogout(cmd.OutOrStdout(), provider)
		},
	}
	cmd.Flags().StringVar(&provider, "provider", "",
		"provider to log out (default: active provider or all presets)")
	return cmd
}

// configFile represents the non-secret config written under XDG.
// We do not store any credentials here.
type configFile struct {
	RouterHost    string `toml:"router_host,omitempty"`
	Provider      string `toml:"provider,omitempty"`
	BaseURL       string `toml:"base_url,omitempty"`
	Model         string `toml:"model,omitempty"`
	FallbackModel string `toml:"fallback_model,omitempty"`
	KeyEnv        string `toml:"key_env,omitempty"`
	NoKey         bool   `toml:"no_key,omitempty"`
	Output        string `toml:"output,omitempty"`
}

func defaultConfig() configFile {
	return configFile{
		RouterHost:    "", // empty = auto-detect default gateway
		Provider:      "gmi",
		BaseURL:       "https://api.gmi-serving.com/v1/chat/completions",
		Model:         "MiniMaxAI/MiniMax-M3",
		FallbackModel: "MiniMaxAI/MiniMax-M2.7",
		KeyEnv:        envVarName,
		Output:        "human",
	}
}

func runAuthStatus(stdout io.Writer) error {
	cfg, hasCfg := readConfig()
	fmt.Fprintln(stdout, "Gavetero AI connection")
	fmt.Fprintln(stdout, "======================")
	if !hasCfg {
		fmt.Fprintln(stdout, "  status:   not configured yet")
		fmt.Fprintln(stdout, "  note:     gvt inspect, gvt detect, and gvt mcp work without configuring AI")
		fmt.Fprintln(stdout, "  next:     run `gvt connect` to pick Ollama (local), OpenAI, OpenRouter, or GMI")
		return nil
	}
	providerID := cfg.Provider
	if providerID == "" {
		providerID = "gmi"
	}
	preset, _ := lookupProvider(providerID)
	fmt.Fprintf(stdout, "  provider: %s\n", providerID)
	if cfg.BaseURL != "" {
		fmt.Fprintf(stdout, "  endpoint: %s\n", cfg.BaseURL)
	} else if preset.BaseURL != "" {
		fmt.Fprintf(stdout, "  endpoint: %s\n", preset.BaseURL)
	}
	if cfg.Model != "" {
		fmt.Fprintf(stdout, "  model:    %s\n", cfg.Model)
	}
	if cfg.NoKey || (!preset.RequiresAPIKey && preset.ID != "") {
		fmt.Fprintln(stdout, "  auth:     no API key required (local endpoint)")
		return nil
	}
	keyEnv := cfg.KeyEnv
	if keyEnv == "" {
		keyEnv = preset.EnvVar
	}
	if keyEnv != "" && strings.TrimSpace(os.Getenv(keyEnv)) != "" {
		fmt.Fprintf(stdout, "  auth:     configured via $%s\n", keyEnv)
	} else if preset.KeyringAccount != "" {
		if v, err := keyringGet(keyringService, preset.KeyringAccount); err == nil && strings.TrimSpace(v) != "" {
			fmt.Fprintf(stdout, "  auth:     stored in OS credential store (%s/%s)\n", keyringService, preset.KeyringAccount)
		} else {
			fmt.Fprintf(stdout, "  auth:     missing key (set $%s or run `gvt connect --provider %s`)\n", keyEnv, providerID)
		}
	}
	return nil
}

func runAuthLogout(stdout io.Writer, provider string) error {
	var targets []providerPreset
	if provider != "" {
		p, ok := lookupProvider(provider)
		if !ok {
			return fmt.Errorf("unknown provider %q (want ollama, openai, openrouter, gmi, custom)", provider)
		}
		targets = []providerPreset{p}
	} else {
		targets = providerPresets
	}
	removed := 0
	for _, p := range targets {
		if p.KeyringAccount == "" {
			continue
		}
		if err := keyring.Delete(keyringService, p.KeyringAccount); err == nil {
			fmt.Fprintf(stdout, "\u2713 Removed %s key from OS credential store\n", p.ID)
			removed++
		}
	}
	if removed == 0 {
		fmt.Fprintln(stdout, "No stored API keys were found in the OS credential store.")
	}
	return nil
}

func runConnect(stdout, stderr io.Writer, opts connectOptions) error {
	out := cmdWriter{stdout, stderr}

	out.println("Gavetero Connect")
	out.println("================")
	out.println("")

	var preset providerPreset
	var tty *os.File
	var ttyReader *bufio.Reader

	if opts.Provider != "" {
		p, ok := lookupProvider(opts.Provider)
		if !ok {
			return fmt.Errorf("unknown provider %q (want ollama, openai, openrouter, gmi, custom)", opts.Provider)
		}
		preset = p
	} else {
		var err error
		tty, err = os.Open("/dev/tty")
		if err != nil {
			return errors.New(
				"no interactive TTY available. Pass --provider explicitly, e.g.:\n" +
					"  gvt connect --provider ollama\n" +
					"  printf 'YOUR_KEY' | gvt connect --provider openai --api-key-stdin",
			)
		}
		defer tty.Close()
		ttyReader = bufio.NewReader(tty)

		selected, skipped, err := selectProviderFromReader(ttyReader, stderr)
		if err != nil {
			return err
		}
		if skipped {
			out.println("Skipped AI setup. You can still use:")
			out.println("  gvt inspect")
			out.println("  gvt detect")
			out.println("  gvt mcp   (connect directly to Claude Code / Cursor / Hermes)")
			return nil
		}
		preset = selected
	}

	baseURL := preset.BaseURL
	if opts.BaseURL != "" {
		baseURL = strings.TrimSpace(opts.BaseURL)
	}
	model := preset.DefaultModel
	if opts.Model != "" {
		model = strings.TrimSpace(opts.Model)
	}
	fallback := preset.FallbackModel
	if opts.FallbackModel != "" {
		fallback = strings.TrimSpace(opts.FallbackModel)
	}

	// Interactive endpoint/model confirmation when running in TTY mode.
	if ttyReader != nil {
		if preset.ID == "custom" {
			baseURL = promptLineWithDefault(ttyReader, stderr, "Endpoint URL", baseURL)
		}
		model = promptLineWithDefault(ttyReader, stderr, "Model", model)
	}

	needsKey := preset.RequiresAPIKey && !opts.NoKey && !isLoopbackEndpointURL(baseURL)
	if opts.APIKeyStdin {
		needsKey = true
	}

	if needsKey {
		key, err := readProviderAPIKey(preset, tty, stderr, opts.APIKeyStdin)
		if err != nil {
			return err
		}
		if key == "" {
			return errors.New("no API key provided; rerun when ready")
		}
		if err := keyring.Set(keyringService, preset.KeyringAccount, key); err != nil {
			out.println("")
			out.println("Could not store the key in the OS credential store:")
			out.println("  " + err.Error())
			out.println("")
			out.println("Set the API key in your environment instead:")
			out.println("  export " + preset.EnvVar + "=\"<your-key>\"")
		} else {
			out.println("")
			out.println("\u2713 Saved " + preset.Name + " API key to the OS credential store")
			out.println("  service: " + keyringService)
			out.println("  account: " + preset.KeyringAccount)
		}
	} else {
		out.println("\u2713 Using " + preset.Name + " (no API key required)")
	}

	cfg := configFile{
		RouterHost:    "",
		Provider:      preset.ID,
		BaseURL:       baseURL,
		Model:         model,
		FallbackModel: fallback,
		KeyEnv:        preset.EnvVar,
		NoKey:         !needsKey,
		Output:        "human",
	}
	cfgPath, err := writeConfig(cfg)
	if err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	out.println("")
	out.println("\u2713 Wrote non-secret config to " + cfgPath)
	out.println("  provider: " + cfg.Provider)
	out.println("  model:    " + cfg.Model)
	out.println("")
	out.println("Ready. Try:")
	out.println("  gvt doctor")
	out.println("  gvt inspect")
	out.println("  gvt ask \"Is my Wi-Fi exposed?\"")
	out.println("  gvt integrations mcp claude-code")
	return nil
}

func selectProviderFromReader(r *bufio.Reader, stderr io.Writer) (providerPreset, bool, error) {
	fmt.Fprintln(stderr, "Choose your AI provider (for `gvt ask`):")
	fmt.Fprintln(stderr, "")
	for i, p := range providerPresets {
		fmt.Fprintf(stderr, "  %d. %-26s %s [default: %s]\n", i+1, p.Name, p.Description, p.DefaultModel)
	}
	fmt.Fprintf(stderr, "  %d. %-26s %s\n", len(providerPresets)+1, "Skip AI setup", "Use CLI, local API, and `gvt mcp` without configuring an LLM")
	fmt.Fprintln(stderr, "")
	fmt.Fprintf(stderr, "Select [1-%d] (default 1): ", len(providerPresets)+1)

	line, err := r.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return providerPreset{}, false, fmt.Errorf("read selection: %w", err)
	}
	choice := strings.TrimSpace(line)
	if choice == "" {
		choice = "1"
	}
	idx, err := strconv.Atoi(choice)
	if err != nil || idx < 1 || idx > len(providerPresets)+1 {
		return providerPreset{}, false, fmt.Errorf("invalid selection %q (expected 1-%d)", choice, len(providerPresets)+1)
	}
	if idx == len(providerPresets)+1 {
		return providerPreset{}, true, nil
	}
	return providerPresets[idx-1], false, nil
}

func promptLineWithDefault(r *bufio.Reader, stderr io.Writer, label, def string) string {
	fmt.Fprintf(stderr, "%s [%s]: ", label, def)
	line, err := r.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return def
	}
	val := strings.TrimSpace(line)
	if val == "" {
		return def
	}
	return val
}

func readProviderAPIKey(preset providerPreset, tty *os.File, stderr io.Writer, apiKeyStdin bool) (string, error) {
	if apiKeyStdin {
		b, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", fmt.Errorf("read stdin: %w", err)
		}
		key := strings.TrimSpace(string(b))
		if key == "" {
			return "", errors.New("stdin was empty; provide a non-empty API key")
		}
		return key, nil
	}

	closeTTY := false
	if tty == nil {
		var err error
		tty, err = os.Open("/dev/tty")
		if err != nil {
			return "", fmt.Errorf(
				"no interactive TTY available. Use --api-key-stdin to pipe the key:\n  printf 'YOUR_KEY' | gvt connect --provider %s --api-key-stdin",
				preset.ID,
			)
		}
		closeTTY = true
	}
	if closeTTY {
		defer tty.Close()
	}

	fmt.Fprintln(stderr, "")
	fmt.Fprintf(stderr, "%s API key (input is hidden; press Enter when done):\n", preset.Name)
	pw, err := term.ReadPassword(int(tty.Fd()))
	if err != nil {
		return "", fmt.Errorf("read password from TTY: %w", err)
	}
	fmt.Fprintln(stderr, "")
	return strings.TrimSpace(string(pw)), nil
}

func writeConfig(cfg configFile) (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	gavDir := filepath.Join(dir, "gavetero")
	if err := os.MkdirAll(gavDir, 0700); err != nil {
		return "", err
	}
	cfgPath := filepath.Join(gavDir, "config.toml")
	b, err := toml.Marshal(cfg)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(cfgPath, b, 0600); err != nil {
		return "", err
	}
	return cfgPath, nil
}

// cmdWriter sends user-facing messages: titles to stdout,
// subtitles and progress to stderr. This matches the project
// output contract (results -> stdout, diagnostics -> stderr).
type cmdWriter struct {
	out io.Writer
	err io.Writer
}

func (w cmdWriter) println(s string) {
	fmt.Fprintln(w.out, s)
}
