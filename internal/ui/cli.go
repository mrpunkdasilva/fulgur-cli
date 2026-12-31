package ui

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/mrpunkdasilva/fulgur-cli/internal/checks"
	"github.com/mrpunkdasilva/fulgur-cli/internal/inspector"
	"github.com/mrpunkdasilva/fulgur-cli/internal/status"
	"github.com/spf13/cobra"
)

// RenderHeroBanner renders Lady Fulgur's ASCII portrait alongside the
// brownish-orange Steampunk wordmark and an atmospheric quote.
func RenderHeroBanner(version string, frame int) string {
	portrait := RenderFulgurPortrait(frame)
	rightBlock := lipgloss.JoinVertical(
		lipgloss.Left,
		RenderWordmark(version),
		"",
		StyleQuote.Render("  "+QuoteForFrame(frame)),
		StyleMuted.Render("  Opala Consultoria · Aether-Forge CLI & Stdio MCP Conduit"),
	)

	joined := lipgloss.JoinHorizontal(lipgloss.Center, portrait, "   ", rightBlock)
	return StyleCopperPanel.Render(joined)
}

// RenderCompactHeader renders a single-panel Steampunk title bar for subcommands.
func RenderCompactHeader(title, subtitle string) string {
	head := StyleBurntOrange.Render("◈══╡ "+strings.ToUpper(title)+" ╞══◈")
	if subtitle != "" {
		head += "  " + StyleMuted.Render(subtitle)
	}
	return head
}

// RunStageAnimation runs a brief, high-speed Steampunk clockwork & lightning
// animation in interactive terminals while executing fn (or right before printing).
func RunStageAnimation(label string, noAnim, jsonOut bool, fn func() error) error {
	if !AnimationsEnabled(noAnim, jsonOut) {
		return fn()
	}

	doneCh := make(chan error, 1)
	go func() {
		doneCh <- fn()
	}()

	// Show at least 6 snappy frames (~270ms) so the clockwork ignition feels alive,
	// while never artificially blocking longer than necessary once work completes.
	minTicks := 6
	tick := 0
	ticker := time.NewTicker(45 * time.Millisecond)
	defer ticker.Stop()

	var fnErr error
	finished := false

	for !finished || tick < minTicks {
		select {
		case err := <-doneCh:
			fnErr = err
			finished = true
		case <-ticker.C:
			gear := GearFrames[tick%len(GearFrames)]
			spark := SparkSpinFrames[tick%len(SparkSpinFrames)]
			barWidth := 16
			pos := tick % barWidth
			bar := strings.Repeat("═", pos) + "◈" + strings.Repeat("─", barWidth-pos-1)

			line := fmt.Sprintf("\r%s %s %s %s ",
				StyleBrassBold.Render(gear),
				StyleBrightSpark.Render(spark),
				StyleBurntOrange.Render("["+bar+"]"),
				StyleParchment.Render(label),
			)
			fmt.Fprint(os.Stderr, line)
			tick++
		}
	}

	// Clear transient spinner line on stderr.
	fmt.Fprintf(os.Stderr, "\r%s\r", strings.Repeat(" ", len(label)+46))
	return fnErr
}

