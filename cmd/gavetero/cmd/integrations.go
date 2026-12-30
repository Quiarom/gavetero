// Package cmd: the integrations subcommand. Copies the
// portable Gavetero skill into the install directory of the
// agent the user wants to use it with. Currently supported:
//
//	hermes      -> ~/.hermes/skills/gavetero/
//	opencode     -> ~/.config/opencode/skills/gavetero/

// The install is a plain file copy. The user does not need
// to restart the agent to pick up the skill (most agents
// load SKILL.md lazily on first use, but Hermes in
// particular announces the skill on session start).
package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	skill "github.com/Quiarom/gavetero/skills/gavetero"
	"github.com/spf13/cobra"
)

func newIntegrationsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "integrations <install|list|mcp> [target]",
		Short: "Install the Gavetero skill or print MCP setup for your AI assistant",
		Long: `Manage Gavetero integrations with AI coding assistants and agents.

Subcommands:

  gvt integrations install <claude-code|cursor|hermes|opencode|openclaw|omp>
      Copy the embedded Gavetero skill into the agent's skill directory.

  gvt integrations list
      List known skill directories and whether the skill is installed.

  gvt integrations mcp [claude-code|cursor|hermes|opencode|openclaw|json]
      Print a ready-to-paste MCP server configuration for gvt mcp
      (strictly read-only, zero extra API keys required).`,
		Example: `  gvt integrations install claude-code
  gvt integrations install cursor
  gvt integrations install hermes
  gvt integrations mcp claude-code
  gvt integrations mcp json
  gvt integrations list`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			switch args[0] {
			case "install":
				if len(args) < 2 {
					return errors.New("usage: gvt integrations install <claude-code|cursor|hermes|opencode|openclaw|omp>")
				}
				return runIntegrationsInstall(cmd.OutOrStdout(), args[1])
			case "list":
				return runIntegrationsList(cmd.OutOrStdout())
			case "mcp":
				target := "json"
				if len(args) >= 2 {
					target = args[1]
				}
				return runIntegrationsMCP(cmd.OutOrStdout(), target)
			default:
				return fmt.Errorf("unknown subcommand %q (want install, list, or mcp)", args[0])
			}
		},
	}
	return cmd
}

func runIntegrationsInstall(stdout io.Writer, target string) error {
	dest, err := integrationTargetDir(target)
	if err != nil {
		return err
	}
	body, err := skill.Files.ReadFile("SKILL.md")
	if err != nil {
		return fmt.Errorf("read embedded skill: %w", err)
	}
	if err := os.MkdirAll(dest, 0755); err != nil {
		return fmt.Errorf("create %s: %w", dest, err)
	}
	dstFile := filepath.Join(dest, "SKILL.md")
	if err := os.WriteFile(dstFile, body, 0644); err != nil {
		return fmt.Errorf("write %s: %w", dstFile, err)
	}
	fmt.Fprintf(stdout, "\u2713 Installed Gavetero skill to %s\n", dstFile)
	return nil
}

func runIntegrationsList(stdout io.Writer) error {
	home := homeDir()
	targets := []struct {
		name string
		path string
	}{
		{"claude-code", filepath.Join(home, ".claude", "skills", "gavetero", "SKILL.md")},
		{"cursor", filepath.Join(home, ".cursor", "skills", "gavetero", "SKILL.md")},
		{"hermes", filepath.Join(home, ".hermes", "skills", "gavetero", "SKILL.md")},
		{"opencode", filepath.Join(home, ".config", "opencode", "skills", "gavetero", "SKILL.md")},
		{"openclaw", filepath.Join(home, ".openclaw", "skills", "gavetero", "SKILL.md")},
		{"omp", filepath.Join(home, ".omp", "skills", "gavetero", "SKILL.md")},
	}
	fmt.Fprintln(stdout, "Gavetero skill install status:")
	fmt.Fprintln(stdout, "------------------------------")
	for _, t := range targets {
		_, err := os.Stat(t.path)
		state := "not installed"
		if err == nil {
			state = "installed"
		}
		fmt.Fprintf(stdout, "  %-12s %-14s %s\n", t.name, state, t.path)
	}
	fmt.Fprintln(stdout, "")
	fmt.Fprintln(stdout, "Tip: run `gvt integrations mcp` to connect Gavetero directly via MCP (no extra API key needed).")
	return nil
}

func runIntegrationsMCP(stdout io.Writer, target string) error {
	switch target {
	case "claude-code", "claude":
		fmt.Fprintln(stdout, "# Connect Gavetero MCP to Claude Code (sample router by default, read-only):")
		fmt.Fprintln(stdout, "claude mcp add gavetero -- gvt mcp")
		fmt.Fprintln(stdout, "")
		fmt.Fprintln(stdout, "# Or point to a real router on your LAN:")
		fmt.Fprintln(stdout, "claude mcp add gavetero -e GAVETERO_ROUTER_PASSWORD=your-password -- gvt mcp --live --host 192.168.1.1")
		return nil
	case "cursor", "claude-desktop", "hermes", "opencode", "openclaw", "json":
		fmt.Fprintln(stdout, `{
  "mcpServers": {
    "gavetero": {
      "command": "gvt",
      "args": ["mcp"]
    }
  }
}`)
		return nil
	default:
		return fmt.Errorf("unknown MCP target %q (want claude-code, cursor, hermes, opencode, openclaw, or json)", target)
	}
}

func integrationTargetDir(target string) (string, error) {
	home := homeDir()
	switch target {
	case "claude-code", "claude":
		return filepath.Join(home, ".claude", "skills", "gavetero"), nil
	case "cursor":
		return filepath.Join(home, ".cursor", "skills", "gavetero"), nil
	case "hermes":
		return filepath.Join(home, ".hermes", "skills", "gavetero"), nil
	case "opencode":
		return filepath.Join(home, ".config", "opencode", "skills", "gavetero"), nil
	case "openclaw":
		return filepath.Join(home, ".openclaw", "skills", "gavetero"), nil
	case "omp":
		return filepath.Join(home, ".omp", "skills", "gavetero"), nil
	default:
		return "", fmt.Errorf("unknown integration target %q (want claude-code, cursor, hermes, opencode, openclaw, or omp)", target)
	}
}

func homeDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return home
}
