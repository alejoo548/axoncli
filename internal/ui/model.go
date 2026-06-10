package ui

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/alejandro/axoncli/internal/docker"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/viewport"
	"github.com/charmbracelet/lipgloss"
)


const (
	colorPrimary    = "#00D4FF" 
	colorPink       = "#FF9EB5" 
	colorCoral      = "#FF8BA7"
	colorGreen      = "#04B575"
	colorRed        = "#FF5F5F"
	colorYellow     = "#F1C40F"
	colorCyan       = "#00D4FF"
	colorTeal       = "#00B8D4"
	colorGray       = "#6C6C6C"
	colorLightGray  = "#AFAFAF"
	colorBgDark     = "#0F0F14"   
	colorBgPanel    = "#1A1A20"   
	colorBorder     = "#3A3A3A"
	colorText       = "#EEEEEE"
	colorTextMuted  = "#888888"
)

type containersLoadedMsg struct {
	containers []docker.ContainerInfo
}

type errMsg struct {
	err error
}


type Model struct {
	dockerClient *docker.Client
	version      string
	currentTheme Theme

	containers []docker.ContainerInfo
	cursor     int
	err        error
	loading    bool

	statusMsg string

	confirmingDelete bool

	viewMode string 

	logsContainerID   string
	logsContainerName string
	logsContent       string
	logsLines         []string           
	logsStream        io.ReadCloser      
	logsScanner       *bufio.Scanner
	logsCancelFn      context.CancelFunc
	logsGeneration    int                
	logsViewport      viewport.Model
	logsReady         bool

	tick int

	statsContainerID string
	statsScanner     *bufio.Scanner
	statsStream      io.ReadCloser
	statsCancelFn    context.CancelFunc
	statsGen         int
	cpuPct           float64
	memUsed          uint64
	memLimit         uint64
	netRxRate        float64 
	netTxRate        float64 
	prevNetRxBytes   uint64
	prevNetTxBytes   uint64
	prevStatsTime    time.Time

	width  int
	height int
}

func (m Model) getTitleStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Bold(true).
		Foreground(m.currentTheme.Primary).
		Padding(0, 1)
}

func (m Model) getPanelStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(m.currentTheme.Border).
		Background(m.currentTheme.BgPanel).
		Padding(0, 1).
		Margin(0)
}

func (m Model) getPanelTitleStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Bold(true).
		Foreground(m.currentTheme.Pink).
		Background(m.currentTheme.BgPanel).
		Padding(0, 1)
}

func (m Model) getTableHeaderStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Bold(true).
		Foreground(m.currentTheme.Cyan).
		Background(m.currentTheme.BgDark).
		Padding(0, 1)
}

func (m Model) getRowStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Background(m.currentTheme.BgPanel).
		Foreground(m.currentTheme.Text).
		Padding(0, 0)
}

func (m Model) getSelectedRowStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Background(m.currentTheme.SelectedBg).
		Foreground(m.currentTheme.Text).
		Bold(true).
		Padding(0, 0)
}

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
		Background(m.currentTheme.BgPanel).
		Width(10)
}

func (m Model) getDetailValueStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(m.currentTheme.Text).
		Background(m.currentTheme.BgPanel).
		Bold(true)
}

func (m Model) getHelpKeyStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(m.currentTheme.Primary).
		Background(m.currentTheme.BgPanel).
		Bold(true)
}

func (m Model) getHelpKeyBarStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(m.currentTheme.Primary).
		Background(m.currentTheme.BgAction).
		Bold(true)
}

func (m Model) getErrorStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(m.currentTheme.Red).
		Bold(true).
		Padding(1, 2)
}

func (m Model) getActionBarStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(m.currentTheme.Text).
		Background(m.currentTheme.BgAction).
		Padding(0, 1).
		Width(m.width)
}


func (m Model) getHeaderBarStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(m.currentTheme.Text).
		Background(m.currentTheme.BgHeader).
		Padding(0, 1).
		Width(m.width)
}