// RenderStatusLedger renders the Sprint & project dashboard in a Steampunk copper frame.
func RenderStatusLedger(items []status.ProjectStatus) string {
	var b strings.Builder
	b.WriteString(RenderCompactHeader("Aether-Forge Project Ledger", fmt.Sprintf("%d active realms", len(items))))
	b.WriteString("\n\n")

	header := fmt.Sprintf("  %-22s │ %-17s │ %-7s │ %-8s │ %-13s │ %s",
		"REALM / PROJECT", "ACTIVE FRONTS", "STORIES", "BLOCKERS", "SPRINT", "BOILER GAUGE")
	b.WriteString(StyleBrassBold.Render(header) + "\n")
	b.WriteString(StyleUmber.Render("  "+strings.Repeat("═", 23)+"╪"+strings.Repeat("═", 19)+"╪"+strings.Repeat("═", 9)+"╪"+strings.Repeat("═", 10)+"╪"+strings.Repeat("═", 15)+"╪"+strings.Repeat("═", 19)) + "\n")

	totalStories := 0
	totalBlocked := 0
	for _, it := range items {
		totalStories += it.Stories
		totalBlocked += it.Blocked

		fronts := fmt.Sprintf("%s %s %s",
			renderFrontTag("WEB", it.HasWeb),
			renderFrontTag("MOB", it.HasMobile),
			renderFrontTag("API", it.HasAPI),
		)

		usStr := StyleParchment.Render(fmt.Sprintf("US:%-3d", it.Stories))
		var blkStr string
		if it.Blocked > 0 {
			blkStr = StyleTextFail.Render(fmt.Sprintf("BLK:%-3d", it.Blocked))
		} else {
			blkStr = StyleTextOK.Render("CLEAR  ")
		}

		sprintStr := StyleMuted.Render(fmt.Sprintf("%-13s", it.LatestSprint))
		if it.LatestSprint != "none" {
			sprintStr = StyleBrass.Render(fmt.Sprintf("%-13s", it.LatestSprint))
		}

		gauge := RenderBrassGauge(it.DoneTasks, it.TotalTasks, 10)
		name := StyleBurntOrange.Render(fmt.Sprintf("%-22s", truncate(it.Name, 22)))

		row := fmt.Sprintf("  %s %s %s %s %s %s %s %s %s %s %s",
			name, StyleUmber.Render("│"),
			fronts, StyleUmber.Render("│"),
			usStr, StyleUmber.Render(" │"),
			blkStr, StyleUmber.Render(" │"),
			sprintStr, StyleUmber.Render("│"),
			gauge,
		)
		b.WriteString(row + "\n")
	}

	footer := fmt.Sprintf("  ◈ Realms: %d   ◈ Backlog Stories: %d   ◈ Active Blockers: %d",
		len(items), totalStories, totalBlocked)
	b.WriteString("\n" + StyleBrass.Render(footer))

	return StyleCopperPanel.Render(b.String())
}

func renderFrontTag(label string, active bool) string {
	if active {
		return lipgloss.NewStyle().
			Foreground(ColorObsidian).
			Background(ColorBurntOrange).
			Bold(true).
			Render(" " + label + " ")
	}
	return lipgloss.NewStyle().
		Foreground(ColorIronBorder).
		Background(ColorDarkMahogany).
		Render(" " + label + " ")
}

// RenderCheckScroll renders an Ametista or Secrets policy report inside a Steampunk scroll.
func RenderCheckScroll(gateTitle string, rep checks.Report) string {
	var b strings.Builder
	b.WriteString(RenderCompactHeader(gateTitle, rep.Target))
	b.WriteString("\n\n")

	for _, f := range rep.Findings {
		var badge string
		var msgStyle lipgloss.Style
		switch f.Level {
		case "ok":
			badge = StyleBadgeOK.Render("PASS")
			msgStyle = StyleParchment
		case "warn":
			badge = StyleBadgeWarn.Render("WARN")
			msgStyle = StyleTextWarn
		case "fail":
			badge = StyleBadgeFail.Render("FAIL")
			msgStyle = StyleTextFail
		default:
			badge = StyleBadgeCopper.Render("INFO")
			msgStyle = StyleParchment
		}
		b.WriteString(fmt.Sprintf("  %s  %s\n", badge, msgStyle.Render(f.Message)))
		if f.Details != "" {
			for _, dl := range strings.Split(f.Details, "\n") {
				if strings.TrimSpace(dl) == "" {
					continue
				}
				b.WriteString("          " + StyleMuted.Render("└─ "+dl) + "\n")
			}
		}
	}

	b.WriteByte('\n')
	verdict := StyleBadgeOK.Render("SEALED & VERIFIED")
	panelStyle := StyleCopperPanel
	if rep.Failures > 0 {
		verdict = StyleBadgeFail.Render("FURNACE BREACH — GATE BLOCKED")
		panelStyle = StyleCopperPanel.BorderForeground(ColorDanger)
	} else if rep.Warnings > 0 {
		verdict = StyleBadgeWarn.Render("PASSED WITH CAUTION GAUGES")
	}

	b.WriteString(fmt.Sprintf("  %s   %s\n",
		verdict,
		StyleBrass.Render(fmt.Sprintf("Failures: %d  ·  Warnings: %d", rep.Failures, rep.Warnings)),
	))

	if rep.Action != "" {
		b.WriteString("\n  " + StyleTextFail.Render("◈ Directive: "+rep.Action))
	}

	return panelStyle.Render(b.String())
}

