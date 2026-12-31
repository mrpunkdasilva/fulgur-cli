package cmd

import (
	"fmt"

	"github.com/mrpunkdasilva/fulgur-cli/internal/scaffold"
	"github.com/mrpunkdasilva/fulgur-cli/internal/ui"
	"github.com/spf13/cobra"
)

func init() {
	newCmd := &cobra.Command{
		Use:   "new",
		Short: "Forge new projects, MVVM features, API modules, sprints, ADRs, or case studies",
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
			var dest string
			err = ui.RunStageAnimation("Forging client realm from master template...", flagNoAnim, flagJSON, func() error {
				var scErr error
				dest, scErr = scaffold.NewProject(projOpts)
				return scErr
			})
			if err != nil {
				failCmd(err)
			}
			if flagJSON {
				_ = printJSON(map[string]any{"created": dest, "dryRun": projOpts.DryRun})
				return
			}
			fmt.Println(ui.RenderBlueprintCard("Client Project Realm", []string{dest}, projOpts.DryRun))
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
			var dest string
			err := ui.RunStageAnimation("Tempering Ametista-only MVVM feature...", flagNoAnim, flagJSON, func() error {
				var scErr error
				dest, scErr = scaffold.NewFeature(featOpts)
				return scErr
			})
			if err != nil {
				failCmd(err)
			}
			if flagJSON {
				_ = printJSON(map[string]any{"created": dest, "dryRun": featOpts.DryRun})
				return
			}
			fmt.Println(ui.RenderBlueprintCard("MVVM Web Feature", []string{dest}, featOpts.DryRun))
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
			var dest string
			err := ui.RunStageAnimation("Assembling Clean Architecture API gears...", flagNoAnim, flagJSON, func() error {
				var scErr error
				dest, scErr = scaffold.NewAPIModule(apiOpts)
				return scErr
			})
			if err != nil {
				failCmd(err)
			}
			if flagJSON {
				_ = printJSON(map[string]any{"created": dest, "dryRun": apiOpts.DryRun})
				return
			}
			fmt.Println(ui.RenderBlueprintCard("Clean Architecture API Module", []string{dest}, apiOpts.DryRun))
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
			var sprintFile, retroFile string
			err := ui.RunStageAnimation("Inscribing next Sprint & Retro chronicle...", flagNoAnim, flagJSON, func() error {
				var scErr error
				sprintFile, retroFile, scErr = scaffold.NewSprint(sprintOpts)
				return scErr
			})
			if err != nil {
				failCmd(err)
			}
			if flagJSON {
				_ = printJSON(map[string]string{"sprint": sprintFile, "retro": retroFile})
				return
			}
			fmt.Println(ui.RenderBlueprintCard("Sprint & Retro Chronicle", []string{sprintFile, retroFile}, sprintOpts.DryRun))
		},
	}
	sprintCmd.Flags().StringVar(&sprintOpts.ProjectDir, "project", "", "Project directory path (required)")
	sprintCmd.Flags().StringVar(&sprintOpts.Goal, "goal", "", "Sprint goal")
	sprintCmd.Flags().IntVar(&sprintOpts.Days, "days", 7, "Sprint duration in days")
	sprintCmd.Flags().BoolVar(&sprintOpts.DryRun, "dry-run", false, "Preview planned paths without writing")

	// fulgur new adr
	var adrOpts scaffold.ADROptions
	adrCmd := &cobra.Command{
		Use:   "adr",
		Short: "Create the next numbered ADR in <project>/spec/architecture/",
		Run: func(cmd *cobra.Command, args []string) {
			var adrFile string
			err := ui.RunStageAnimation("Sealing Architectural Decision Record in brass...", flagNoAnim, flagJSON, func() error {
				var scErr error
				adrFile, scErr = scaffold.NewADR(adrOpts)
				return scErr
			})
			if err != nil {
				failCmd(err)
			}
			if flagJSON {
				_ = printJSON(map[string]string{"created": adrFile})
				return
			}
			fmt.Println(ui.RenderBlueprintCard("Architectural Decision Record", []string{adrFile}, adrOpts.DryRun))
		},
	}
	adrCmd.Flags().StringVar(&adrOpts.ProjectDir, "project", "", "Project directory path (required)")
	adrCmd.Flags().StringVar(&adrOpts.Title, "title", "", "Decision title (required)")
	adrCmd.Flags().StringVar(&adrOpts.Story, "story", "[to confirm]", "Linked story ID")
	adrCmd.Flags().BoolVar(&adrOpts.DryRun, "dry-run", false, "Preview planned path without writing")

	// fulgur new case-study
	var caseOpts scaffold.CaseStudyOptions
	caseCmd := &cobra.Command{
		Use:   "case-study",
		Short: "Create a dated, LGPD-gated case study draft in <project>/spec/growth/",
		Run: func(cmd *cobra.Command, args []string) {
			var outFile string
			err := ui.RunStageAnimation("Drafting LGPD-gated Guild Case Study...", flagNoAnim, flagJSON, func() error {
				var scErr error
				outFile, scErr = scaffold.NewCaseStudy(caseOpts)
				return scErr
			})
			if err != nil {
				failCmd(err)
			}
			if flagJSON {
				_ = printJSON(map[string]string{"created": outFile})
				return
			}
			fmt.Println(ui.RenderBlueprintCard("LGPD Case Study & 4-Channel Pack", []string{outFile}, caseOpts.DryRun))
		},
	}
	caseCmd.Flags().StringVar(&caseOpts.ProjectDir, "project", "", "Project directory path (required)")
	caseCmd.Flags().StringVar(&caseOpts.Title, "title", "", "Optional case study headline")
	caseCmd.Flags().BoolVar(&caseOpts.DryRun, "dry-run", false, "Preview planned path without writing")

	// fulgur new specs (backfill missing spec templates into existing project)
	var specsOpts scaffold.BootstrapSpecsOptions
	specsCmd := &cobra.Command{
		Use:   "specs",
		Short: "Non-destructively backfill missing AGENTS.md, Makefile & spec/** into a project",
		Run: func(cmd *cobra.Command, args []string) {
			root, err := resolveRoot()
			if err != nil {
				failCmd(err)
			}
			specsOpts.Root = root
			specsOpts.ProjectDir = resolveProjectOrPath(specsOpts.ProjectDir)
			var added []string
			err = ui.RunStageAnimation("Backfilling missing grimoire specs from master template...", flagNoAnim, flagJSON, func() error {
				var bErr error
				added, bErr = scaffold.BootstrapSpecs(specsOpts)
				return bErr
			})
			if err != nil {
				failCmd(err)
			}
			if flagJSON {
				_ = printJSON(map[string]any{"added": added, "count": len(added), "dryRun": specsOpts.DryRun})
				return
			}
			if len(added) == 0 {
				added = []string{"(all template specs already present — zero files needed)"}
			}
			fmt.Println(ui.RenderBlueprintCard("Spec Grimoire Backfill", added, specsOpts.DryRun))
		},
	}
	specsCmd.Flags().StringVar(&specsOpts.ProjectDir, "project", "", "Project directory or slug (required)")
	specsCmd.Flags().BoolVar(&specsOpts.DryRun, "dry-run", false, "Preview missing files without writing")

	newCmd.AddCommand(projectCmd, featureCmd, apiCmd, sprintCmd, adrCmd, caseCmd, specsCmd)
	rootCmd.AddCommand(newCmd)
}
