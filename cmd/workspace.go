package cmd

import (
	"github.com/mrpunkdasilva/fulgur-cli/internal/ui"
	"github.com/spf13/cobra"
)

func init() {
	var flagProject string

	wsCmd := &cobra.Command{
		Use:   "workspace",
		Short: "Open the interactive Squad Workspace TUI (gravatars, menu, messages & tasks)",
		Run: func(cmd *cobra.Command, args []string) {
			root, _ := resolveRoot()
			if err := ui.RunWorkspaceTUI(root, Version, flagProject); err != nil {
				failCmd(err)
			}
		},
	}
	wsCmd.Flags().StringVar(&flagProject, "project", "", "Initial project slug under projects/")

	rootCmd.AddCommand(wsCmd)
}
