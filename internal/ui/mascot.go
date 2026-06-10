package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// RenderCompactMascot returns a small, elegant colored axolotl logo
// using the mascot's own colors (pink + cyan + teal).
// Designed to sit nicely in the TUI header.
func RenderCompactMascot() string {
	pink := lipgloss.NewStyle().Foreground(lipgloss.Color("#FF9EB5")).Bold(true)
	coral := lipgloss.NewStyle().Foreground(lipgloss.Color("#FF8BA7"))
	cyan := lipgloss.NewStyle().Foreground(lipgloss.Color("#00D4FF"))
	teal := lipgloss.NewStyle().Foreground(lipgloss.Color("#00B8D4"))
	dark := lipgloss.NewStyle().Foreground(lipgloss.Color("#EEEEEE")).Bold(true)

	var b strings.Builder

	// Compact, cute version that fits in a header
	b.WriteString(cyan.Render("·") + " ")
	b.WriteString(pink.Render("▄") + coral.Render("▀") + pink.Render("▄") + " ")
	b.WriteString(dark.Render("●") + " " + dark.Render("●") + " ")
	b.WriteString(coral.Render("▀") + pink.Render("▄") + coral.Render("▀"))
	b.WriteString(" " + cyan.Render("·"))

	// Second line with the cube (small)
	b.WriteString("\n ")
	b.WriteString(pink.Render("█") + teal.Render("█") + pink.Render("█"))

	return b.String()
}

// RenderMascotHeaderLogo returns a one-line version for the top bar.
func RenderMascotHeaderLogo() string {
	pink := lipgloss.NewStyle().Foreground(lipgloss.Color("#FF9EB5")).Bold(true)
	coral := lipgloss.NewStyle().Foreground(lipgloss.Color("#FF8BA7"))
	cyan := lipgloss.NewStyle().Foreground(lipgloss.Color("#00D4FF"))
	dark := lipgloss.NewStyle().Foreground(lipgloss.Color("#EEEEEE")).Bold(true)

	// Very compact single-line mascot head + cube hint
	return cyan.Render("·") +
		pink.Render("▂") + coral.Render("▂") + pink.Render("▂") +
		dark.Render("●") + " " + dark.Render("●") +
		coral.Render("▂") + pink.Render("▂") + coral.Render("▂") +
		cyan.Render("·") +
		" " + pink.Render("▣") + tealStyle().Render("▣") // small cube
}

func tealStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color("#00B8D4"))
}
