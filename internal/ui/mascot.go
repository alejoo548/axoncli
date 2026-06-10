package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)


func RenderCompactMascot() string {
	pink := lipgloss.NewStyle().Foreground(lipgloss.Color("#FF9EB5")).Bold(true)
	coral := lipgloss.NewStyle().Foreground(lipgloss.Color("#FF8BA7"))
	cyan := lipgloss.NewStyle().Foreground(lipgloss.Color("#00D4FF"))
	teal := lipgloss.NewStyle().Foreground(lipgloss.Color("#00B8D4"))
	dark := lipgloss.NewStyle().Foreground(lipgloss.Color("#EEEEEE")).Bold(true)

	var b strings.Builder

	b.WriteString(cyan.Render("·") + " ")
	b.WriteString(pink.Render("▄") + coral.Render("▀") + pink.Render("▄") + " ")
	b.WriteString(dark.Render("●") + " " + dark.Render("●") + " ")
	b.WriteString(coral.Render("▀") + pink.Render("▄") + coral.Render("▀"))
	b.WriteString(" " + cyan.Render("·"))

	b.WriteString("\n ")
	b.WriteString(pink.Render("█") + teal.Render("█") + pink.Render("█"))

	return b.String()
}

func RenderMascotHeaderLogo() string {
	pink := lipgloss.NewStyle().Foreground(lipgloss.Color("#FF9EB5")).Bold(true)
	coral := lipgloss.NewStyle().Foreground(lipgloss.Color("#FF8BA7"))
	cyan := lipgloss.NewStyle().Foreground(lipgloss.Color("#00D4FF"))
	dark := lipgloss.NewStyle().Foreground(lipgloss.Color("#EEEEEE")).Bold(true)

	return cyan.Render("·") +
		pink.Render("▂") + coral.Render("▂") + pink.Render("▂") +
		dark.Render("●") + " " + dark.Render("●") +
		coral.Render("▂") + pink.Render("▂") + coral.Render("▂") +
		cyan.Render("·") +
		" " + pink.Render("▣") + tealStyle().Render("▣")
}

func tealStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color("#00B8D4"))
}
