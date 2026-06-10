package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/alejandro/axoncli/internal/docker"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/viewport"
	"github.com/charmbracelet/lipgloss"
)

// ============================================================================
// Colors & Theme (Axon mascot inspired + Lazydocker feel)
// ============================================================================

const (
	// Colors taken from the official Axon axolotl mascot + richer dark theme
	colorPrimary    = "#00D4FF" // Bright cyan from the water splashes
	colorPink       = "#FF9EB5" // Main axolotl pink
	colorCoral      = "#FF8BA7"
	colorGreen      = "#04B575"
	colorRed        = "#FF5F5F"
	colorYellow     = "#F1C40F"
	colorCyan       = "#00D4FF"
	colorTeal       = "#00B8D4"
	colorGray       = "#6C6C6C"
	colorLightGray  = "#AFAFAF"
	colorBgDark     = "#0F0F14"   // richer dark
	colorBgPanel    = "#1A1A20"   // more color, less pure black
	colorBorder     = "#3A3A3A"
	colorText       = "#EEEEEE"
	colorTextMuted  = "#888888"
)

// All styles below are now methods on Model so they fully adapt when the user
// cycles themes with the 'T' key. This ensures the entire interface (backgrounds,
// accents, selection, logs, action bar, etc.) changes instantly and consistently.

// ============================================================================
// Messages
// ============================================================================

type containersLoadedMsg struct {
	containers []docker.ContainerInfo
}

type errMsg struct {
	err error
}

// ============================================================================
// Model
// ============================================================================

type Model struct {
	dockerClient *docker.Client
	version      string
	currentTheme Theme // current UI theme - everything derives from this

	containers []docker.ContainerInfo
	cursor     int
	err        error
	loading    bool

	// For action feedback (like "Container stopped")
	statusMsg string

	// Delete confirmation - security critical
	confirmingDelete bool

	// View mode: "list" or "logs"
	viewMode string // "list" | "logs"

	// Logs state
	logsContainerID   string
	logsContainerName string
	logsContent       string
	logsViewport      viewport.Model
	logsReady         bool

	width  int
	height int
}

// ============================================================================
// Dynamic styles - all adapt instantly when user presses 'T' to cycle themes.
// This is the core of the theming system so the whole UI (backgrounds, text,
// selection, panels, logs, action bar, etc.) changes consistently and looks
// native to each theme.
// ============================================================================

// getTitleStyle returns the title style for current theme.
func (m Model) getTitleStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Bold(true).
		Foreground(m.currentTheme.Primary).
		Padding(0, 1)
}

// getPanelStyle returns the main panel style adapted to current theme.
func (m Model) getPanelStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(m.currentTheme.Border).
		Background(m.currentTheme.BgPanel).
		Padding(0, 1).
		Margin(0)
}

// getPanelTitleStyle returns the panel title style.
func (m Model) getPanelTitleStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Bold(true).
		Foreground(m.currentTheme.Pink).
		Padding(0, 1)
}

// getTableHeaderStyle for the container list header.
func (m Model) getTableHeaderStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Bold(true).
		Foreground(m.currentTheme.Cyan).
		Background(m.currentTheme.BgDark).
		Padding(0, 1)
}

// getRowStyle normal row.
func (m Model) getRowStyle() lipgloss.Style {
	return lipgloss.NewStyle().Padding(0, 0)
}

// getSelectedRowStyle - strong but elegant selection that adapts to theme.
func (m Model) getSelectedRowStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Background(m.currentTheme.SelectedBg).
		Foreground(m.currentTheme.Text).
		Bold(true).
		Padding(0, 0)
}

// Status pill styles adapt to current theme.
func (m Model) getStatusRunningStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color("#000000")).
		Background(m.currentTheme.Green).
		Bold(true).
		Padding(0, 1)
}

func (m Model) getStatusExitedStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(m.currentTheme.Red).
		Padding(0, 1)
}

func (m Model) getStatusOtherStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color("#000000")).
		Background(m.currentTheme.Muted).
		Padding(0, 1)
}

func (m Model) getDetailLabelStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(m.currentTheme.Muted).
		Width(10)
}

func (m Model) getDetailValueStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(m.currentTheme.Text).
		Bold(true)
}

