package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/alejandro/axoncli/internal/docker"
	"github.com/alejandro/axoncli/internal/ui"

	tea "github.com/charmbracelet/bubbletea"
)

const (
	Version = "0.1.0-alpha"
)

func main() {
	var showVersion bool
	flag.BoolVar(&showVersion, "version", false, "Print version and exit")
	flag.BoolVar(&showVersion, "v", false, "Print version and exit")
	flag.Parse()

	if showVersion {
		fmt.Printf("AxonCLI %s\n", Version)
		os.Exit(0)
	}

	// Handle help before TUI (supports -h --help and after flag parse)
	for _, arg := range os.Args[1:] {
		if arg == "-h" || arg == "--help" {
			fmt.Println("AxonCLI - A modern Docker & Podman TUI for developers")
			fmt.Println()
			fmt.Println("Usage: axoncli [flags]")
			fmt.Println()
			fmt.Println("Flags:")
			fmt.Println("  -v, --version   Print version and exit")
			fmt.Println("  -h, --help      Show this help")
			fmt.Println()
			fmt.Println("Inside the TUI (all keys are case-friendly where it makes sense):")
			fmt.Println("  ↑/k  ↓/j        Navigate list")
			fmt.Println("  PgUp/b  PgDn/f  Page up/down (list + logs)")
			fmt.Println("  r               Refresh")
			fmt.Println("  a               Start container")
			fmt.Println("  s               Stop container")
			fmt.Println("  t               Restart container")
			fmt.Println("  d               Delete (with confirmation)")
			fmt.Println("  l or Enter      Open logs")
			fmt.Println("  c / C           Cycle theme (14 themes, full UI adapts)")
		fmt.Println("  g/home  G/end   Jump to first / last container")
			fmt.Println("  q / Ctrl+C      Quit")
			fmt.Println()
			fmt.Println("Theme switch (T / Ctrl+T) changes colors instantly and the whole")
			fmt.Println("platform (panels, selection, logs, action bar, etc.) adapts.")
			os.Exit(0)
		}
	}

	// ═══════════════════════════════════════════════════════════════
	// Beautiful startup banner with the Axon axolotl mascot
	// (recreated in colored characters / puntos, using the mascot's
	// own pink + cyan + teal palette)
	// ═══════════════════════════════════════════════════════════════
	ui.PrintBanner(Version)

	// Small delay so the colorful startup banner is visible when the program starts
	// (before AltScreen takes over the terminal).
	time.Sleep(650 * time.Millisecond)

	// Initialize Docker client
	// This respects DOCKER_HOST, DOCKER_CONTEXT, etc.
	dockerClient, err := docker.NewClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting to Docker daemon:\n  %v\n\n", err)
		fmt.Fprintln(os.Stderr, "Make sure Docker is running and you have permission to access it.")
		fmt.Fprintln(os.Stderr, "On Fedora, you may need to:")
		fmt.Fprintln(os.Stderr, "  • Add your user to the 'docker' group: sudo usermod -aG docker $USER")
		fmt.Fprintln(os.Stderr, "  • Or start the Docker service: sudo systemctl start docker")
		fmt.Fprintln(os.Stderr, "  • For rootless Podman, start the service: podman system service --time=0 &")
		os.Exit(1)
	}
	defer dockerClient.Close()

	// Create the Bubble Tea model (pass version for display)
	model := ui.NewModel(dockerClient, Version)

	// Create and run the program
	p := tea.NewProgram(
		model,
		tea.WithAltScreen(),       // Use alternate screen buffer (clean exit)
		tea.WithMouseCellMotion(), // Optional: enable mouse support for future
	)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running AxonCLI: %v\n", err)
		os.Exit(1)
	}
}
