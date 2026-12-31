package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// FulgurQuotes holds rotating Steampunk Dark Fantasy lines spoken by Lady Fulgur.
var FulgurQuotes = []string{
	`"From lightning and dark sand, order is forged in storm-glass."`,
	`"Brass gears turn; the aether-forge awaits your blueprint."`,
	`"Every contract sealed in copper, every secret guarded in shadow."`,
	`"No rogue div survives the storm-glass lens."`,
	`"Calibrate the boiler, align the runes, ship before sundown."`,
}

// GearFrames provides smooth clockwork rotation frames (pure ASCII/Unicode, zero emojis).
var GearFrames = []string{
	"[ + ]",
	"[ x ]",
	"[ * ]",
	"[ x ]",
}

// SparkSpinFrames provides a crackling fulgurite aether-spark spinner.
var SparkSpinFrames = []string{
	"◈─·  ",
	"◈──* ",
	"◈───+",
	"◈──* ",
	"◈─·  ",
	"◈*   ",
}

// QuoteForFrame returns a deterministic quote that rotates slowly over time.
func QuoteForFrame(frame int) string {
	idx := (frame / 90) % len(FulgurQuotes)
	if idx < 0 {
		idx = 0
	}
	return FulgurQuotes[idx]
}

// RenderWordmark returns the stylized FULGUR Steampunk block logo shaded
// from molten amber to burnt brownish-orange and weathered bronze.
func RenderWordmark(version string) string {
	lines := []string{
		`███████╗██╗   ██╗██╗      ██████╗ ██╗   ██╗██████╗ `,
		`██╔════╝██║   ██║██║     ██╔════╝ ██║   ██║██╔══██╗`,
		`█████╗  ██║   ██║██║     ██║  ███╗██║   ██║██████╔╝`,
		`██╔══╝  ██║   ██║██║     ██║   ██║██║   ██║██╔══██╗`,
		`██║     ╚██████╔╝███████╗╚██████╔╝╚██████╔╝██║  ██║`,
		`╚═╝      ╚═════╝ ╚══════╝ ╚═════╝  ╚═════╝ ╚═╝  ╚═╝`,
	}
	shades := []lipgloss.Style{
		lipgloss.NewStyle().Foreground(ColorBrightSpark).Bold(true),
		lipgloss.NewStyle().Foreground(ColorMoltenAmber).Bold(true),
		lipgloss.NewStyle().Foreground(ColorBurntOrange).Bold(true),
		lipgloss.NewStyle().Foreground(ColorBurntOrange).Bold(true),
		lipgloss.NewStyle().Foreground(ColorRustSienna).Bold(true),
		lipgloss.NewStyle().Foreground(ColorUmber),
	}

	var b strings.Builder
	for i, l := range lines {
		b.WriteString(shades[i].Render(l))
		b.WriteByte('\n')
	}
	sub := fmt.Sprintf("◈══╡ LADY FULGUR · STORM-GLASS ARTIFICER · %s ╞══◈", version)
	b.WriteString(StyleBrassBold.Render(sub))
	return b.String()
}

// RenderFulgurPortrait renders an animated ASCII portrait of Lady Fulgur:
// a Steampunk Dark Fantasy artificer girl with brass aviator goggles perched
// on her dark hood/hair, high-collared brownish-orange leather coat with brass
// clasps, and a crackling fulgurite lightning rod.
func RenderFulgurPortrait(frame int) string {
	// Subtle eye blink every 28 ticks, and 4-phase lightning/steam animation.
	eyes := "◉   ◉"
	if frame%28 == 26 || frame%28 == 27 {
		eyes = "─   ─"
	}

	sparkTop := "  ·    *  "
	sparkMid := " * "
	sparkLow := " + "
	steam := "  ~  "
	switch (frame / 2) % 4 {
	case 0:
		sparkTop = "  *    ·  "
		sparkMid = " + "
		sparkLow = " · "
		steam = "  ~  "
	case 1:
		sparkTop = "  +  ~ *  "
		sparkMid = " * "
		sparkLow = " + "
		steam = " ~   "
	case 2:
		sparkTop = "  ·  *    "
		sparkMid = " · "
		sparkLow = " * "
		steam = "   ~ "
	case 3:
		sparkTop = "  ~    +  "
		sparkMid = " + "
		sparkLow = " ~ "
		steam = "  ~  "
	}

	goggleStyle := StyleMoltenAmber
	brassStyle := StyleBrassBold
	hairStyle := StyleBurntOrange
	coatStyle := lipgloss.NewStyle().Foreground(ColorRustSienna).Bold(true)
	skinStyle := StyleParchment
	sparkStyle := StyleBrightSpark
	umberStyle := StyleUmber

	rows := []string{
		umberStyle.Render(steam) + sparkStyle.Render(sparkTop) + umberStyle.Render("   .--.   "),
		umberStyle.Render("    .d") + hairStyle.Render("████████") + umberStyle.Render("b.  ") + sparkStyle.Render(sparkMid) + brassStyle.Render(" / /\\ \\ "),
		umberStyle.Render("   d") + hairStyle.Render("██") + goggleStyle.Render("╔╦════╦╗") + hairStyle.Render("██") + umberStyle.Render("b    ") + brassStyle.Render("│ ◆  ◆ │"),
		umberStyle.Render("  d") + hairStyle.Render("██") + goggleStyle.Render("╠╣◈") + brassStyle.Render("══") + goggleStyle.Render("◈╠╣") + hairStyle.Render("███") + umberStyle.Render("b   ") + brassStyle.Render(" \\ \\/ / "),
		umberStyle.Render("  ") + hairStyle.Render("███") + skinStyle.Render("│ ") + StyleBrightSpark.Render(eyes) + skinStyle.Render(" │") + hairStyle.Render("███") + sparkStyle.Render(sparkLow) + brassStyle.Render("   ║║   "),
		umberStyle.Render("  ") + hairStyle.Render("██/") + skinStyle.Render(" \\  ▽  / ") + hairStyle.Render("\\██") + umberStyle.Render("     ") + sparkStyle.Render("*") + brassStyle.Render("║║") + sparkStyle.Render("+  "),
		umberStyle.Render("  ") + hairStyle.Render("`▀") + coatStyle.Render(" ▄╔═════╗▄ ") + hairStyle.Render("▀´") + umberStyle.Render("      ") + brassStyle.Render("║║   "),
		umberStyle.Render("    ") + coatStyle.Render("██║") + brassStyle.Render("◈───◈") + coatStyle.Render("║██") + umberStyle.Render("       ") + brassStyle.Render("╔╩╩╗  "),
		umberStyle.Render("   ") + coatStyle.Render("███║") + brassStyle.Render("  ◆  ") + coatStyle.Render("║███──────") + brassStyle.Render("╣◈◈╠  "),
		umberStyle.Render("  ") + coatStyle.Render("████╚═════╝████") + umberStyle.Render("     ") + brassStyle.Render("╚╦╦╝  "),
		umberStyle.Render("   ") + brassStyle.Render("╚══◈═════◈══╝") + umberStyle.Render("       ") + brassStyle.Render("║║   "),
	}

	return strings.Join(rows, "\n")
}