// RenderBlueprintCard renders a stylized confirmation panel for scaffold commands.
func RenderBlueprintCard(blueprintKind string, paths []string, dryRun bool) string {
	var b strings.Builder
	badge := StyleBadgeCopper.Render("FORGED")
	title := "Clockwork Blueprint Sealed"
	if dryRun {
		badge = StyleBadgeWarn.Render("DRY-RUN")
		title = "Phantom Blueprint Preview (No Files Written)"
	}

	b.WriteString(RenderCompactHeader(title, blueprintKind) + "\n\n")
	for _, p := range paths {
		b.WriteString(fmt.Sprintf("  %s  %s\n", badge, StyleBrightSpark.Render(p)))
	}
	b.WriteString("\n  " + StyleQuote.Render(`"May its gears turn true and its contracts hold fast."`))
	return StyleCopperPanel.Render(b.String())
}

// RenderInsigniaCard renders the GitHub labels provisioning output.
func RenderInsigniaCard(repo string, logs []string, dryRun bool) string {
	var b strings.Builder
	mode := "APPLIED"
	badge := StyleBadgeOK.Render(mode)
	if dryRun {
		mode = "DRY-RUN"
		badge = StyleBadgeWarn.Render(mode)
	}
	b.WriteString(RenderCompactHeader("Brass Guild Insignias", repo) + "\n\n")
	limit := len(logs)
	preview := 8
	if limit > preview {
		for _, l := range logs[:preview] {
			b.WriteString("  " + StyleMuted.Render("◈ "+l) + "\n")
		}
		b.WriteString(fmt.Sprintf("  %s\n", StyleBrass.Render(fmt.Sprintf("... and %d more insignias forged.", limit-preview))))
	} else {
		for _, l := range logs {
			b.WriteString("  " + StyleMuted.Render("◈ "+l) + "\n")
		}
	}
	b.WriteString(fmt.Sprintf("\n  %s  %s", badge, StyleParchment.Render(fmt.Sprintf("%d standard Opala labels processed for %s.", len(logs), repo))))
	return StyleCopperPanel.Render(b.String())
}

// RenderErrorBanner prints a stylized crimson-copper error panel to stderr.
func RenderErrorBanner(err error) string {
	content := fmt.Sprintf("%s  %s",
		StyleBadgeFail.Render("BOILER FAULT"),
		StyleTextFail.Render(err.Error()),
	)
	return StyleCopperPanel.BorderForeground(ColorDanger).Render(content)
}