func (m Model) getHelpKeyStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(m.currentTheme.Primary).
		Bold(true)
}

func (m Model) getErrorStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(m.currentTheme.Red).
		Bold(true).
		Padding(1, 2)
}

// getActionBarStyle returns the bottom bar style for current theme.
func (m Model) getActionBarStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(m.currentTheme.Text).
		Background(m.currentTheme.BgAction).
		Padding(0, 1).
		Width(m.width)
}

// getHeaderBarStyle for the top bar.
func (m Model) getHeaderBarStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(m.currentTheme.Text).
		Background(m.currentTheme.BgHeader).
		Padding(0, 1).
		Width(m.width)
}

// NewModel creates the main model with default Axon theme.
func NewModel(dockerClient *docker.Client, version string) Model {
	vp := viewport.New(80, 20)
	vp.SetContent("Loading logs...")

	return Model{
		dockerClient: dockerClient,
		version:      version,
		currentTheme: ThemeAxon, // default theme - user can cycle with T
		containers:   []docker.ContainerInfo{},
		cursor:       0,
		loading:      true,
		viewMode:     "list",
		logsViewport: vp,
	}
}

// ============================================================================
// Bubble Tea
// ============================================================================

func (m Model) Init() tea.Cmd {
	return loadContainersCmd(m.dockerClient)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyMsg:
		return m.handleKey(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		// Resize logs viewport nicely (header now takes 2 lines)
		if m.viewMode == "logs" {
			headerH := 2
			actionH := 2
			availableH := m.height - headerH - actionH - 4
			if availableH < 5 {
				availableH = 5
			}
			m.logsViewport.Width = m.width - 4
			m.logsViewport.Height = availableH
		}
		return m, nil

	case containersLoadedMsg:
		m.containers = msg.containers
		m.loading = false
		m.err = nil
		if m.cursor >= len(m.containers) {
			m.cursor = max(0, len(m.containers)-1)
		}
		return m, nil

	case errMsg:
		m.err = msg.err
		m.loading = false
		m.statusMsg = ""
		return m, nil

	case actionResultMsg:
		m.containers = msg.containers
		m.loading = false
		m.err = nil
		m.statusMsg = msg.message
		m.confirmingDelete = false
		// Clamp cursor safely after possible removal
		if len(m.containers) == 0 {
			m.cursor = 0
		} else if m.cursor >= len(m.containers) {
			m.cursor = len(m.containers) - 1
		}
		return m, nil

	case logsLoadedMsg:
		m.logsContainerID = msg.id
		m.logsContainerName = msg.name
		m.logsContent = msg.content
		m.logsViewport.SetContent(msg.content)
		m.logsReady = true
		m.loading = false
		// Scroll to bottom by default (most useful for logs)
		m.logsViewport.GotoBottom()
		return m, nil

	case logsErrMsg:
		m.loading = false
		m.statusMsg = "Failed to load logs: " + msg.err.Error()
		return m, nil
	}

	return m, nil
}

// ============================================================================
// VIEW - Main rendering (full screen, Lazydocker style)
// ============================================================================

func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return "Initializing..."
	}

	header := m.renderHeader()
	actionBar := m.renderActionBar()

	if m.viewMode == "logs" {
		// Logs view - full width elegant pane
		logsView := m.renderLogsView()
		return lipgloss.JoinVertical(
			lipgloss.Left,
			header,
			logsView,
			actionBar,
		)
	}

	// Normal list + details
	main := m.renderMainContent()

	return lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		main,
		actionBar,
	)
}