func NewModel(dockerClient *docker.Client, version string) Model {
	vp := viewport.New(80, 20)
	vp.SetContent("Loading logs...")

	cfg := loadConfig()
	theme := getThemeByName(cfg.Theme)

	return Model{
		dockerClient: dockerClient,
		version:      version,
		currentTheme: theme,
		containers:   []docker.ContainerInfo{},
		cursor:       0,
		loading:      true,
		viewMode:     "list",
		logsViewport: vp,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(loadContainersCmd(m.dockerClient), tickCmd())
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyMsg:
		return m.handleKey(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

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
		return m, startStatsForCursor(&m)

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
		if len(m.containers) == 0 {
			m.cursor = 0
		} else if m.cursor >= len(m.containers) {
			m.cursor = len(m.containers) - 1
		}
		return m, startStatsForCursor(&m)

	case logsErrMsg:
		m.loading = false
		m.statusMsg = "Failed to connect: " + msg.err.Error()
		return m, nil

	case tickMsg:
		m.tick++
		return m, tickCmd()

	case logStreamOpenedMsg:
		if msg.gen != m.logsGeneration {
			msg.stream.Close()
			return m, nil
		}
		m.logsScanner = msg.scanner
		m.logsStream = msg.stream
		m.logsContainerID = msg.id
		m.logsContainerName = msg.name
		m.logsLines = nil
		m.logsContent = ""
		m.logsViewport.SetContent("")
		m.logsReady = true
		m.loading = false
		return m, readNextLogLineCmd(msg.scanner, msg.gen)

	case logLineMsg:
		if msg.gen != m.logsGeneration || m.viewMode != "logs" {
			return m, nil
		}
		m.logsLines = append(m.logsLines, msg.line)
		if len(m.logsLines) > 500 {
			m.logsLines = m.logsLines[len(m.logsLines)-500:]
		}
		m.logsContent = strings.Join(m.logsLines, "\n")
		atBottom := m.logsViewport.AtBottom()
		m.logsViewport.SetContent(m.logsContent)
		if atBottom || len(m.logsLines) <= 100 {
			m.logsViewport.GotoBottom()
		}
		return m, readNextLogLineCmd(m.logsScanner, msg.gen)

	case logStreamDoneMsg:
		if msg.gen == m.logsGeneration && m.viewMode == "logs" {
			m.statusMsg = "stream ended — press r to reconnect"
		}
		return m, nil

	case statsStreamOpenedMsg:
		if msg.gen != m.statsGen {
			msg.stream.Close()
			return m, nil
		}
		m.statsScanner = msg.scanner
		m.statsStream = msg.stream
		return m, readNextStatsLineCmd(m.statsScanner, msg.gen)

	case statsMsg:
		if msg.gen != m.statsGen {
			return m, nil
		}
		m.cpuPct = msg.stats.CPUPercent
		m.memUsed = msg.stats.MemUsed
		m.memLimit = msg.stats.MemLimit
		now := time.Now()
		if !m.prevStatsTime.IsZero() {
			dt := now.Sub(m.prevStatsTime).Seconds()
			if dt > 0 {
				m.netRxRate = float64(msg.stats.NetRxBytes-m.prevNetRxBytes) / dt
				m.netTxRate = float64(msg.stats.NetTxBytes-m.prevNetTxBytes) / dt
			}
		}
		m.prevNetRxBytes = msg.stats.NetRxBytes
		m.prevNetTxBytes = msg.stats.NetTxBytes
		m.prevStatsTime = now
		return m, readNextStatsLineCmd(m.statsScanner, msg.gen)

	case statsStreamDoneMsg:
		// Stats stream closed (container stopped or context cancelled) — ignore silently.
		return m, nil
	}

	return m, nil
}

func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return "Initializing..."
	}

	header := m.renderHeader()
	actionBar := m.renderActionBar()

	if m.viewMode == "logs" {
		logsView := m.renderLogsView()
		return lipgloss.JoinVertical(
			lipgloss.Left,
			header,
			logsView,
			actionBar,
		)
	}
	main := m.renderMainContent()

	return lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		main,
		actionBar,
	)
}