// RenderSteampunkHelp renders a custom Steampunk Dark Fantasy help screen for Cobra.
func RenderSteampunkHelp(cmd *cobra.Command, version string) string {
	var b strings.Builder
	if cmd == cmd.Root() {
		b.WriteString(RenderHeroBanner(version, 0) + "\n\n")
	} else {
		b.WriteString(RenderCompactHeader(cmd.CommandPath(), cmd.Short) + "\n\n")
	}

	if cmd.Long != "" && cmd != cmd.Root() {
		b.WriteString("  " + StyleParchment.Render(cmd.Long) + "\n\n")
	}

	var section strings.Builder
	section.WriteString(StyleBurntOrange.Render("◈ INVOCATION") + "\n")
	section.WriteString("  " + StyleBrightSpark.Render(cmd.UseLine()) + "\n")

	if cmd.HasAvailableSubCommands() {
		section.WriteString("\n" + StyleBurntOrange.Render("◈ AETHER-FORGE MECHANISMS (COMMANDS)") + "\n")
		for _, sub := range cmd.Commands() {
			if !sub.IsAvailableCommand() && sub.Name() != "help" {
				continue
			}
			section.WriteString(fmt.Sprintf("  %-16s %s\n",
				StyleBrassBold.Render(sub.Name()),
				StyleParchment.Render(sub.Short),
			))
		}
	}

	if cmd.HasAvailableLocalFlags() {
		section.WriteString("\n" + StyleBurntOrange.Render("◈ BRASS DIALS (FLAGS)") + "\n")
		section.WriteString(StyleMuted.Render(cmd.LocalFlags().FlagUsages()))
	}

	if cmd.HasAvailableInheritedFlags() {
		section.WriteString("\n" + StyleBurntOrange.Render("◈ GLOBAL CONDUIT DIALS") + "\n")
		section.WriteString(StyleMuted.Render(cmd.InheritedFlags().FlagUsages()))
	}

	section.WriteString("\n" + StyleBrass.Render("Tip: Run `fulgur` (or `fulgur tui`) in a terminal to open Lady Fulgur's interactive Steampunk Command Deck."))
	b.WriteString(StyleRivetCard.Render(strings.TrimRight(section.String(), "\n")))
	b.WriteByte('\n')
	return b.String()
}

func truncate(s string, max int) string {
	if max <= 1 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max-1]) + "…"
}

// ShortenPath strips a workspace root prefix so paths stay readable inside narrow panels.
func ShortenPath(text, root string) string {
	if root == "" {
		return text
	}
	cleanRoot := strings.TrimRight(root, "/") + "/"
	return strings.ReplaceAll(text, cleanRoot, "")
}

// WrapPlain splits plain text into lines of at most width runes without breaking ANSI sequences.
func WrapPlain(text string, width int) []string {
	if width < 16 {
		width = 16
	}
	var out []string
	for _, rawLine := range strings.Split(text, "\n") {
		line := strings.TrimRight(rawLine, "\r")
		if len([]rune(line)) <= width {
			out = append(out, line)
			continue
		}
		words := strings.Fields(line)
		if len(words) == 0 {
			out = append(out, "")
			continue
		}
		cur := words[0]
		for _, w := range words[1:] {
			if len([]rune(cur))+1+len([]rune(w)) <= width {
				cur += " " + w
			} else {
				out = append(out, cur)
				cur = w
			}
		}
		// Hard-break any single token (like a huge path) still exceeding width.
		for len([]rune(cur)) > width {
			r := []rune(cur)
			out = append(out, string(r[:width]))
			cur = string(r[width:])
		}
		if cur != "" {
			out = append(out, cur)
		}
	}
	return out
}

