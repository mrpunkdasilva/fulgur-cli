package cmd

import (
	"fmt"

	"github.com/mrpunkdasilva/opala-consultoria/fulgur/internal/ghlabels"
	"github.com/spf13/cobra"
)

func init() {
	githubCmd := &cobra.Command{
		Use:   "github",
		Short: "GitHub repository automation helpers",
	}

	var repo string
	var dryRun bool
	labelsCmd := &cobra.Command{
		Use:   "labels",
		Short: "Apply standard Opala Consultoria labels via gh CLI",
		Run: func(cmd *cobra.Command, args []string) {
			logs, err := ghlabels.Apply(repo, dryRun)
			if err != nil {
				failCmd(err)
			}
			if flagJSON {
				_ = printJSON(map[string]any{"applied": len(logs), "logs": logs})
				return
			}
			for _, l := range logs {
				fmt.Println(l)
			}
			fmt.Printf("Done! Processed %d labels.\n", len(logs))
		},
	}
	labelsCmd.Flags().StringVar(&repo, "repo", "", "GitHub repository in <owner>/<repo> format (required)")
	labelsCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Preview gh commands without executing")

	githubCmd.AddCommand(labelsCmd)
	rootCmd.AddCommand(githubCmd)
}
