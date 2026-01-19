package ui

import (
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"golang.org/x/term"
)

// Table renders a styled table for CLI output.
type Table struct {
	headers []string
	rows    [][]string
}

// NewTable creates a new table with headers.
func NewTable(headers ...string) *Table {
	return &Table{headers: headers}
}

// AddRow appends a row to the table.
func (t *Table) AddRow(cells ...string) {
	t.rows = append(t.rows, cells)
}

// Render returns the rendered table string.
func (t *Table) Render() string {
	lt := table.New().Headers(t.headers...)
	for _, row := range t.rows {
		lt.Row(row...)
	}

	lt.StyleFunc(func(row, col int) lipgloss.Style {
		switch {
		case row == 0:
			return TableHeaderStyle
		case row%2 == 0:
			return TableEvenRowStyle
		default:
			return TableOddRowStyle
		}
	}).Border(lipgloss.RoundedBorder()).BorderStyle(lipgloss.NewStyle().Foreground(ColorMuted))

	if width, _, err := term.GetSize(int(os.Stdout.Fd())); err == nil && width > 0 {
		lt.Width(width)
	}

	return lt.Render()
}