// RenderFulgurBust renders a compact 6-line animated portrait of Lady Fulgur
// designed specifically for shorter terminal panels (e.g. VS Code integrated terminal).
func RenderFulgurBust(frame int) string {
	eyes := "◉   ◉"
	if frame%28 >= 26 {
		eyes = "─   ─"
	}
	sparks := [][2]string{
		{"* ", " +"},
		{"+ ", " ~"},
		{"~ ", " *"},
		{"· ", " +"},
	}[(frame/2)%4]

	return strings.Join([]string{
		StyleBrightSpark.Render(" "+sparks[0]) + StyleBurntOrange.Render("▄██") + StyleMoltenAmber.Render("╔╦══╦╗") + StyleBurntOrange.Render("██▄") + StyleBrightSpark.Render(sparks[1]) + StyleBrassBold.Render("  /\\"),
		StyleBurntOrange.Render("  ██") + StyleMoltenAmber.Render("╠╣◈") + StyleBrassBold.Render("══") + StyleMoltenAmber.Render("◈╠╣") + StyleBurntOrange.Render("██") + StyleBrassBold.Render("   │◈│"),
		StyleBurntOrange.Render("  ██") + StyleParchment.Render("│ ") + StyleBrightSpark.Render(eyes) + StyleParchment.Render(" │") + StyleBurntOrange.Render("██") + StyleBrassBold.Render("  ║║"),
		StyleBurntOrange.Render("  `▀") + StyleParchment.Render(" \\  ▽  / ") + StyleBurntOrange.Render("▀´") + StyleBrightSpark.Render("*") + StyleBrassBold.Render(" ║║"),
		StyleUmber.Render("   ▄") + StyleBurntOrange.Render("██║") + StyleBrassBold.Render("◈─◈") + StyleBurntOrange.Render("║██") + StyleUmber.Render("▄──") + StyleBrassBold.Render("╣◈╠"),
		StyleBrassBold.Render("   ╚══◈═══◈══╝   ║║"),
	}, "\n")
}

// RenderClockworkMedallion renders an animated 5-line brass gear widget.
func RenderClockworkMedallion(frame int) string {
	phase := (frame / 2) % 2
	if phase == 0 {
		return strings.Join([]string{
			StyleBrass.Render("   ▄───▄   "),
			StyleMoltenAmber.Render(" ▄▀  │  ▀▄ "),
			StyleBrightSpark.Render("│ ───◈─── │"),
			StyleMoltenAmber.Render(" ▀▄  │  ▄▀ "),
			StyleBrass.Render("   ▀───▀   "),
		}, "\n")
	}
	return strings.Join([]string{
		StyleBrass.Render("   ▄───▄   "),
		StyleMoltenAmber.Render(" ▄▀ \\ / ▀▄ "),
		StyleBrightSpark.Render("│    ◈    │"),
		StyleMoltenAmber.Render(" ▀▄ / \\ ▄▀ "),
		StyleBrass.Render("   ▀───▀   "),
	}, "\n")
}

// RenderBrassGauge renders a Steampunk copper/amber progress bar (`███▒▒░░`).
func RenderBrassGauge(done, total, width int) string {
	if width < 6 {
		width = 6
	}
	if total <= 0 {
		return StyleUmber.Render("[" + strings.Repeat("·", width) + "]") + " " + StyleMuted.Render("0/0")
	}
	filled := (done * width) / total
	if filled > width {
		filled = width
	}
	if filled < 0 {
		filled = 0
	}
	empty := width - filled
	bar := StyleMoltenAmber.Render(strings.Repeat("█", filled)) +
		StyleUmber.Render(strings.Repeat("░", empty))
	return StyleBrass.Render("[") + bar + StyleBrass.Render("]") +
		fmt.Sprintf(" %s", StyleParchment.Render(fmt.Sprintf("%d/%d", done, total)))
}