// FormatCheckLines formats a checks.Report as width-safe styled lines (no outer box),
// ready for scrollable TUI viewports without nested border wrapping.
func FormatCheckLines(gateTitle string, rep checks.Report, root string, maxWidth int) []string {
	if maxWidth < 36 {
		maxWidth = 36
	}
	var lines []string
	target := ShortenPath(rep.Target, root)
	lines = append(lines, RenderCompactHeader(gateTitle, truncate(target, maxInt(16, maxWidth-len(gateTitle)-14))))
	lines = append(lines, "")

	msgWidth := maxInt(20, maxWidth-12)
	for _, f := range rep.Findings {
		var badge string
		var msgStyle lipgloss.Style
		switch f.Level {
		case "ok":
			badge = StyleBadgeOK.Render("PASS")
			msgStyle = StyleParchment
		case "warn":
			badge = StyleBadgeWarn.Render("WARN")
			msgStyle = StyleTextWarn
		case "fail":
			badge = StyleBadgeFail.Render("FAIL")
			msgStyle = StyleTextFail
		default:
			badge = StyleBadgeCopper.Render("INFO")
			msgStyle = StyleParchment
		}

		wrapped := WrapPlain(ShortenPath(f.Message, root), msgWidth)
		for i, wl := range wrapped {
			if i == 0 {
				lines = append(lines, fmt.Sprintf(" %s  %s", badge, msgStyle.Render(wl)))
			} else {
				lines = append(lines, "         "+msgStyle.Render(wl))
			}
		}
		if f.Details != "" {
			for _, dl := range strings.Split(ShortenPath(f.Details, root), "\n") {
				dl = strings.TrimSpace(dl)
				if dl == "" {
					continue
				}
				for _, wdl := range WrapPlain("└─ "+dl, msgWidth) {
					lines = append(lines, "         "+StyleMuted.Render(wdl))
				}
			}
		}
	}

	lines = append(lines, "")
	verdict := StyleBadgeOK.Render("SEALED & VERIFIED")
	if rep.Failures > 0 {
		verdict = StyleBadgeFail.Render("FURNACE BREACH — BLOCKED")
	} else if rep.Warnings > 0 {
		verdict = StyleBadgeWarn.Render("PASSED WITH CAUTION GAUGES")
	}
	lines = append(lines, fmt.Sprintf(" %s  %s",
		verdict,
		StyleBrass.Render(fmt.Sprintf("Failures: %d · Warnings: %d", rep.Failures, rep.Warnings)),
	))
	if rep.Action != "" {
		for _, al := range WrapPlain("◈ Directive: "+ShortenPath(rep.Action, root), maxWidth-4) {
			lines = append(lines, " "+StyleTextFail.Render(al))
		}
	}
	return lines
}

// RenderFleetMatrix renders a multi-project Fleet Health Matrix panel.
func RenderFleetMatrix(rows []checks.FleetRow) string {
	lines := FormatFleetLines(rows, 108)
	return StyleCopperPanel.Render(strings.Join(lines, "\n"))
}

// FormatFleetLines formats the multi-project Fleet Audit table as width-safe lines.
func FormatFleetLines(rows []checks.FleetRow, maxWidth int) []string {
	var lines []string
	lines = append(lines, RenderCompactHeader("Storm-Glass Fleet Matrix", fmt.Sprintf("%d realms audited", len(rows))))
	lines = append(lines, "")
	hdr := fmt.Sprintf(" %-20s │ %-8s │ %-7s │ %-6s │ %-9s │ %s",
		"REALM", "AMETISTA", "SECRETS", "SPECS", "GIT", "DETECTED STACK")
	lines = append(lines, StyleBrassBold.Render(hdr))
	lines = append(lines, StyleUmber.Render(" "+strings.Repeat("═", 21)+"╪"+strings.Repeat("═", 10)+"╪"+strings.Repeat("═", 9)+"╪"+strings.Repeat("═", 8)+"╪"+strings.Repeat("═", 11)+"╪"+strings.Repeat("═", maxInt(14, maxWidth-70))))

	stackMax := maxInt(14, maxWidth-68)
	for _, r := range rows {
		row := fmt.Sprintf(" %s │ %s │ %s │ %s │ %-9s │ %s",
			StyleBurntOrange.Render(fmt.Sprintf("%-20s", truncate(r.Name, 20))),
			formatGateCell(r.AmetistaState, 8),
			formatGateCell(r.SecretsState, 7),
			formatGateCell(r.SpecsState, 6),
			formatPlainGit(r.GitState, 9),
			StyleMuted.Render(truncate(r.Stack, stackMax)),
		)
		lines = append(lines, row)
	}
	return lines
}

func formatGateCell(state string, width int) string {
	padded := fmt.Sprintf("%-*s", width, state)
	switch state {
	case "PASS", "CORE":
		return StyleTextOK.Render(padded)
	case "WARN", "MISS":
		return StyleTextWarn.Render(padded)
	case "FAIL":
		return StyleTextFail.Render(padded)
	default:
		return StyleMuted.Render(padded)
	}
}

