package cmd

import (
	"fmt"

	"github.com/mrpunkdasilva/fulgur-cli/internal/ghlabels"
	"github.com/mrpunkdasilva/fulgur-cli/internal/ui"
	"github.com/spf13/cobra"
)

func init() {
	githubCmd := &cobra.Command{
		Use:   "github",
		Short: "GitHub repository brass insignias & automation helpers",
	}

	var repo string
	var dryRun bool
	labelsCmd := &cobra.Command{
		Use:   "labels",
		Short: "Apply standard Opala Consultoria labels via gh CLI",
		Run: func(cmd *cobra.Command, args []string) {
			var logs []string
			err := ui.RunStageAnimation("Stamping 34 Brass Guild Insignias...", flagNoAnim, flagJSON, func() error {
				var lblErr error
				logs, lblErr = ghlabels.Apply(repo, dryRun)
				return lblErr
			})
			if err != nil {
				failCmd(err)
			}
			if flagJSON {
				_ = printJSON(map[string]any{"applied": len(logs), "logs": logs})
				return
			}
			fmt.Println(ui.RenderInsigniaCard(repo, logs, dryRun))
		},
	}
	labelsCmd.Flags().StringVar(&repo, "repo", "", "GitHub repository in <owner>/<repo> format (required)")
	labelsCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Preview gh commands without executing")

	githubCmd.AddCommand(labelsCmd)
	rootCmd.AddCommand(githubCmd)
}
