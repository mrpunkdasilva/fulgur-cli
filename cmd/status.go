package cmd

import (
	"fmt"

	"github.com/mrpunkdasilva/fulgur-cli/internal/status"
	"github.com/mrpunkdasilva/fulgur-cli/internal/ui"
	"github.com/spf13/cobra"
)

func init() {
	statusCmd := &cobra.Command{
		Use:   "status [slug|path|all]",
		Short: "Show Sprint boiler gauges, fronts, and blockers across projects",
		Args:  cobra.MaximumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			root, err := resolveRoot()
			if err != nil {
				failCmd(err)
			}
			target := "all"
			if len(args) == 1 {
				target = args[0]
			}

			var items []status.ProjectStatus
			err = ui.RunStageAnimation("Reading boiler pressure & Sprint ledgers...", flagNoAnim, flagJSON, func() error {
				var collectErr error
				items, collectErr = status.Collect(root, target)
				return collectErr
			})
			if err != nil {
				failCmd(err)
			}
			if flagJSON {
				_ = printJSON(items)
				return
			}
			fmt.Println(ui.RenderStatusLedger(items))
		},
	}

	rootCmd.AddCommand(statusCmd)
}