func formatPlainGit(state string, width int) string {
	padded := fmt.Sprintf("%-*s", width, truncate(state, width))
	switch {
	case state == "CLEAN":
		return StyleTextOK.Render(padded)
	case strings.HasPrefix(state, "DIRTY"):
		return StyleTextWarn.Render(padded)
	default:
		return StyleMuted.Render(padded)
	}
}

// RenderDossierCard formats a single project's deep technical dossier for CLI output.
func RenderDossierCard(d inspector.ProjectDossier) string {
	lines := FormatDossierLines(d, 86)
	return StyleCopperPanel.Render(strings.Join(lines, "\n"))
}

// FormatDossierLines builds width-safe styled lines for a ProjectDossier.
func FormatDossierLines(d inspector.ProjectDossier, maxWidth int) []string {
	if maxWidth < 34 {
		maxWidth = 34
	}
	var lines []string
	tag := "CLIENT REALM"
	if d.IsCoreAmetista {
		tag = "CORE DESIGN SYSTEM"
	}
	lines = append(lines, StyleBrassBold.Render("◈ ALCHEMICAL DOSSIER :: "+strings.ToUpper(d.Name))+"  "+StyleBadgeCopper.Render(tag))
	lines = append(lines, "")

	fronts := fmt.Sprintf("%s %s %s %s %s",
		renderFrontTag("WEB", d.HasWeb),
		renderFrontTag("MOB", d.HasMobile),
		renderFrontTag("API", d.HasAPI),
		renderFrontTag("SPEC", d.HasSpec),
		renderFrontTag("DOCS", d.HasWriterside),
	)
	lines = append(lines, " "+StyleBrass.Render("Fronts:  ")+fronts)
	lines = append(lines, " "+StyleBrass.Render("Stack:   ")+StyleParchment.Render(truncate(strings.Join(d.DetectedStack, " · "), maxWidth-12)))

	if d.GitInitialized {
		gitStatus := StyleTextOK.Render("clean")
		if d.GitDirtyFiles > 0 {
			gitStatus = StyleTextWarn.Render(fmt.Sprintf("%d dirty", d.GitDirtyFiles))
		}
		lines = append(lines, fmt.Sprintf(" %s%s (%s)", StyleBrass.Render("Git:     "), StyleBrightSpark.Render(nonEmptyStr(d.GitBranch, "HEAD")), gitStatus))
		if d.GitLastCommit != "" {
			lines = append(lines, " "+StyleBrass.Render("Commit:  ")+StyleMuted.Render(truncate(d.GitLastCommit, maxWidth-12)))
		}
	} else {
		lines = append(lines, " "+StyleBrass.Render("Git:     ")+StyleMuted.Render("not initialized locally"))
	}

	totalSpecs := len(d.SpecsPresent) + len(d.SpecsMissing)
	lines = append(lines, fmt.Sprintf(" %s%s", StyleBrass.Render("Specs:   "), RenderBrassGauge(len(d.SpecsPresent), totalSpecs, 10)))
	if len(d.SpecsMissing) > 0 {
		lines = append(lines, " "+StyleBrass.Render("Missing: ")+StyleTextWarn.Render(truncate(strings.Join(d.SpecsMissing, ", "), maxWidth-12)))
	}
	if d.ToConfirmCount > 0 {
		lines = append(lines, fmt.Sprintf(" %s%s", StyleBrass.Render("Gaps:    "), StyleTextWarn.Render(fmt.Sprintf("%d `[to confirm]` marker(s)", d.ToConfirmCount))))
	}
	if len(d.ADRs) > 0 {
		lines = append(lines, fmt.Sprintf(" %s%s", StyleBrass.Render("ADRs:    "), StyleParchment.Render(truncate(strings.Join(d.ADRs, ", "), maxWidth-12))))
	}
	return lines
}

func nonEmptyStr(s, fb string) string {
	if strings.TrimSpace(s) == "" {
		return fb
	}
	return s
}