func (m Model) renderHeader() string {
	logo := RenderMascotHeaderLogo()
	title := m.getTitleStyle().Render("Axon") +
		lipgloss.NewStyle().Bold(true).Foreground(m.currentTheme.Pink).Render("CLI")

	if m.version != "" {
		title += lipgloss.NewStyle().Foreground(m.currentTheme.Muted).Render(" " + m.version)
	}

	runtime := "Docker"
	if m.dockerClient != nil {
		runtime = "Docker / Podman"
	}

	running, stopped := 0, 0
	for _, c := range m.containers {
		if c.IsRunning() {
			running++
		} else {
			stopped++
		}
	}
	runningDot := "●"
	if m.tick%2 == 0 && running > 0 {
		runningDot = "◉"
	}
	statsRunning := lipgloss.NewStyle().Foreground(m.currentTheme.Green).Bold(true).Render(fmt.Sprintf("%s %d running", runningDot, running))
	statsStopped := lipgloss.NewStyle().Foreground(m.currentTheme.Muted).Render(fmt.Sprintf("○ %d stopped", stopped))
	stats := runtime + "   " + statsRunning + "  " + statsStopped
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

	headerContent := lipgloss.JoinHorizontal(
		lipgloss.Left,
		left,
		"  ",
		themeIndicator,
		lipgloss.NewStyle().Width(m.width-lipgloss.Width(left)-lipgloss.Width(right)-lipgloss.Width(themeIndicator)-8).Render(""),
		right,
	)

	bar := m.getHeaderBarStyle().Render(headerContent)
	sep := lipgloss.NewStyle().
		Foreground(m.currentTheme.Primary).
		Render(strings.Repeat("─", m.width))

	return bar + "\n" + sep
}
func (m Model) renderMainContent() string {
	headerH := 2
	actionBarH := 2
	available := m.height - headerH - actionBarH - 2 
	if available < 14 {
		available = 14
	}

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

	idW := 16
	nameW := 22
	imageW := 20
	portsW := 14
	statusW := max(12, innerWidth-idW-nameW-imageW-portsW-2)

	header := lipgloss.JoinHorizontal(lipgloss.Left,
		padRight("ID", idW),
		padRight("NAME", nameW),
		padRight("IMAGE", imageW),
		padRight("PORTS", portsW),
		"STATUS",
	)
	content.WriteString(m.getTableHeaderStyle().Width(innerWidth).Render(header))
	content.WriteString("\n")

	maxVisible := max(3, height-5)
	dataMax := max(1, maxVisible-2)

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

	if m.cursor <= 1 {
		start = 0
	}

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

func (m Model) formatTableRow(ctr docker.ContainerInfo, idW, nameW, imageW, portsW, statusW int, isSelected bool) string {
	statusPill := m.renderStatusPill(ctr)
	ports := compactPorts(ctr.Ports, portsW-1)
	image := compactImage(ctr.Image, imageW-1)

	if isSelected {
		accent := lipgloss.NewStyle().Foreground(m.currentTheme.Primary).Background(m.currentTheme.BgPanel).Render("│ ")
		return lipgloss.JoinHorizontal(lipgloss.Left,
			accent+padRight(ctr.ShortID, idW-2),
			padRight(truncate(ctr.Name, nameW-1), nameW),
			padRight(image, imageW),
			padRight(ports, portsW),
			statusPill,
		)
	}

	return lipgloss.JoinHorizontal(lipgloss.Left,
		"  "+padRight(ctr.ShortID, idW-2),
		padRight(truncate(ctr.Name, nameW-1), nameW),
		padRight(image, imageW),
		padRight(ports, portsW),
		statusPill,
	)
}

func (m Model) renderStatusPill(ctr docker.ContainerInfo) string {
	state := strings.ToLower(ctr.State)
	bg := m.currentTheme.BgPanel
	spinnerFrames := []string{"⠋", "⠙", "⠸", "⠴", "⠦", "⠇"}

	switch state {
	case "running":
		dot := "●"
		if m.tick%2 == 0 {
			dot = "◉"
		}
		return lipgloss.NewStyle().
			Foreground(m.currentTheme.Green).
			Background(bg).Bold(true).
			Render(dot + " RUNNING")
	case "exited":
		return lipgloss.NewStyle().
			Foreground(m.currentTheme.Red).
			Background(bg).
			Render("○ EXITED")
	case "paused":
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#F1C40F")).
			Background(bg).Bold(true).
			Render("⏸ PAUSED")
	case "restarting":
		sp := spinnerFrames[m.tick%len(spinnerFrames)]
		return lipgloss.NewStyle().
			Foreground(m.currentTheme.Cyan).
			Background(bg).Bold(true).
			Render(sp + " RESTARTING")
	case "created":
		return lipgloss.NewStyle().
			Foreground(m.currentTheme.Primary).
			Background(bg).
			Render("◎ CREATED")
	case "removing", "dead":
		return lipgloss.NewStyle().
			Foreground(m.currentTheme.Red).
			Background(bg).
			Render("✕ " + strings.ToUpper(state))
	default:
		return lipgloss.NewStyle().
			Foreground(m.currentTheme.Muted).
			Background(bg).
			Render("○ " + strings.ToUpper(state))
	}
}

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

	pbg := m.currentTheme.BgPanel
	panelStyle := func() lipgloss.Style { return lipgloss.NewStyle().Background(pbg) }

	if m.confirmingDelete {
		warning := panelStyle().Foreground(m.currentTheme.Red).Bold(true).Render("⚠ CONFIRMING DELETE")
		content.WriteString("\n  " + warning + "\n")
		content.WriteString("  Press " + m.getHelpKeyStyle().Render("d/y/enter") + " to confirm or " + m.getHelpKeyStyle().Render("esc") + " to cancel\n\n")
	}

	nameHeader := panelStyle().Bold(true).Foreground(m.currentTheme.Pink).Render(truncate(ctr.Name, width-4))
	content.WriteString("\n  " + nameHeader + "\n\n")

	content.WriteString("  " + m.renderStatusPill(ctr) + "\n\n")

	content.WriteString("  " + m.getDetailLabelStyle().Render("Image") + "   " + m.getDetailValueStyle().Render(truncate(ctr.Image, width-16)) + "\n")
	content.WriteString("  " + m.getDetailLabelStyle().Render("Status") + "  " + m.getDetailValueStyle().Render(ctr.Status) + "\n")
	content.WriteString("  " + m.getDetailLabelStyle().Render("ID") + "      " + m.getDetailValueStyle().Render(ctr.ShortID) + "\n")

	urls := getAccessURLs(ctr.Ports)
	if len(urls) > 0 {
		content.WriteString("\n  " + panelStyle().Bold(true).Foreground(m.currentTheme.Cyan).Render("ACCESS URLs") + "\n")
		for _, u := range urls {
			content.WriteString("    " + panelStyle().Foreground(m.currentTheme.Primary).Underline(true).Render(u) + "\n")
		}
	} else if ctr.Ports != "" {
		content.WriteString("\n  " + m.getDetailLabelStyle().Render("Ports") + "   " + m.getDetailValueStyle().Render(ctr.Ports) + "\n")
	}

	statsLines := 0
	if ctr.IsRunning() && m.statsContainerID == ctr.ID {
		barW := min(16, width-24)
		if barW < 4 {
			barW = 4
		}
		sep := panelStyle().Foreground(m.currentTheme.Border).Render(strings.Repeat("─", max(4, width-6)))
		content.WriteString("\n  " + sep + "\n")
		content.WriteString("  " + panelStyle().Foreground(m.currentTheme.Cyan).Bold(true).Render("RESOURCES") + "\n\n")

		// CPU
		cpuBar := miniBar(m.cpuPct, barW)
		cpuLabel := fmt.Sprintf("%.1f%%", m.cpuPct)
		content.WriteString("  " + panelStyle().Foreground(m.currentTheme.Muted).Width(5).Render("CPU") +
			panelStyle().Foreground(m.currentTheme.Green).Render(cpuBar) +
			"  " + panelStyle().Foreground(m.currentTheme.Text).Bold(true).Render(cpuLabel) + "\n")

		// MEM
		var memPct float64
		if m.memLimit > 0 {
			memPct = float64(m.memUsed) / float64(m.memLimit) * 100
		}
		memBar := miniBar(memPct, barW)
		memLabel := formatBytes(m.memUsed) + " / " + formatBytes(m.memLimit)
		content.WriteString("  " + panelStyle().Foreground(m.currentTheme.Muted).Width(5).Render("MEM") +
			panelStyle().Foreground(m.currentTheme.Cyan).Render(memBar) +
			"  " + panelStyle().Foreground(m.currentTheme.Text).Bold(true).Render(memLabel) + "\n")

		// NET
		netStr := fmt.Sprintf("↑ %s/s   ↓ %s/s", formatBytes(uint64(m.netTxRate)), formatBytes(uint64(m.netRxRate)))
		content.WriteString("  " + panelStyle().Foreground(m.currentTheme.Muted).Width(5).Render("NET") +
			panelStyle().Foreground(m.currentTheme.Primary).Render(netStr) + "\n")

		statsLines = 7 // sep + title + blank + cpu + mem + net + blank above sep
	}

	content.WriteString("\n  " + panelStyle().Bold(true).Foreground(m.currentTheme.Pink).Render("ACTIONS") + "\n")
	content.WriteString("    " + m.getHelpKeyStyle().Render("s") + " stop   " + m.getHelpKeyStyle().Render("a") + " start\n")
	content.WriteString("    " + m.getHelpKeyStyle().Render("t") + " restart   " + m.getHelpKeyStyle().Render("d") + " delete   " + m.getHelpKeyStyle().Render("c") + "/C theme\n")

	used := 14 + len(urls) + statsLines
	for i := used; i < height-2; i++ {
		content.WriteString("\n")
	}

	box := m.getPanelStyle().
		Width(width).
		Height(height).
		Render(content.String())

	return box
}