// renderHeader creates an elegant top bar with the mascot logo integrated
func (m Model) renderHeader() string {
	// Small mascot logo on the left (the actual axolotl, placed nicely)
	logo := RenderMascotHeaderLogo()

	// Title with current theme colors + version
	title := m.getTitleStyle().Render("Axon") +
		lipgloss.NewStyle().Bold(true).Foreground(m.currentTheme.Pink).Render("CLI")

	if m.version != "" {
		title += lipgloss.NewStyle().Foreground(m.currentTheme.Muted).Render(" " + m.version)
	}

	runtime := "Docker"
	if m.dockerClient != nil {
		runtime = "Docker / Podman"
	}

	count := len(m.containers)
	stats := fmt.Sprintf("%s  •  %d containers", runtime, count)
	themeIndicator := lipgloss.NewStyle().
		Foreground(m.currentTheme.Primary).
		Render("[" + m.currentTheme.Name + "]")

	left := lipgloss.JoinHorizontal(
		lipgloss.Left,
		logo,
		"  ",
		title,
	)

	right := lipgloss.NewStyle().
		Foreground(m.currentTheme.Muted).
		Render(stats)

	// Elegant full-width header with clear theme indicator
	headerContent := lipgloss.JoinHorizontal(
		lipgloss.Left,
		left,
		"  ",
		themeIndicator,
		lipgloss.NewStyle().Width(m.width-lipgloss.Width(left)-lipgloss.Width(right)-lipgloss.Width(themeIndicator)-8).Render(""),
		right,
	)

	bar := m.getHeaderBarStyle().Render(headerContent)

	// Add a theme-colored separator line below the header so the top bar
	// ("AxonCLI + count + [theme]") has a clear bottom edge and doesn't
	// visually "disappear" or blend when scrolling the list to the very top
	// (first or second container).
	sep := lipgloss.NewStyle().
		Foreground(m.currentTheme.Primary).
		Render(strings.Repeat("─", m.width))

	return bar + "\n" + sep
}

// renderMainContent creates the split view: containers list + details panel
// Much better proportions and height handling for an elegant look.
func (m Model) renderMainContent() string {
	// Reserve space for elegant header (now 2 lines with separator) + action bar
	headerH := 2
	actionBarH := 2
	available := m.height - headerH - actionBarH - 1
	if available < 14 {
		available = 14
	}

	// Proportions: list takes more space (feels like the main thing)
	listW := int(float64(m.width) * 0.62)
	if listW < 50 {
		listW = 50
	}
	if listW > m.width-32 {
		listW = m.width - 32
	}
	detailsW := m.width - listW - 3

	listPanel := m.renderContainersList(listW, available)
	detailsPanel := m.renderDetailsPanel(detailsW, available)

	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		listPanel,
		lipgloss.NewStyle().Width(3).Render("   "),
		detailsPanel,
	)
}

// renderContainersList renders the main table with containers
// Fixed scrolling behavior at top and bottom.
func (m Model) renderContainersList(width, height int) string {
	title := m.getPanelTitleStyle().Render("CONTAINERS")

	innerWidth := max(20, width-4)

	var content strings.Builder
	content.WriteString(title)
	content.WriteString("\n")

	if m.loading {
		content.WriteString("\n  Loading containers...\n")
		box := m.getPanelStyle().Width(width).Height(height).Render(content.String())
		return box
	}

	if m.err != nil {
		content.WriteString("\n  " + m.getErrorStyle().Render("Error: "+m.err.Error()))
		box := m.getPanelStyle().Width(width).Height(height).Render(content.String())
		return box
	}

	if len(m.containers) == 0 {
		content.WriteString("\n  No containers found.\n  Press 'r' to refresh.")
		box := m.getPanelStyle().Width(width).Height(height).Render(content.String())
		return box
	}

	// Column widths - a bit more generous
	idW := 12
	nameW := 22
	imageW := 26
	portsW := 18
	statusW := max(10, innerWidth-idW-nameW-imageW-portsW-2)

	// Nice table header
	header := lipgloss.JoinHorizontal(lipgloss.Left,
		padRight("ID", idW),
		padRight("NAME", nameW),
		padRight("IMAGE", imageW),
		padRight("PORTS", portsW),
		"STATUS",
	)
	content.WriteString(m.getTableHeaderStyle().Width(innerWidth).Render(header))
	content.WriteString("\n")

	// === Robust viewport (fixed top-of-list bug) ===
	// Always keep the selected item visible.
	// Reserve 2 lines for "CONTAINERS" title + column header so the top info
	// is always visible when cursor is on the first items.
	maxVisible := max(3, height-5)
	dataMax := max(1, maxVisible-2)  // rows available for actual container data

	start := 0
	if m.cursor < start {
		start = m.cursor
	}
	if m.cursor >= start+dataMax {
		start = m.cursor - dataMax + 1
	}
	if start < 0 {
		start = 0
	}

	// Force show the very top when on first or second container
	// so the top bar / headers don't "disappear" until you go down to 3rd.
	if m.cursor <= 1 {
		start = 0
	}

	// If list shorter, start at 0
	if start > len(m.containers)-dataMax && len(m.containers) > dataMax {
		start = len(m.containers) - dataMax
	}
	if start < 0 {
		start = 0
	}

	end := min(start+dataMax, len(m.containers))

	for i := start; i < end; i++ {
		ctr := m.containers[i]
		line := m.formatTableRow(ctr, idW, nameW, imageW, portsW, statusW, i == m.cursor)

		rowStyleToUse := m.getRowStyle()
		if i == m.cursor {
			rowStyleToUse = m.getSelectedRowStyle()
		}

		content.WriteString(rowStyleToUse.Width(innerWidth).Render(line))
		content.WriteString("\n")
	}

	// Fill empty lines so the panel doesn't look broken when list is short
	// Use dataMax for the data area (headers are always rendered above)
	rendered := end - start
	for i := rendered; i < dataMax; i++ {
		content.WriteString("\n")
	}

	box := m.getPanelStyle().
		Width(width).
		Height(height).
		Render(content.String())

	return box
}

