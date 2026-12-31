package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/mrpunkdasilva/fulgur-cli/internal/checks"
	"github.com/mrpunkdasilva/fulgur-cli/internal/ui"
	"github.com/spf13/cobra"
)

func init() {
	checkCmd := &cobra.Command{
		Use:   "check",
		Short: "Peer through Lady Fulgur's Storm-Glass quality, spec & security gates",
	}

	ametistaCmd := &cobra.Command{
		Use:   "ametista <project-or-web-dir>",
		Short: "Verify strict @opalacorp/ametista compliance (auto-detects web/ or core lib)",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			target := resolveProjectOrPath(args[0])
			var rep checks.Report
			err := ui.RunStageAnimation("Focusing Storm-Glass Lens on Ametista runes...", flagNoAnim, flagJSON, func() error {
				var checkErr error
				rep, checkErr = checks.CheckProjectAmetistaSmart(target)
				return checkErr
			})
			if err != nil {
				failCmd(err)
			}
			printReport("Storm-Glass Gate :: Ametista Compliance", rep)
		},
	}

	secretsCmd := &cobra.Command{
		Use:   "secrets [path-or-slug]",
		Short: "Scan for leaked .env vials and hardcoded secret/token patterns",
		Args:  cobra.MaximumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			target := "."
			if len(args) == 1 {
				target = resolveProjectOrPath(args[0])
			}
			var rep checks.Report
			err := ui.RunStageAnimation("Sweeping dark corridors for exposed secrets...", flagNoAnim, flagJSON, func() error {
				var checkErr error
				rep, checkErr = checks.CheckSecrets(target)
				return checkErr
			})
			if err != nil {
				failCmd(err)
			}
			printReport("Storm-Glass Gate :: Shadow & Secrets Hygiene", rep)
		},
	}

	doctorCmd := &cobra.Command{
		Use:   "doctor <project-or-slug>",
		Short: "Audit project specs, [to confirm] placeholders, Writerside XML & Git health",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			target := resolveProjectOrPath(args[0])
			var rep checks.Report
			err := ui.RunStageAnimation("Inspecting spec grimoires, Writerside XML & Git boiler...", flagNoAnim, flagJSON, func() error {
				var checkErr error
				rep, checkErr = checks.CheckProjectDoctor(target)
				return checkErr
			})
			if err != nil {
				failCmd(err)
			}
			printReport("Storm-Glass Gate :: Project Doctor", rep)
		},
	}

	fleetCmd := &cobra.Command{
		Use:   "fleet",
		Short: "Sweep every active project across Ametista, Secrets, Specs & Git health",
		Run: func(cmd *cobra.Command, args []string) {
			root, err := resolveRoot()
			if err != nil {
				failCmd(err)
			}
			var rows []checks.FleetRow
			err = ui.RunStageAnimation("Sweeping entire Opala fleet with Storm-Glass array...", flagNoAnim, flagJSON, func() error {
				var fErr error
				rows, fErr = checks.FleetAudit(root)
				return fErr
			})
			if err != nil {
				failCmd(err)
			}
			if flagJSON {
				_ = printJSON(rows)
				return
			}
			fmt.Println(ui.RenderFleetMatrix(rows))
		},
	}

	checkCmd.AddCommand(ametistaCmd, secretsCmd, doctorCmd, fleetCmd)
	rootCmd.AddCommand(checkCmd)
}

func resolveProjectOrPath(arg string) string {
	if _, err := os.Stat(arg); err == nil {
		return arg
	}
	if root, err := resolveRoot(); err == nil {
		candidate := filepath.Join(root, "projects", arg)
		if _, sErr := os.Stat(candidate); sErr == nil {
			return candidate
		}
	}
	return arg
}

func printReport(title string, rep checks.Report) {
	if flagJSON {
		_ = printJSON(rep)
		if rep.Failures > 0 {
			os.Exit(2)
		}
		return
	}

	fmt.Println(ui.RenderCheckScroll(title, rep))
	if rep.Failures > 0 {
		os.Exit(2)
	}
}
