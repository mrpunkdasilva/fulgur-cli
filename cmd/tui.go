package cmd

import (
	"fmt"
	"strings"
	"time"

	"github.com/mrpunkdasilva/fulgur-cli/internal/ui"
	"github.com/spf13/cobra"
)

func init() {
	tuiCmd := &cobra.Command{
		Use:   "tui",
		Short: "Open Lady Fulgur's full-screen interactive Steampunk Command Deck",
		Run: func(cmd *cobra.Command, args []string) {
			root, rootErr := resolveRoot()
			if err := ui.RunTUI(root, Version, rootErr); err != nil {
				failCmd(err)
			}
		},
	}

	var animateBanner bool
	bannerCmd := &cobra.Command{
		Use:   "banner",
		Short: "Display Lady Fulgur's Steampunk Dark Fantasy ASCII portrait & crest",
		Run: func(cmd *cobra.Command, args []string) {
			if animateBanner && ui.AnimationsEnabled(flagNoAnim, flagJSON) {
				frames := 16
				var prevLines int
				for f := 0; f < frames; f++ {
					rendered := ui.RenderHeroBanner(Version, f*2)
					if f > 0 && prevLines > 0 {
						fmt.Printf("\x1b[%dA", prevLines)
					}
					fmt.Println(rendered)
					prevLines = strings.Count(rendered, "\n") + 1
					time.Sleep(75 * time.Millisecond)
				}
				return
			}
			fmt.Println(ui.RenderHeroBanner(Version, 0))
		},
	}
	bannerCmd.Flags().BoolVar(&animateBanner, "animate", true, "Animate lightning sparks and brass steam")

	rootCmd.AddCommand(tuiCmd, bannerCmd)
}
