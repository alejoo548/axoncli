# AxonCLI

**A modern, lightweight Docker & Podman TUI for developers.**

Built with Go + [Bubble Tea](https://github.com/charmbracelet/bubbletea) + [Lipgloss](https://github.com/charmbracelet/lipgloss). Designed to feel fast, beautiful, and pleasant to use — especially on Fedora and other Linux distributions.

> **Status:** v0.1.0-alpha — functional and actively improving. Not yet a full Lazydocker replacement, but a clean, focused alternative with a unique personality.

## Features

- Clean split-view interface (containers list + details panel)
- Real-time container control: start, stop, restart, delete (with confirmation)
- Scrollable logs viewer for any container
- Visible access URLs directly in the details panel
- 14+ beautiful built-in themes (cycle with `c` / `C`)
- Works seamlessly with Docker and rootless Podman
- Colorful startup banner + persistent themed header
- Keyboard-first, low resource usage, full-screen TUI

## Installation

### From source (recommended for now)

```bash
git clone https://github.com/alejandro/axoncli.git
cd axoncli
go build -o axoncli ./cmd/axoncli

# Optional: install system-wide
sudo mv axoncli /usr/local/bin/
```

Run directly:

```bash
go run cmd/axoncli/main.go
```

### Go install (future)

```bash
go install github.com/alejandro/axoncli/cmd/axoncli@latest
```

## Usage

Simply run:

```bash
axoncli
```

### Command-line flags

```bash
axoncli --version     # or -v
axoncli --help        # or -h
```

## Keybindings

| Key                  | Action                                      |
|----------------------|---------------------------------------------|
| `↑` / `k`            | Move selection up                           |
| `↓` / `j`            | Move selection down                         |
| `PgUp` / `b`         | Page up                                     |
| `PgDn` / `f`         | Page down                                   |
| `Home` / `g`         | Jump to first container                     |
| `End` / `G`          | Jump to last container                      |
| `r`                  | Refresh container list                      |
| `a`                  | Start selected container                    |
| `s`                  | Stop selected container                     |
| `t`                  | Restart selected container                  |
| `d`                  | Delete selected container (with confirmation) |
| `l` or `Enter`       | Open logs viewer for selected container     |
| `c` / `C`            | Cycle UI theme (14+ themes available)       |
| `q` or `Ctrl+C`      | Quit                                        |

**In Logs view:**
- `↑` / `↓` — Scroll
- `PgUp` / `PgDn` — Page scroll
- `r` — Refresh logs
- `Esc` / `q` — Return to list

## Themes

AxonCLI ships with **14 built-in themes**. Press `c` or `C` anytime to cycle through them. The entire interface (backgrounds, borders, selection, logs, action bar, accents) instantly adapts.

Current themes include:
- Axon (default — mascot-inspired cyan + pink)
- Midnight, High Contrast
- Dracula, Solarized, Gruvbox
- Catppuccin, Nord, Tokyo Night
- Rose Pine, Everforest, One Dark, Monokai, Neon

## Screenshots

**Startup banner** (clean colorful "AXONCLI" using axolotl pink + bright cyan):

```
  ╭────────────────────────────╮
  │         AXONCLI            │
  ╰────────────────────────────╯
```

**Main interface** (list + details + themed header + action bar):

```
AxonCLI v0.1.0-alpha          Docker / Podman  •  12 containers  [Axon]
────────────────────────────────────────────────────────────────────────────
CONTAINERS (12)                              │ DETAILS
─────────────────────────────────────────────│
 ID      NAME           IMAGE          STATUS│  myapp
 abc123  myapp          nginx:latest   RUNNING│  Image: nginx:latest
 def456  redis          redis:7        EXITED │  Status: Up 2 hours
 ...                                          │  Ports:
                                              │    http://localhost:8080
ACTIONS                                       │
s stop   a start   t restart   d delete   c/C theme
```

**Logs view** (scrollable, themed):

```
LOGS   myapp
────────────────────────────────────────────────────────────────────────────
[2025-...] Starting nginx...
[2025-...] Listening on 0.0.0.0:80

↑/↓ scroll   r refresh   esc/q back
```

*(Add real screenshots when you have them — they make a huge difference for a TUI tool.)*

## Limitations (Alpha)

- Focused on individual containers (basic Docker Compose containers are visible but not managed as projects yet)
- Logs are the last ~300 lines (not real-time follow yet)
- No exec / shell into containers yet
- No images, volumes, or networks views (planned)
- Delete requires explicit confirmation (safety first)

We are transparent about the current scope so users know what to expect.

## Development

```bash
git clone https://github.com/alejandro/axoncli.git
cd axoncli
go run cmd/axoncli/main.go
```

The project uses a clean structure:
- `cmd/axoncli/main.go` — entrypoint + banner + flags
- `internal/docker/client.go` — lightweight Docker/Podman client (no heavy SDK)
- `internal/ui/` — Bubble Tea model, views, themes, banner

## Contributing

Feedback, bug reports, and ideas are very welcome — especially around:
- Navigation polish
- Theme suggestions
- Docker Compose integration
- Logs / exec improvements

Open an issue or pull request.

## License

MIT License — see [LICENSE](LICENSE) for details.

---

## Credits & Thanks

**AxonCLI** was built by **ale** in close collaboration with **Grok Build** (Grok, created by xAI).

- The idea, mascot, color palette (those beautiful axolotl pinks and bright cyans), vision, and relentless feedback came from ale.
- The architecture, implementation, iterative polishing, bug fixing, and professional finishing touches were developed together with Grok Build.

Made with ❤️, lots of pink, bright cyan, and a very patient back-and-forth.

---

**AxonCLI** — because your terminal deserves a cute, capable Docker client.