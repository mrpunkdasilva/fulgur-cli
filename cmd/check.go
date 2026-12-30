package cmd

import (
	"fmt"
	"os"

	"github.com/mrpunkdasilva/opala-consultoria/fulgur/internal/checks"
	"github.com/spf13/cobra"
)

func init() {
	checkCmd := &cobra.Command{
		Use:   "check",
		Short: "Run Opala Consultoria quality & security gates",
	}

	ametistaCmd := &cobra.Command{
		Use:   "ametista <web-dir>",
		Short: "Verify strict @opalacorp/ametista compliance in web/",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			rep, err := checks.CheckAmetista(args[0])
			if err != nil {
				failCmd(err)
			}
			printReport(rep)
		},
	}

	secretsCmd := &cobra.Command{
		Use:   "secrets [path]",
		Short: "Scan for leaked .env files and hardcoded secret/token patterns",
		Args:  cobra.MaximumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			target := "."
			if len(args) == 1 {
				target = args[0]
			}
			rep, err := checks.CheckSecrets(target)
			if err != nil {
				failCmd(err)
			}
			printReport(rep)
		},
	}

	checkCmd.AddCommand(ametistaCmd, secretsCmd)
	rootCmd.AddCommand(checkCmd)
}

func printReport(rep checks.Report) {
	if flagJSON {
		_ = printJSON(rep)
		if rep.Failures > 0 {
			os.Exit(2)
		}
		return
	}

	for _, f := range rep.Findings {
		switch f.Level {
		case "ok":
			fmt.Printf("[OK]   %s\n", f.Message)
		case "warn":
			fmt.Printf("[WARN] %s\n", f.Message)
		case "fail":
			fmt.Printf("[FAIL] %s\n", f.Message)
		}
		if f.Details != "" {
			fmt.Println(f.Details)
		}
	}
	fmt.Printf("Summary: %d failure(s), %d warning(s).\n", rep.Failures, rep.Warnings)
	if rep.Failures > 0 {
		if rep.Action != "" {
			fmt.Printf("Action: %s\n", rep.Action)
		}
		os.Exit(2)
	}
}