// formatTableRow creates one line of the table.
// isSelected draws a strong colored left accent (makes selection very visible).
func (m Model) formatTableRow(ctr docker.ContainerInfo, idW, nameW, imageW, portsW, statusW int, isSelected bool) string {
	statusPill := m.renderStatusPill(ctr)

	ports := ctr.Ports
	if ports == "" {
		ports = "-"
	}

	// Strong left accent bar when selected - uses current theme primary
	if isSelected {
		accent := lipgloss.NewStyle().Foreground(m.currentTheme.Primary).Render("│ ")
		return lipgloss.JoinHorizontal(lipgloss.Left,
			accent+padRight(ctr.ShortID, idW-2),
			padRight(truncate(ctr.Name, nameW-1), nameW),
			padRight(truncate(ctr.Image, imageW-1), imageW),
			padRight(truncate(ports, portsW-1), portsW),
			statusPill,
		)
	}

	return lipgloss.JoinHorizontal(lipgloss.Left,
		"  "+padRight(ctr.ShortID, idW-2),
		padRight(truncate(ctr.Name, nameW-1), nameW),
		padRight(truncate(ctr.Image, imageW-1), imageW),
		padRight(truncate(ports, portsW-1), portsW),
		statusPill,
	)
}

// renderStatusPill creates a nice colored badge for the state using current theme
func (m Model) renderStatusPill(ctr docker.ContainerInfo) string {
	state := strings.ToLower(ctr.State)

	switch {
	case state == "running":
		return m.getStatusRunningStyle().Render(" RUNNING ")
	case state == "exited":
		return m.getStatusExitedStyle().Render(" EXITED ")
	case state == "paused":
		return m.getStatusOtherStyle().Render(" PAUSED ")
	case state == "restarting":
		return m.getStatusOtherStyle().Render(" RESTARTING ")
	default:
		return m.getStatusOtherStyle().Render(" " + strings.ToUpper(ctr.State) + " ")
	}
}

