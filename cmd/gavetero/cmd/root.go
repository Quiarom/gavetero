// Package cmd holds the Cobra command tree for the gavetero
// user-facing CLI.
//
// CLI constitution (carried from router-core/cmd):
//   - Cobra owns parsing, help, version, completion.
//   - SilenceUsage + SilenceErrors so the runtime owns error rendering.
//   - English help. Concise. Examples for each subcommand.
//   - results to stdout; prompts and diagnostics to stderr.
//   - no domain logic inside RunE. RunE delegates to app.go.
package cmd

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
)

// version is set at build time via -ldflags="-X main.version=...".
var version = "0.1.0-dev"

// SetVersion overrides the version string. Called from main.go
// when ldflags inject a different value.
func SetVersion(v string) { version = v }

// NewRootCmd builds the gavetero root command and wires all
// subcommands. Exported so main.go and tests can build a fresh
// tree per test.
func NewRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:     "gavetero",
		Aliases: []string{"gvt"},
		Short:   "Read-only CLI, local API, and MCP server for your home router",
		Long: `Gavetero gives your home router (modern or old, no firmware flashing)
a clean CLI, local HTTP API, and built-in MCP server for AI assistants.

It only looks and never touches: strictly read-only, stays on your
local network, and tells you straight when a setting cannot be checked
instead of guessing "safe".`,
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.SetVersionTemplate("gavetero {{.Version}}\n")
	root.SetOut(os.Stdout)
	root.SetErr(os.Stderr)

	root.AddCommand(newVersionCmd())
	root.AddCommand(newConnectCmd())
	root.AddCommand(newSetupCmd())
	root.AddCommand(newAskCmd())
	root.AddCommand(newInspectCmd())
	root.AddCommand(newDoctorCmd())
	root.AddCommand(newIntegrationsCmd())
	root.AddCommand(newDetectCmd())
	root.AddCommand(newCaptureCmd())
	root.AddCommand(newMCPCmd())

	return root
}

// ExecuteWithIO is the same as Execute but lets callers inject
// custom I/O and the args slice. Used by tests.
func ExecuteWithIO(out, errOut io.Writer, args ...string) error {
	root := NewRootCmd()
	root.SetOut(out)
	root.SetErr(io.Discard)
	root.SilenceErrors = true
	root.SilenceUsage = true
	root.SetArgs(args)
	if err := root.Execute(); err != nil {
		fmt.Fprintf(errOut, "gavetero: %s\n", err.Error())
		return err
	}
	return nil
}

// Execute is the main.go entry point.
func Execute() error {
	root := NewRootCmd()
	root.SetErr(io.Discard) // suppress cobra's duplicate error stream
	root.SilenceErrors = true
	root.SilenceUsage = true
	if err := root.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "gavetero: %s\n", err.Error())
		return err
	}
	return nil
}