func (m Model) renderActionBar() string {
	style := m.getActionBarStyle()

	k := m.getHelpKeyBarStyle()
	muted := lipgloss.NewStyle().Foreground(m.currentTheme.Muted).Background(m.currentTheme.BgAction)

	if m.viewMode == "logs" {
		return style.Render("  " + k.Render("↑/↓") + " scroll   " + k.Render("r") + " refresh   " + k.Render("esc/q") + " back")
	}

	if len(m.containers) == 0 {
		return style.Render("  " + k.Render("r") + " refresh   " + k.Render("q") + " quit")
	}

	ctr := m.containers[m.cursor]

	var parts []string
	parts = append(parts, k.Render("↑/k")+" "+k.Render("↓/j")+" nav")
	parts = append(parts, k.Render("r")+" refresh")

	if ctr.IsRunning() {
		parts = append(parts, k.Render("s")+" stop")
	} else {
		parts = append(parts, k.Render("a")+" start")
	}

	parts = append(parts,
		k.Render("t")+" restart",
		k.Render("d")+" delete",
		k.Render("l")+" logs",
		k.Render("c")+"/C"+" theme",
		k.Render("q")+" quit",
	)

	left := strings.Join(parts, "   ")

	right := ""
	if m.confirmingDelete {
		right = "  " + lipgloss.NewStyle().Foreground(m.currentTheme.Red).Background(m.currentTheme.BgAction).Bold(true).Render("CONFIRM DELETE? (d/y/enter)")
	} else if m.statusMsg != "" {
		right = "  " + lipgloss.NewStyle().Foreground(m.currentTheme.Green).Background(m.currentTheme.BgAction).Bold(true).Render(m.statusMsg)
	} else {
		right = "  " + muted.Render(ctr.ShortID+"  "+truncate(ctr.Name, 28))
	}

	return style.Render("  " + left + right)
}

