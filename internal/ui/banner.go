package ui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

// Axolotl colors matching the mascot
var (
	axolotlPink   = lipgloss.Color("#FF9EB5")
	axolotlCoral  = lipgloss.Color("#FF8BA7")
	axolotlCyan   = lipgloss.Color("#00D4FF")
	axolotlTeal   = lipgloss.Color("#00B8D4")
	axolotlPeach  = lipgloss.Color("#FFE4D6")
	axolotlDark   = lipgloss.Color("#2D2D2D")
	axolotlText   = lipgloss.Color("#4A4A4A")
)

// PrintBanner prints a clean startup banner — colored text only, no background fill.
func PrintBanner(version string) {
	pink := lipgloss.NewStyle().Bold(true).Foreground(axolotlPink)
	cyan := lipgloss.NewStyle().Bold(true).Foreground(axolotlCyan)
	teal := lipgloss.NewStyle().Foreground(axolotlTeal)
	muted := lipgloss.NewStyle().Foreground(lipgloss.Color("#888888"))

	title := pink.Render("Axon") + cyan.Render("CLI")
	if version != "" {
		title += "  " + muted.Render("v"+version)
	}

	sub := teal.Render("Docker & Podman TUI for developers")
	sep := pink.Render("──────────") + cyan.Render("◆") + teal.Render("──────────")

	fmt.Println()
	fmt.Println("  " + title)
	fmt.Println("  " + sub)
	fmt.Println("  " + sep)
	fmt.Println()
}

// PrintBannerCompact is a smaller version if needed (for very small terminals)
func PrintBannerCompact() {
	cyan := lipgloss.NewStyle().Foreground(axolotlCyan).Bold(true)
	pink := lipgloss.NewStyle().Foreground(axolotlPink).Bold(true)

	fmt.Println("  " + cyan.Render("●") + pink.Render("●") + "  " + pink.Render("Axon") + cyan.Render("CLI"))
	fmt.Println()
}