// renderDetailsPanel shows rich info + URLs + available actions (much better UX)
func (m Model) renderDetailsPanel(width, height int) string {
	title := m.getPanelTitleStyle().Render("DETAILS")

	var content strings.Builder
	content.WriteString(title)
	content.WriteString("\n")

	if len(m.containers) == 0 || m.cursor >= len(m.containers) {
		content.WriteString("\n  No container selected.\n")
		box := m.getPanelStyle().Width(width).Height(height).Render(content.String())
		return box
	}

	ctr := m.containers[m.cursor]

	if m.confirmingDelete {
		warning := lipgloss.NewStyle().
			Foreground(m.currentTheme.Red).
			Bold(true).
			Render("⚠ CONFIRMING DELETE")
		content.WriteString("\n  " + warning + "\n")
		content.WriteString("  Press " + m.getHelpKeyStyle().Render("d/y/enter") + " to confirm or " + m.getHelpKeyStyle().Render("esc") + " to cancel\n\n")
	}

	// Big name - uses theme pink
	nameHeader := lipgloss.NewStyle().
		Bold(true).
		Foreground(m.currentTheme.Pink).
		Render(truncate(ctr.Name, width-4))
	content.WriteString("\n  " + nameHeader + "\n\n")

	// Status
	content.WriteString("  " + m.renderStatusPill(ctr) + "\n\n")

	// Core info
	content.WriteString("  " + m.getDetailLabelStyle().Render("Image") + "   " + m.getDetailValueStyle().Render(truncate(ctr.Image, width-16)) + "\n")
	content.WriteString("  " + m.getDetailLabelStyle().Render("Status") + "  " + m.getDetailValueStyle().Render(ctr.Status) + "\n")
	content.WriteString("  " + m.getDetailLabelStyle().Render("ID") + "      " + m.getDetailValueStyle().Render(ctr.ShortID) + "\n")

	// === ACCESS URLs (very requested feature) ===
	urls := getAccessURLs(ctr.Ports)
	if len(urls) > 0 {
		content.WriteString("\n  " + lipgloss.NewStyle().Bold(true).Foreground(m.currentTheme.Cyan).Render("ACCESS URLs") + "\n")
		for _, u := range urls {
			content.WriteString("    " + lipgloss.NewStyle().Foreground(m.currentTheme.Primary).Underline(true).Render(u) + "\n")
		}
	} else if ctr.Ports != "" {
		content.WriteString("\n  " + m.getDetailLabelStyle().Render("Ports") + "   " + m.getDetailValueStyle().Render(ctr.Ports) + "\n")
	}

	// === Quick Actions hint inside the panel (all easy lowercase) ===
	content.WriteString("\n  " + lipgloss.NewStyle().Bold(true).Foreground(m.currentTheme.Pink).Render("ACTIONS") + "\n")
	content.WriteString("    " + m.getHelpKeyStyle().Render("s") + " stop   " + m.getHelpKeyStyle().Render("a") + " start\n")
	content.WriteString("    " + m.getHelpKeyStyle().Render("t") + " restart   " + m.getHelpKeyStyle().Render("d") + " delete   " + m.getHelpKeyStyle().Render("c") + "/C theme\n")

	// Fill space
	used := 14 + len(urls)
	for i := used; i < height-2; i++ {
		content.WriteString("\n")
	}

	box := m.getPanelStyle().
		Width(width).
		Height(height).
		Render(content.String())

	return box
}

// renderActionBar - elegant bottom bar (Grok Build style: clean, clear, professional)
func (m Model) renderActionBar() string {
	style := m.getActionBarStyle()

	if m.viewMode == "logs" {
		return style.Render("  " + m.getHelpKeyStyle().Render("↑/↓") + " scroll   " + m.getHelpKeyStyle().Render("r") + " refresh   " + m.getHelpKeyStyle().Render("esc/q") + " back")
	}

	if len(m.containers) == 0 {
		return style.Render("  " + m.getHelpKeyStyle().Render("r") + " refresh   " + m.getHelpKeyStyle().Render("q") + " quit")
	}

	ctr := m.containers[m.cursor]

	var parts []string
	parts = append(parts, m.getHelpKeyStyle().Render("↑/k")+" "+m.getHelpKeyStyle().Render("↓/j")+" nav")
	parts = append(parts, m.getHelpKeyStyle().Render("r")+" refresh")

	if ctr.IsRunning() {
		parts = append(parts, m.getHelpKeyStyle().Render("s")+" stop")
	} else {
		parts = append(parts, m.getHelpKeyStyle().Render("a")+" start")
	}

	parts = append(parts,
		m.getHelpKeyStyle().Render("t")+" restart",
		m.getHelpKeyStyle().Render("d")+" delete",
		m.getHelpKeyStyle().Render("l")+" logs",
		m.getHelpKeyStyle().Render("c")+"/C"+" theme",
		m.getHelpKeyStyle().Render("q")+" quit",
	)

	left := strings.Join(parts, "   ")

	right := ""
	if m.confirmingDelete {
		right = "  " + lipgloss.NewStyle().Foreground(m.currentTheme.Red).Bold(true).Render("CONFIRM DELETE? (d/y/enter)")
	} else if m.statusMsg != "" {
		right = "  " + lipgloss.NewStyle().Foreground(m.currentTheme.Green).Bold(true).Render(m.statusMsg)
	} else {
		right = "  " + lipgloss.NewStyle().Foreground(m.currentTheme.Muted).Render(ctr.ShortID+"  "+truncate(ctr.Name, 28))
	}

	return style.Render("  " + left + right)
}