func (m Model) renderLogsView() string {
	liveDot := "●"
	if m.tick%2 == 0 {
		liveDot = "◉"
	}
	liveTag := lipgloss.NewStyle().Foreground(m.currentTheme.Green).Bold(true).Render(liveDot + " LIVE")
	title := m.getPanelTitleStyle().Render("LOGS") +
		"  " + lipgloss.NewStyle().Foreground(m.currentTheme.Cyan).Bold(true).Render(m.logsContainerName) +
		"  " + liveTag

	if !m.logsReady {
		body := "\n  Connecting to log stream...\n\n  Press esc or q to go back"
		return m.getPanelStyle().Width(m.width-2).Height(m.height-6).Render(title + body)
	}

	logsPane := m.logsViewport.View()

	help := lipgloss.NewStyle().Foreground(m.currentTheme.Muted).Render(
		"  ↑/↓  pgup/pgdn  home/end  •  r refresh  •  esc/q back",
	)

	body := "\n" + logsPane + "\n" + help
	return m.getPanelStyle().Width(m.width-2).Height(m.height-6).Render(title + body)
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	if key == "ctrl+c" || key == "q" {
		if m.viewMode == "logs" {
			cancelLogsStream(&m)
			m.viewMode = "list"
			m.statusMsg = ""
			return m, startStatsForCursor(&m)
		}
		return m, tea.Quit
	}

	if m.viewMode == "logs" {
		switch key {
		case "esc":
			cancelLogsStream(&m)
			m.viewMode = "list"
			m.statusMsg = ""
			return m, startStatsForCursor(&m)
		case "r":
			cancelLogsStream(&m)
			ctx, cancel := context.WithCancel(context.Background())
			m.logsCancelFn = cancel
			m.logsGeneration++
			m.loading = true
			m.logsReady = false
			m.logsLines = nil
			m.logsViewport.SetContent("Reconnecting...")
			return m, openLogsStreamCmd(m.dockerClient, m.logsContainerID, m.logsContainerName, ctx, m.logsGeneration)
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

	if m.statusMsg != "" && (key == "up" || key == "down" || key == "k" || key == "j") {
		m.statusMsg = ""
	}

	ctr := m.containers[m.cursor]
	id := ctr.ID
	name := ctr.Name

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
			m.confirmingDelete = false
			m.statusMsg = ""
			return m, nil
		}
	}

	switch key {
	case "s":
		if ctr.IsRunning() {
			m.loading = true
			m.statusMsg = ""
			return m, actionCmd(m.dockerClient, id, m.dockerClient.StopContainer, "Stopped")
		}

	case "a":
		if !ctr.IsRunning() {
			m.loading = true
			m.statusMsg = ""
			return m, actionCmd(m.dockerClient, id, m.dockerClient.StartContainer, "Started")
		}

	case "t":
		m.loading = true
		m.statusMsg = ""
		return m, actionCmd(m.dockerClient, id, m.dockerClient.RestartContainer, "Restarted")

	case "d":
		m.confirmingDelete = true
		m.statusMsg = "Press d / y / enter again to DELETE • esc to cancel"
		return m, nil

	case "l", "enter":
		cancelLogsStream(&m)

		ctx, cancel := context.WithCancel(context.Background())
		m.logsCancelFn = cancel
		m.logsGeneration++

		m.viewMode = "logs"
		m.loading = true
		m.statusMsg = ""
		m.logsReady = false
		m.logsLines = nil
		m.logsViewport.SetContent("Connecting to log stream...")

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

		return m, openLogsStreamCmd(m.dockerClient, id, name, ctx, m.logsGeneration)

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

	case "c", "C":
		m.currentTheme = nextTheme(m.currentTheme)
		m.statusMsg = "Theme: " + m.currentTheme.Name
		saveConfig(axonConfig{Theme: m.currentTheme.Name})
		if m.viewMode == "logs" && m.logsReady {
			m.logsViewport.SetContent(m.logsContent)
		}
		return m, nil
	}

	return m, startStatsForCursor(&m)
}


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

