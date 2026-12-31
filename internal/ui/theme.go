// Package ui implements Fulgur's Steampunk Dark Fantasy visual identity,
// brownish-orange copper color palette, ASCII portraits, CLI animations,
// and full-screen interactive Bubble Tea TUI.
package ui

import (
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-isatty"
)

// Steampunk Dark Fantasy Palette — Burnt Brownish-Orange, Weathered Brass & Obsidian.
const (
	HexObsidian      = "#120C09" // Deep dark-fantasy soot background
	HexDarkMahogany  = "#24160F" // Forged iron / dark leather panel surface
	HexIronBorder    = "#4A2B1B" // Inactive riveted iron border
	HexUmber         = "#7A4222" // Weathered bronze / muted copper
	HexBurntOrange   = "#C85A17" // Primary signature brownish-orange (Fulgur's coat)
	HexRustSienna    = "#A64612" // Deep burnt sienna shading
	HexMoltenAmber   = "#E57C29" // Glowing aether / active focus border
	HexBrightSpark   = "#F5A142" // Fulgurite lightning spark highlight
	HexBrass         = "#D49B4B" // Antique clockwork brass
	HexParchment     = "#EAD6BE" // Primary readable warm parchment text
	HexMutedSand     = "#B3967B" // Secondary readable warm sand text
	HexVerdigris     = "#5FA882" // Oxidized copper patina (OK / Pass)
	HexAlchemicalGld = "#DDA028" // Pressure gauge gold (Warning)
	HexCrimsonBoiler = "#CF3E2B" // Overheated furnace red (Failure / Alert)
)

var (
	ColorObsidian     = lipgloss.Color(HexObsidian)
	ColorDarkMahogany = lipgloss.Color(HexDarkMahogany)
	ColorIronBorder   = lipgloss.Color(HexIronBorder)
	ColorUmber        = lipgloss.Color(HexUmber)
	ColorBurntOrange  = lipgloss.Color(HexBurntOrange)
	ColorRustSienna   = lipgloss.Color(HexRustSienna)
	ColorMoltenAmber  = lipgloss.Color(HexMoltenAmber)
	ColorBrightSpark  = lipgloss.Color(HexBrightSpark)
	ColorBrass        = lipgloss.Color(HexBrass)
	ColorParchment    = lipgloss.Color(HexParchment)
	ColorMutedSand    = lipgloss.Color(HexMutedSand)
	ColorVerdigris    = lipgloss.Color(HexVerdigris)
	ColorWarning      = lipgloss.Color(HexAlchemicalGld)
	ColorDanger       = lipgloss.Color(HexCrimsonBoiler)
)

// BrassBorder is a custom Steampunk double-line frame with diamond corner rivets.
var BrassBorder = lipgloss.Border{
	Top:         "═",
	Bottom:      "═",
	Left:        "║",
	Right:       "║",
	TopLeft:     "╔",
	TopRight:    "╗",
	BottomLeft:  "╚",
	BottomRight: "╝",
}

// RivetBorder is a lighter forged-copper frame with corner rivets.
var RivetBorder = lipgloss.Border{
	Top:         "─",
	Bottom:      "─",
	Left:        "│",
	Right:       "│",
	TopLeft:     "◈",
	TopRight:    "◈",
	BottomLeft:  "◈",
	BottomRight: "◈",
}

// Shared typography & panel styles.
var (
	StyleBurntOrange = lipgloss.NewStyle().Foreground(ColorBurntOrange).Bold(true)
	StyleMoltenAmber = lipgloss.NewStyle().Foreground(ColorMoltenAmber).Bold(true)
	StyleBrightSpark = lipgloss.NewStyle().Foreground(ColorBrightSpark).Bold(true)
	StyleBrass       = lipgloss.NewStyle().Foreground(ColorBrass)
	StyleBrassBold   = lipgloss.NewStyle().Foreground(ColorBrass).Bold(true)
	StyleUmber       = lipgloss.NewStyle().Foreground(ColorUmber)
	StyleParchment   = lipgloss.NewStyle().Foreground(ColorParchment)
	StyleMuted       = lipgloss.NewStyle().Foreground(ColorMutedSand)

	StyleBadgeOK = lipgloss.NewStyle().
			Foreground(ColorObsidian).
			Background(ColorVerdigris).
			Bold(true).
			Padding(0, 1)

	StyleBadgeWarn = lipgloss.NewStyle().
			Foreground(ColorObsidian).
			Background(ColorWarning).
			Bold(true).
			Padding(0, 1)

	StyleBadgeFail = lipgloss.NewStyle().
			Foreground(ColorParchment).
			Background(ColorDanger).
			Bold(true).
			Padding(0, 1)

	StyleBadgeCopper = lipgloss.NewStyle().
				Foreground(ColorParchment).
				Background(ColorRustSienna).
				Bold(true).
				Padding(0, 1)

	StyleTextOK   = lipgloss.NewStyle().Foreground(ColorVerdigris).Bold(true)
	StyleTextWarn = lipgloss.NewStyle().Foreground(ColorWarning).Bold(true)
	StyleTextFail = lipgloss.NewStyle().Foreground(ColorDanger).Bold(true)

	StyleCopperPanel = lipgloss.NewStyle().
				Border(BrassBorder).
				BorderForeground(ColorBurntOrange).
				Padding(0, 1)

	StyleActivePanel = lipgloss.NewStyle().
				Border(BrassBorder).
				BorderForeground(ColorMoltenAmber).
				Padding(0, 1)

	StyleRivetCard = lipgloss.NewStyle().
			Border(RivetBorder).
			BorderForeground(ColorUmber).
			Padding(0, 1)

	StyleTabActive = lipgloss.NewStyle().
			Foreground(ColorObsidian).
			Background(ColorBurntOrange).
			Bold(true).
			Padding(0, 2)

	StyleTabInactive = lipgloss.NewStyle().
				Foreground(ColorMutedSand).
				Background(ColorDarkMahogany).
				Padding(0, 2)

	StyleKeyHint = lipgloss.NewStyle().
			Foreground(ColorBrightSpark).
			Bold(true)

	StyleQuote = lipgloss.NewStyle().
			Foreground(ColorBrass).
			Italic(true)
)

// IsInteractiveTTY reports whether stdout is attached to an interactive terminal.
func IsInteractiveTTY() bool {
	fd := os.Stdout.Fd()
	return isatty.IsTerminal(fd) || isatty.IsCygwinTerminal(fd)
}

// AnimationsEnabled reports whether terminal animations should run.
func AnimationsEnabled(noAnimFlag, jsonFlag bool) bool {
	if noAnimFlag || jsonFlag {
		return false
	}
	if os.Getenv("NO_COLOR") != "" || os.Getenv("CI") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	return IsInteractiveTTY()
}
