package cmd

import (
	"fmt"

	"github.com/mrpunkdasilva/opala-consultoria/fulgur/internal/status"
	"github.com/spf13/cobra"
)

func init() {
	statusCmd := &cobra.Command{
		Use:   "status [slug|path|all]",
		Short: "Show Sprint task progress and blockers across projects",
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
			items, err := status.Collect(root, target)
			if err != nil {
				failCmd(err)
			}
			if flagJSON {
				_ = printJSON(items)
				return
			}
			fmt.Println("Project                | Fronts           | Backlog | Flags   | Latest Sprint | Sprint Tasks")
			fmt.Println("-----------------------+------------------+---------+---------+---------------+-------------")
			for _, it := range items {
				fmt.Printf("%-22s | w:%-3s m:%-3s a:%-3s | US:%-3d | Blk:%-3d | %-13s | tasks %d/%d\n",
					it.Name, yesNo(it.HasWeb), yesNo(it.HasMobile), yesNo(it.HasAPI),
					it.Stories, it.Blocked, it.LatestSprint, it.DoneTasks, it.TotalTasks)
			}
		},
	}

	rootCmd.AddCommand(statusCmd)
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}
