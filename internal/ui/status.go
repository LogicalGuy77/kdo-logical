package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// RenderStatusBadge renders a status badge based on container state.
func RenderStatusBadge(state string) string {
	switch state {
	case "running":
		return BadgeRunning.Render("RUNNING")
	case "exited", "dead":
		return BadgeError.Render("STOPPED")
	default:
		return BadgeStopped.Render(strings.ToUpper(state))
	}
}

// RenderModeBadge renders a mode badge (dev/prod).
func RenderModeBadge(mode string) string {
	if mode == "dev" {
		return lipgloss.NewStyle().
			Background(ColorWarning).
			Foreground(lipgloss.Color("#000000")).
			Padding(0, 1).
			Render("DEV")
	}
	return lipgloss.NewStyle().
		Background(ColorInfo).
		Foreground(lipgloss.Color("#FFFFFF")).
		Padding(0, 1).
		Render("PROD")
}
