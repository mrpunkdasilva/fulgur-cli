package cmd

import (
	"fmt"

	"github.com/mrpunkdasilva/fulgur-cli/internal/inspector"
	"github.com/mrpunkdasilva/fulgur-cli/internal/ui"
	"github.com/spf13/cobra"
)

func init() {
	inspectCmd := &cobra.Command{
		Use:   "inspect <project-or-slug>",
		Short: "Inspect detected stack, Ametista version, Git state, ADRs & spec radar",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			target := resolveProjectOrPath(args[0])
			var d inspector.ProjectDossier
			err := ui.RunStageAnimation("Reading alchemical dossier & manifests...", flagNoAnim, flagJSON, func() error {
				d = inspector.InspectProject(target)
				return nil
			})
			if err != nil {
				failCmd(err)
			}
			if flagJSON {
				_ = printJSON(d)
				return
			}
			fmt.Println(ui.RenderDossierCard(d))
		},
	}

	rootCmd.AddCommand(inspectCmd)
}
