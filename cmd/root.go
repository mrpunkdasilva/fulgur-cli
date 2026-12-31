// Package cmd defines the Fulgur CLI command hierarchy.
package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/mrpunkdasilva/fulgur-cli/internal/ui"
	"github.com/mrpunkdasilva/fulgur-cli/internal/workspace"
	"github.com/spf13/cobra"
)

// Version is the semantic version reported by `fulgur --version`.
// Overridden at release build time via -ldflags.
var Version = "0.3.1"

var (
	flagRoot   string
	flagJSON   bool
	flagNoAnim bool
)

var rootCmd = &cobra.Command{
	Use:     "fulgur",
	Version: Version,
	Short:   "Lady Fulgur — Steampunk Dark Fantasy CLI, TUI & MCP Conduit",
	Long:    "Fulgur unifies Opala Consultoria scaffolding, Storm-Glass policy gates, Sprint status ledgers, GitHub insignias, an interactive Steampunk TUI, and a stdio MCP server.",
	Run: func(cmd *cobra.Command, args []string) {
		if !flagJSON && ui.IsInteractiveTTY() {
			root, rootErr := resolveRoot()
			if err := ui.RunTUI(root, Version, rootErr); err != nil {
				failCmd(err)
			}
			return
		}
		_ = cmd.Help()
	},
}

// Execute runs the root Cobra command.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.Version = Version
	rootCmd.PersistentFlags().StringVar(&flagRoot, "root", "", "Path to opala-consultoria root (auto-detected if omitted)")
	rootCmd.PersistentFlags().BoolVar(&flagJSON, "json", false, "Output machine-readable JSON")
	rootCmd.PersistentFlags().BoolVar(&flagNoAnim, "no-anim", false, "Disable clockwork terminal animations")

	rootCmd.SetHelpFunc(func(c *cobra.Command, _ []string) {
		fmt.Print(ui.RenderSteampunkHelp(c, Version))
	})
}

func resolveRoot() (string, error) {
	return workspace.FindRoot(flagRoot)
}

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func failCmd(err error) {
	if flagJSON {
		fmt.Fprintln(os.Stderr, "Error:", err)
	} else {
		fmt.Fprintln(os.Stderr, ui.RenderErrorBanner(err))
	}
	os.Exit(1)
}