// renderLogsView renders a beautiful full logs viewer
func (m Model) renderLogsView() string {
	title := m.getPanelTitleStyle().Render("LOGS") + "   " +
		lipgloss.NewStyle().Foreground(m.currentTheme.Muted).Render(m.logsContainerName)

	if !m.logsReady {
		body := "\n  Loading logs...\n\n  Press esc or q to go back"
		return m.getPanelStyle().Width(m.width-2).Height(m.height-4).Render(title + body)
	}

	// viewport.View() gives us the scrollable content
	logsPane := m.logsViewport.View()

	help := lipgloss.NewStyle().Foreground(m.currentTheme.Muted).Render(
		"  ↑/↓  pgup/pgdn  home/end  •  r refresh  •  esc/q back",
	)

	body := "\n" + logsPane + "\n" + help
	return m.getPanelStyle().Width(m.width-2).Height(m.height-4).Render(title + body)
}

// ============================================================================
// Key handling
// ============================================================================

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	// Global quit
	if key == "ctrl+c" || key == "q" {
		if m.viewMode == "logs" {
			// In logs, q goes back to list instead of quitting
			m.viewMode = "list"
			m.statusMsg = ""
			return m, nil
		}
		return m, tea.Quit
	}

	// === LOGS MODE ===
	if m.viewMode == "logs" {
		switch key {
		case "esc":
			m.viewMode = "list"
			m.statusMsg = ""
			return m, nil
		case "r":
			// Refresh logs
			m.loading = true
			return m, loadLogsCmd(m.dockerClient, m.logsContainerID, m.logsContainerName)
		case "up", "k":
			m.logsViewport.LineUp(1)
		case "down", "j":
			m.logsViewport.LineDown(1)
		case "pgup", "b":
			m.logsViewport.HalfViewUp()
		case "pgdn", "f":
			m.logsViewport.HalfViewDown()
		case "home", "g":
			m.logsViewport.GotoTop()
		case "end", "G":
			m.logsViewport.GotoBottom()
		}
		return m, nil
	}

	// === LIST MODE ===

	// Always allow global refresh
	if key == "r" {
		m.loading = true
		m.err = nil
		m.statusMsg = ""
		m.confirmingDelete = false
		return m, loadContainersCmd(m.dockerClient)
	}

	if len(m.containers) == 0 {
		return m, nil
	}

	// Clear transient messages on navigation
	if m.statusMsg != "" && (key == "up" || key == "down" || key == "k" || key == "j") {
		m.statusMsg = ""
	}

	ctr := m.containers[m.cursor]
	id := ctr.ID
	name := ctr.Name

	// Handle delete confirmation flow
	if m.confirmingDelete {
		switch key {
		case "d", "y", "enter":
			m.confirmingDelete = false
			m.loading = true
			m.statusMsg = ""
			return m, actionCmd(m.dockerClient, id, m.dockerClient.RemoveContainer, "Removed")
		case "esc", "n":
			m.confirmingDelete = false
			m.statusMsg = ""
			return m, nil
		default:
			// any other key cancels
			m.confirmingDelete = false
			m.statusMsg = ""
			return m, nil
		}
	}

	switch key {
	// === Container control - ALL lowercase, universal ===
	case "s": // Stop
		if ctr.IsRunning() {
			m.loading = true
			m.statusMsg = ""
			return m, actionCmd(m.dockerClient, id, m.dockerClient.StopContainer, "Stopped")
		}

	case "a": // Start
		if !ctr.IsRunning() {
			m.loading = true
			m.statusMsg = ""
			return m, actionCmd(m.dockerClient, id, m.dockerClient.StartContainer, "Started")
		}

	case "t": // Restart
		m.loading = true
		m.statusMsg = ""
		return m, actionCmd(m.dockerClient, id, m.dockerClient.RestartContainer, "Restarted")

	case "d": // Delete (enter confirmation)
		m.confirmingDelete = true
		m.statusMsg = "Press d / y / enter again to DELETE • esc to cancel"
		return m, nil

	// Open logs
	case "l", "enter":
		m.viewMode = "logs"
		m.loading = true
		m.statusMsg = ""
		m.logsReady = false
		m.logsViewport.SetContent("Loading logs for " + name + "...")

		// Best effort resize for logs viewport (header is 2 lines)
		if m.height > 0 {
			headerH := 2
			actionH := 2
			availableH := m.height - headerH - actionH - 4
			if availableH < 5 {
				availableH = 5
			}
			m.logsViewport.Width = max(20, m.width-4)
			m.logsViewport.Height = availableH
		}

		return m, loadLogsCmd(m.dockerClient, id, name)

	// Navigation
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
		m.statusMsg = ""
		m.confirmingDelete = false

	case "down", "j":
		if m.cursor < len(m.containers)-1 {
			m.cursor++
		}
		m.statusMsg = ""
		m.confirmingDelete = false

	// Fluid page navigation in the main list (makes long lists pleasant)
	case "pgup", "b":
		if m.cursor > 8 {
			m.cursor -= 8
		} else {
			m.cursor = 0
		}
		m.statusMsg = ""
		m.confirmingDelete = false

	case "pgdn", "f":
		if m.cursor+8 < len(m.containers)-1 {
			m.cursor += 8
		} else if len(m.containers) > 0 {
			m.cursor = len(m.containers) - 1
		}
		m.statusMsg = ""
		m.confirmingDelete = false

	case "home", "g":
		m.cursor = 0
		m.statusMsg = ""
		m.confirmingDelete = false

	case "end", "G":
		if len(m.containers) > 0 {
			m.cursor = len(m.containers) - 1
		}
		m.statusMsg = ""
		m.confirmingDelete = false

	// Theme cycling - comfortable key, no conflict with restart ('t')
	// 'c' or 'C' (for Color / Cambiar tema). Works with upper and lower case.
	case "c", "C":
		m.currentTheme = nextTheme(m.currentTheme)
		m.statusMsg = "Theme: " + m.currentTheme.Name
		// Re-apply to logs viewport if active for immediate visual update
		if m.viewMode == "logs" && m.logsReady {
			m.logsViewport.SetContent(m.logsContent)
		}
	}

	return m, nil
}

