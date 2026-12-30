// Package cmd defines the Fulgur CLI command hierarchy.
package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/mrpunkdasilva/opala-consultoria/fulgur/internal/workspace"
	"github.com/spf13/cobra"
)

var (
	flagRoot string
	flagJSON bool
)

var rootCmd = &cobra.Command{
	Use:   "fulgur",
	Short: "Fulgur — Opala Consultoria CLI & MCP server",
	Long:  "Fulgur unifies Opala Consultoria scaffolding, policy gates, Sprint status, GitHub labels, and a built-in stdio MCP server for AI agents.",
}

// Execute runs the root Cobra command.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVar(&flagRoot, "root", "", "Path to opala-consultoria root (auto-detected if omitted)")
	rootCmd.PersistentFlags().BoolVar(&flagJSON, "json", false, "Output machine-readable JSON")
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
	fmt.Fprintln(os.Stderr, "Error:", err)
	os.Exit(1)
}