func openLogsStreamCmd(client *docker.Client, id, name string, ctx context.Context, gen int) tea.Cmd {
	return func() tea.Msg {
		stream, err := client.StreamLogs(ctx, id, 100)
		if err != nil {
			if ctx.Err() != nil {
				return logStreamDoneMsg{gen: gen}
			}
			return logsErrMsg{err: err}
		}
		scanner := bufio.NewScanner(stream)
		scanner.Buffer(make([]byte, 128*1024), 128*1024)
		return logStreamOpenedMsg{
			scanner: scanner,
			stream:  stream,
			id:      id,
			name:    name,
			gen:     gen,
		}
	}
}

func readNextLogLineCmd(scanner *bufio.Scanner, gen int) tea.Cmd {
	return func() tea.Msg {
		if scanner.Scan() {
			return logLineMsg{line: scanner.Text(), gen: gen}
		}
		return logStreamDoneMsg{gen: gen}
	}
}

func tickCmd() tea.Cmd {
	return tea.Tick(800*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func cancelLogsStream(m *Model) {
	if m.logsCancelFn != nil {
		m.logsCancelFn()
		m.logsCancelFn = nil
	}
	if m.logsStream != nil {
		m.logsStream.Close()
		m.logsStream = nil
	}
	m.logsScanner = nil
}

func cancelStatsStream(m *Model) {
	if m.statsCancelFn != nil {
		m.statsCancelFn()
		m.statsCancelFn = nil
	}
	if m.statsStream != nil {
		m.statsStream.Close()
		m.statsStream = nil
	}
	m.statsScanner = nil
	m.statsContainerID = ""
}

func startStatsForCursor(m *Model) tea.Cmd {
	if len(m.containers) == 0 || m.cursor >= len(m.containers) {
		return nil
	}
	ctr := m.containers[m.cursor]
	if !ctr.IsRunning() {
		cancelStatsStream(m)
		m.cpuPct = 0
		m.memUsed = 0
		m.memLimit = 0
		m.netRxRate = 0
		m.netTxRate = 0
		return nil
	}
	if m.statsContainerID == ctr.ID && m.statsCancelFn != nil {
		return nil 
	}
	cancelStatsStream(m)
	ctx, cancel := context.WithCancel(context.Background())
	m.statsCancelFn = cancel
	m.statsGen++
	m.statsContainerID = ctr.ID
	m.cpuPct = 0
	m.memUsed = 0
	m.netRxRate = 0
	m.netTxRate = 0
	m.prevNetRxBytes = 0
	m.prevNetTxBytes = 0
	m.prevStatsTime = time.Time{}
	return openStatsStreamCmd(m.dockerClient, ctr.ID, ctx, m.statsGen)
}

func openStatsStreamCmd(client *docker.Client, id string, ctx context.Context, gen int) tea.Cmd {
	return func() tea.Msg {
		stream, err := client.StreamStats(ctx, id)
		if err != nil {
			return statsStreamDoneMsg{gen: gen}
		}
		scanner := bufio.NewScanner(stream)
		scanner.Buffer(make([]byte, 256*1024), 256*1024)
		return statsStreamOpenedMsg{scanner: scanner, stream: stream, id: id, gen: gen}
	}
}

func readNextStatsLineCmd(scanner *bufio.Scanner, gen int) tea.Cmd {
	return func() tea.Msg {
		for scanner.Scan() {
			stats, err := docker.ParseStats(scanner.Bytes())
			if err != nil {
				continue
			}
			return statsMsg{stats: stats, gen: gen}
		}
		return statsStreamDoneMsg{gen: gen}
	}
}

type actionResultMsg struct {
	containers []docker.ContainerInfo
	message    string
}

type logsErrMsg struct {
	err error
}

type logStreamOpenedMsg struct {
	scanner *bufio.Scanner
	stream  io.ReadCloser
	id      string
	name    string
	gen     int
}

type logLineMsg struct {
	line string
	gen  int
}

type logStreamDoneMsg struct{ gen int }

type tickMsg time.Time

type statsStreamOpenedMsg struct {
	scanner *bufio.Scanner
	stream  io.ReadCloser
	id      string
	gen     int
}

type statsMsg struct {
	stats docker.ContainerStats
	gen   int
}

type statsStreamDoneMsg struct{ gen int }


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

func miniBar(pct float64, width int) string {
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	filled := int(pct / 100.0 * float64(width))
	if filled > width {
		filled = width
	}
	return strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
}

func formatBytes(b uint64) string {
	switch {
	case b < 1024:
		return fmt.Sprintf("%d B", b)
	case b < 1024*1024:
		return fmt.Sprintf("%.1f KB", float64(b)/1024)
	case b < 1024*1024*1024:
		return fmt.Sprintf("%.1f MB", float64(b)/(1024*1024))
	default:
		return fmt.Sprintf("%.2f GB", float64(b)/(1024*1024*1024))
	}
}

func compactPorts(ports string, maxW int) string {
	if ports == "" {
		return "-"
	}
	parts := strings.Split(ports, ", ")
	var items []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		proto := ""
		if strings.HasSuffix(p, "/udp") {
			proto = "/udp"
		}
		p = strings.TrimSuffix(strings.TrimSuffix(p, "/tcp"), "/udp")
		if idx := strings.Index(p, "->"); idx != -1 {
			host := p[:idx]
			container := p[idx+2:]
			if host == container {
				items = append(items, host+proto)
			} else {
				items = append(items, host+"→"+container+proto)
			}
		} else {
			items = append(items, p+proto)
		}
	}
	if len(items) == 0 {
		return "-"
	}
	result := items[0]
	if len(items) > 1 {
		result += fmt.Sprintf(" +%d", len(items)-1)
	}
	if len(result) > maxW {
		result = truncate(result, maxW)
	}
	return result
}

func compactImage(image string, maxW int) string {
	if strings.HasPrefix(image, "sha256:") && len(image) > 14 {
		image = "sha256:" + image[7:14] + "…"
	}
	return truncate(image, maxW)
}

func getAccessURLs(ports string) []string {
	if ports == "" {
		return nil
	}
	var urls []string
	parts := strings.Split(ports, ", ")
	for _, p := range parts {
		if idx := strings.Index(p, "->"); idx != -1 {
			hostPort := strings.TrimSpace(p[:idx])
			urls = append(urls, "http://localhost:"+hostPort)
		} else if strings.Contains(p, "/") {
			hostPort := strings.Split(p, "/")[0]
			urls = append(urls, "http://localhost:"+hostPort)
		}
	}
	return urls
}