// ============================================================================
// Commands
// ============================================================================

func loadContainersCmd(client *docker.Client) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		containers, err := client.ListContainers(ctx)
		if err != nil {
			return errMsg{err: err}
		}
		return containersLoadedMsg{containers: containers}
	}
}

// actionCmd runs a container control operation (start/stop/restart/remove)
// then refreshes the list and carries a nice status message.
func actionCmd(client *docker.Client, id string, action func(context.Context, string) error, successMsg string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		if err := action(ctx, id); err != nil {
			return errMsg{err: err}
		}

		containers, _ := client.ListContainers(ctx)
		return actionResultMsg{
			containers: containers,
			message:    successMsg,
		}
	}
}

// loadLogsCmd fetches logs for the given container.
func loadLogsCmd(client *docker.Client, id, name string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		// Fetch last 300 lines - good balance for TUI
		content, err := client.GetLogs(ctx, id, 300)
		if err != nil {
			return logsErrMsg{err: err}
		}
		return logsLoadedMsg{
			id:      id,
			name:    name,
			content: content,
		}
	}
}

// actionResultMsg is returned after a successful container action.
type actionResultMsg struct {
	containers []docker.ContainerInfo
	message    string
}

// logsLoadedMsg carries logs for a container.
type logsLoadedMsg struct {
	id      string
	name    string
	content string
}

// logsErrMsg for logs loading errors (non-fatal).
type logsErrMsg struct {
	err error
}

// ============================================================================
// Helpers
// ============================================================================

func padRight(s string, width int) string {
	if len(s) >= width {
		return s[:width]
	}
	return s + strings.Repeat(" ", width-len(s))
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-1] + "…"
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// getAccessURLs turns the ports string into nice http://localhost:PORT entries
func getAccessURLs(ports string) []string {
	if ports == "" {
		return nil
	}
	var urls []string
	parts := strings.Split(ports, ", ")
	for _, p := range parts {
		// format is usually "8080->80/tcp"
		if idx := strings.Index(p, "->"); idx != -1 {
			hostPort := strings.TrimSpace(p[:idx])
			urls = append(urls, "http://localhost:"+hostPort)
		} else if strings.Contains(p, "/") {
			// private only port, still show it
			hostPort := strings.Split(p, "/")[0]
			urls = append(urls, "http://localhost:"+hostPort)
		}
	}
	return urls
}
