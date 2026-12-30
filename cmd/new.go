package cmd

import (
	"fmt"

	"github.com/mrpunkdasilva/opala-consultoria/fulgur/internal/scaffold"
	"github.com/spf13/cobra"
)

func init() {
	newCmd := &cobra.Command{
		Use:   "new",
		Short: "Scaffold projects, features, API modules, sprints, ADRs, or case studies",
	}

	// fulgur new project
	var projOpts scaffold.ProjectOptions
	projectCmd := &cobra.Command{
		Use:   "project",
		Short: "Scaffold a new client project from projects/_template",
		Run: func(cmd *cobra.Command, args []string) {
			root, err := resolveRoot()
			if err != nil {
				failCmd(err)
			}
			projOpts.Root = root
			dest, err := scaffold.NewProject(projOpts)
			if err != nil {
				failCmd(err)
			}
			if flagJSON {
				_ = printJSON(map[string]any{"created": dest, "dryRun": projOpts.DryRun})
				return
			}
			if projOpts.DryRun {
				fmt.Printf("[dry-run] Would scaffold project at: %s\n", dest)
				return
			}
			fmt.Printf("Done! Scaffolded project at: %s\n", dest)
		},
	}
	projectCmd.Flags().StringVar(&projOpts.Slug, "slug", "", "Directory name in kebab-case (required)")
	projectCmd.Flags().StringVar(&projOpts.Name, "name", "", "Human-readable project name (required)")
	projectCmd.Flags().StringVar(&projOpts.WebStack, "web", "next", "Web stack: next | vite | astro | none")
	projectCmd.Flags().StringVar(&projOpts.MobileStack, "mobile", "none", "Mobile stack: flutter | rn | none")
	projectCmd.Flags().StringVar(&projOpts.APIStack, "api", "next", "API stack: nest | next | node | none")
	projectCmd.Flags().StringVar(&projOpts.Ticket, "ticket", "[to confirm]", "Approved ticket in BRL")
	projectCmd.Flags().StringVar(&projOpts.Goal, "goal", "[to confirm]", "Primary business goal / KPI")
	projectCmd.Flags().StringVar(&projOpts.TargetDir, "target-dir", "", "Override parent directory")
	projectCmd.Flags().BoolVar(&projOpts.DryRun, "dry-run", false, "Print planned path without writing files")

	// fulgur new feature
	var featOpts scaffold.FeatureOptions
	var noComp bool
	featureCmd := &cobra.Command{
		Use:   "feature",
		Short: "Scaffold a Duo-style MVVM web feature (Ametista-only)",
		Run: func(cmd *cobra.Command, args []string) {
			featOpts.WithComponent = !noComp
			dest, err := scaffold.NewFeature(featOpts)
			if err != nil {
				failCmd(err)
			}
			if flagJSON {
				_ = printJSON(map[string]any{"created": dest, "dryRun": featOpts.DryRun})
				return
			}
			if featOpts.DryRun {
				fmt.Printf("[dry-run] Would scaffold feature at: %s\n", dest)
				return
			}
			fmt.Printf("Done! Generated MVVM feature at: %s\n", dest)
		},
	}
	featureCmd.Flags().StringVar(&featOpts.TargetDir, "target", "", "Parent route directory (required)")
	featureCmd.Flags().StringVar(&featOpts.Name, "name", "", "Feature name in kebab-case (required)")
	featureCmd.Flags().BoolVar(&noComp, "no-component", false, "Skip starter card component")
	featureCmd.Flags().BoolVar(&featOpts.WithData, "with-data", false, "Generate data presets file")
	featureCmd.Flags().BoolVar(&featOpts.WithUtils, "with-utils", false, "Generate utils file")
	featureCmd.Flags().BoolVar(&featOpts.DryRun, "dry-run", false, "Preview without writing files")

	// fulgur new api
	var apiOpts scaffold.APIOptions
	apiCmd := &cobra.Command{
		Use:   "api",
		Short: "Scaffold a Clean Architecture API resource module",
		Run: func(cmd *cobra.Command, args []string) {
			dest, err := scaffold.NewAPIModule(apiOpts)
			if err != nil {
				failCmd(err)
			}
			if flagJSON {
				_ = printJSON(map[string]any{"created": dest, "dryRun": apiOpts.DryRun})
				return
			}
			if apiOpts.DryRun {
				fmt.Printf("[dry-run] Would scaffold API module at: %s\n", dest)
				return
			}
			fmt.Printf("Done! Generated API module at: %s\n", dest)
		},
	}
	apiCmd.Flags().StringVar(&apiOpts.TargetDir, "target", "", "Parent API directory (required)")
	apiCmd.Flags().StringVar(&apiOpts.Name, "name", "", "Singular resource name in kebab-case (required)")
	apiCmd.Flags().StringVar(&apiOpts.Mode, "mode", "next", "Entry style: next | generic")
	apiCmd.Flags().BoolVar(&apiOpts.DryRun, "dry-run", false, "Preview without writing files")

	// fulgur new sprint
	var sprintOpts scaffold.SprintOptions
	sprintCmd := &cobra.Command{
		Use:   "sprint",
		Short: "Create the next numbered sprint-XX.md and retro-XX.md",
		Run: func(cmd *cobra.Command, args []string) {
			sprintFile, retroFile, err := scaffold.NewSprint(sprintOpts)
			if err != nil {
				failCmd(err)
			}
			if flagJSON {
				_ = printJSON(map[string]string{"sprint": sprintFile, "retro": retroFile})
				return
			}
			fmt.Printf("Created:\n  %s\n  %s\n", sprintFile, retroFile)
		},
	}
	sprintCmd.Flags().StringVar(&sprintOpts.ProjectDir, "project", "", "Project directory path (required)")
	sprintCmd.Flags().StringVar(&sprintOpts.Goal, "goal", "", "Sprint goal")
	sprintCmd.Flags().IntVar(&sprintOpts.Days, "days", 7, "Sprint duration in days")

	// fulgur new adr
	var adrOpts scaffold.ADROptions
	adrCmd := &cobra.Command{
		Use:   "adr",
		Short: "Create the next numbered ADR in <project>/spec/architecture/",
		Run: func(cmd *cobra.Command, args []string) {
			adrFile, err := scaffold.NewADR(adrOpts)
			if err != nil {
				failCmd(err)
			}
			if flagJSON {
				_ = printJSON(map[string]string{"created": adrFile})
				return
			}
			fmt.Printf("Created: %s\n", adrFile)
		},
	}
	adrCmd.Flags().StringVar(&adrOpts.ProjectDir, "project", "", "Project directory path (required)")
	adrCmd.Flags().StringVar(&adrOpts.Title, "title", "", "Decision title (required)")
	adrCmd.Flags().StringVar(&adrOpts.Story, "story", "[to confirm]", "Linked story ID")

	// fulgur new case-study
	var caseOpts scaffold.CaseStudyOptions
	caseCmd := &cobra.Command{
		Use:   "case-study",
		Short: "Create a dated, LGPD-gated case study draft in <project>/spec/growth/",
		Run: func(cmd *cobra.Command, args []string) {
			outFile, err := scaffold.NewCaseStudy(caseOpts)
			if err != nil {
				failCmd(err)
			}
			if flagJSON {
				_ = printJSON(map[string]string{"created": outFile})
				return
			}
			fmt.Printf("Created: %s\n", outFile)
		},
	}
	caseCmd.Flags().StringVar(&caseOpts.ProjectDir, "project", "", "Project directory path (required)")
	caseCmd.Flags().StringVar(&caseOpts.Title, "title", "", "Optional case study headline")

	newCmd.AddCommand(projectCmd, featureCmd, apiCmd, sprintCmd, adrCmd, caseCmd)
	rootCmd.AddCommand(newCmd)
}
