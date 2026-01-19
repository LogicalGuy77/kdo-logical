package ui

import (
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"golang.org/x/term"
)

// Color palette.
var (
	ColorSuccess   = lipgloss.Color("#00FF00")
	ColorError     = lipgloss.Color("#FF0000")
	ColorWarning   = lipgloss.Color("#FFAA00")
	ColorInfo      = lipgloss.Color("#00AAFF")
	ColorMuted     = lipgloss.Color("#888888")
	ColorPrimary   = lipgloss.Color("#7B68EE")
	ColorSecondary = lipgloss.Color("#4169E1")
)

// Text styles.
var (
	StyleBold    = lipgloss.NewStyle().Bold(true)
	StyleMuted   = lipgloss.NewStyle().Foreground(ColorMuted)
	StyleSuccess = lipgloss.NewStyle().Foreground(ColorSuccess)
	StyleError   = lipgloss.NewStyle().Foreground(ColorError)
	StyleWarning = lipgloss.NewStyle().Foreground(ColorWarning)
	StyleInfo    = lipgloss.NewStyle().Foreground(ColorInfo)
	StylePrimary = lipgloss.NewStyle().Foreground(ColorPrimary)
)

// Status badges.
var (
	BadgeRunning = lipgloss.NewStyle().
			Background(ColorSuccess).
			Foreground(lipgloss.Color("#FFFFFF")).
			Bold(true).
			Padding(0, 1)
	BadgeStopped = lipgloss.NewStyle().
			Background(ColorMuted).
			Foreground(lipgloss.Color("#FFFFFF")).
			Padding(0, 1)
	BadgeError = lipgloss.NewStyle().
			Background(ColorError).
			Foreground(lipgloss.Color("#FFFFFF")).
			Bold(true).
			Padding(0, 1)
)

// Box styles.
var (
	ErrorBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorError).
			Padding(1, 2)
	SuccessBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorSuccess).
			Padding(1, 2)
	InfoBox = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorInfo).
		Padding(1, 2)
)

// Header and table styles.
var (
	HeaderStyle       = lipgloss.NewStyle().Bold(true).Foreground(ColorPrimary).MarginBottom(1)
	SubheaderStyle    = lipgloss.NewStyle().Bold(true).Foreground(ColorSecondary)
	TableHeaderStyle  = lipgloss.NewStyle().Bold(true).Foreground(ColorPrimary).Padding(0, 1)
	TableCellStyle    = lipgloss.NewStyle().Padding(0, 1)
	TableOddRowStyle  = lipgloss.NewStyle().Background(lipgloss.Color("#1F1F1F"))
	TableEvenRowStyle = lipgloss.NewStyle().Background(lipgloss.Color("#2A2A2A"))
)

// Icons.
const (
	IconSuccess = "✓"
	IconError   = "✗"
	IconWarning = "!"
	IconInfo    = "i"
	IconArrow   = ">"
	IconBullet  = "-"
)

var colorsDisabled bool

// ColorEnabled reports whether colored output is enabled.
func ColorEnabled() bool {
	if colorsDisabled {
		return false
	}
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	return term.IsTerminal(int(os.Stdout.Fd()))
}

// DisableColors disables colored output.
func DisableColors() {
	colorsDisabled = true
	lipgloss.SetColorProfile(termenv.Ascii)
}

// EnableColors enables colored output when supported.
func EnableColors() {
	if !ColorEnabled() {
		DisableColors()
		return
	}
	colorsDisabled = false
	lipgloss.SetColorProfile(termenv.ANSI256)
}
