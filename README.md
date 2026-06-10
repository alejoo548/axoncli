<div align="center">

```
    _                      ____  _     ___
   / \   __  _____  _ __  / ___|| |   |_ _|
  / _ \  \ \/ / _ \| '_ \| |    | |    | |
 / ___ \  >  < (_) | | | | |___ | |___ | |
/_/   \_\/_/\_\___/|_| |_|\____||_____|___|
```

**A modern Docker & Podman TUI for developers**

[![Go Version](https://img.shields.io/badge/Go-1.24+-00ADD8?style=flat-square&logo=go)](https://golang.org)
[![Platform](https://img.shields.io/badge/Platform-Linux%20%7C%20macOS%20%7C%20Windows-blue?style=flat-square)](https://github.com/alejoo548/axoncli/releases)
[![License](https://img.shields.io/badge/License-MIT-green?style=flat-square)](LICENSE)
[![Version](https://img.shields.io/badge/Version-v1.0.0-cyan?style=flat-square)](https://github.com/alejoo548/axoncli/releases/tag/v1.0.0)

</div>

---

## What is AxonCLI?

AxonCLI is a terminal UI for managing Docker and Podman containers — built with Go, [BubbleTea](https://github.com/charmbracelet/bubbletea) and [Lipgloss](https://github.com/charmbracelet/lipgloss). No mouse needed, no clunky web dashboard, just a fast and elegant TUI that lives in your terminal.

```
╭─────────────────────────────── AxonCLI v1.0.0 ──────────────────────────────────────╮
│  🐙  AxonCLI  ·  Docker & Podman Manager                           Theme: Catppuccin │
╰──────────────────────────────────────────────────────────────────────────────────────╯
╭──────────────────────────────── CONTAINERS ────────────────────────╮╭── DETAILS ────╮
│  ID              NAME              IMAGE            PORTS   STATUS  ││  ● nginx       │
│  ──────────────  ────────────────  ───────────────  ──────  ─────── ││  ─────────────│
│  a3f9e1bc2d4f  ▶ nginx             nginx:latest     80/tcp  ●RUNNING││               │
│  7c81da023e9b    postgres-dev       postgres:16      5432    ●RUNNING││  ID           │
│  2b56f830a17c    redis-cache        redis:alpine     6379    ●RUNNING││  a3f9e1bc2d4f │
│  d4e90c1f5a32    api-gateway        node:20-alpine   3000    ●RUNNING││               │
│  f1a2b3c4d5e6    worker-queue       python:3.12      —       ○EXITED ││  IMAGE        │
│  9e8d7c6b5a4f    old-service        ubuntu:22.04     —       ○EXITED ││  nginx:latest │
│                                                                      ││               │
│                                                                      ││  STATUS       │
│                                                                      ││  running      │
│                                                                      ││               │
│                                                                      ││  CREATED      │
│                                                                      ││  2 hours ago  │
│                                                                      ││               │
│                                                                      ││  PORTS        │
│                                                                      ││  0.0.0.0:80   │
│                                                                      ││               │
│                                                                      ││  RESOURCES    │
│                                                                      ││  CPU          │
│                                                                      ││  ████░░  38%  │
│                                                                      ││  RAM          │
│                                                                      ││  ██░░░░  24%  │
│                                                                      ││  NET ↓ / ↑    │
│                                                                      ││  1.2MB  340KB │
╰──────────────────────────────────────────────────────────────────────╯╰───────────────╯
  ↑↓ navigate · l/enter logs · a start · s stop · t restart · d delete · c theme · q quit
```

---

## Features

- **Real-time container list** — auto-refreshes, shows all containers (running + stopped)
- **Live log streaming** — tail logs in real time directly inside the TUI, no extra terminal needed
- **Live resource monitoring** — CPU%, RAM usage, and NET I/O with mini bar graphs, updated every second
- **Animated status badges** — `● RUNNING`, `○ EXITED`, `⏸ PAUSED`, `↺ RESTARTING` with live spinner
- **Container actions** — start, stop, restart, delete (with confirmation prompt) without leaving the TUI
- **14 built-in themes** — Axon, Midnight, Dracula, Catppuccin, Nord, Tokyo Night, Gruvbox, Rose Pine, One Dark, Monokai, Solarized, Neon, Everforest, High Contrast
- **Persistent theme** — your theme choice survives restarts (`~/.config/axoncli/config.json`)
- **Cross-platform** — Linux, macOS, Windows (Docker Desktop & Podman supported on all three)
- **Zero runtime dependencies** — single static binary, talks directly to the Docker socket

---

## Installation

### Download binary (recommended)

Grab the latest release from the [Releases page](https://github.com/alejoo548/axoncli/releases/tag/v1.0.0):

| Platform | Architecture | File |
|----------|-------------|------|
| Linux    | amd64       | `axoncli-linux-amd64` |
| Linux    | arm64       | `axoncli-linux-arm64` |
| macOS    | amd64       | `axoncli-darwin-amd64` |
| macOS    | arm64 (M1+) | `axoncli-darwin-arm64` |
| Windows  | amd64       | `axoncli-windows-amd64.exe` |

```bash
# Linux / macOS
chmod +x axoncli-linux-amd64
sudo mv axoncli-linux-amd64 /usr/local/bin/axoncli
axoncli
```

### Build from source

Requires **Go 1.24+**.

```bash
git clone https://github.com/alejoo548/axoncli.git
cd axoncli
go build -o axoncli ./cmd/axoncli/
./axoncli
```

---

## Requirements

### Linux / macOS

Docker daemon or Podman must be running. Your user needs access to the socket.

```bash
# Add user to docker group (Linux)
sudo usermod -aG docker $USER
newgrp docker

# Enable rootless Podman socket (Linux)
systemctl --user enable --now podman.socket
```

### Windows

- [Docker Desktop](https://www.docker.com/products/docker-desktop/) or [Podman Desktop](https://podman-desktop.io/) installed and running
- [Windows Terminal](https://aka.ms/terminal) recommended for correct Unicode rendering

AxonCLI auto-detects named pipes in this order:

1. `\\.\pipe\docker_engine` — Docker Desktop standard
2. `\\.\pipe\dockerDesktopLinuxEngine` — Docker Desktop WSL2 backend
3. `\\.\pipe\podman-machine-default` — Podman Desktop

### Custom socket (all platforms)

```bash
DOCKER_HOST=unix:///custom/path/docker.sock axoncli     # Linux/macOS
set DOCKER_HOST=npipe:////./pipe/docker_engine && axoncli  # Windows
```

---

## Keybindings

### Container list

| Key | Action |
|-----|--------|
| `↑` / `k` | Move up |
| `↓` / `j` | Move down |
| `PgUp` / `b` | Page up (8 rows) |
| `PgDn` / `f` | Page down (8 rows) |
| `Home` / `g` | Jump to first container |
| `End` / `G` | Jump to last container |
| `l` / `Enter` | Open live logs |
| `a` | Start selected container |
| `s` | Stop selected container |
| `t` | Restart selected container |
| `d` | Delete container (confirmation required) |
| `r` | Refresh list |
| `c` / `C` | Cycle theme |
| `q` / `Ctrl+C` | Quit |

### Log view

| Key | Action |
|-----|--------|
| `↑` `↓` `k` `j` | Scroll line by line |
| `PgUp` / `b` | Scroll half page up |
| `PgDn` / `f` | Scroll half page down |
| `Home` / `g` | Jump to top |
| `End` / `G` | Jump to bottom |
| `r` | Reconnect log stream |
| `Esc` | Back to container list |

---

## Themes

Press `c` to cycle through 14 themes. The choice is saved automatically to `~/.config/axoncli/config.json`.

| Theme | Style |
|-------|-------|
| **Axon** | Default — cyan on dark, purpose-built for AxonCLI |
| **Midnight** | Deep blue-purple |
| **Dracula** | Classic dark, purple accents |
| **Catppuccin** | Mocha pastel palette |
| **Nord** | Arctic blue tones |
| **Tokyo Night** | Inspired by Tokyo after dark |
| **Gruvbox** | Warm retro groove |
| **Rose Pine** | Soft warm soho tones |
| **One Dark** | Atom's iconic dark theme |
| **Monokai** | Vibrant retro-terminal energy |
| **Solarized** | Precision colors, low eye strain |
| **Neon** | High-energy neon glow |
| **Everforest** | Natural soft greens |
| **High Contrast** | Maximum readability |

---

## Architecture

AxonCLI communicates directly with the Docker Engine API over the Unix socket (or Windows named pipe) — **no Docker SDK**, no heavy runtime dependencies. Everything is raw HTTP over the socket using Go's standard `net/http`.

| Endpoint | Used for |
|----------|----------|
| `GET /containers/json?all=true` | Container list |
| `POST /containers/{id}/start` | Start container |
| `POST /containers/{id}/stop` | Stop container |
| `POST /containers/{id}/restart` | Restart container |
| `DELETE /containers/{id}` | Remove container |
| `GET /containers/{id}/logs?follow=1` | Live log streaming |
| `GET /containers/{id}/stats?stream=1` | Live resource stats |

```
axoncli/
├── cmd/axoncli/                # Entry point & CLI flags
├── internal/
│   ├── docker/
│   │   ├── client.go           # API client, container actions
│   │   ├── transport_unix.go   # Unix socket transport (Linux/macOS)
│   │   └── transport_windows.go# Named pipe transport (Windows)
│   └── ui/
│       ├── model.go            # BubbleTea model, Update loop, rendering
│       ├── theme.go            # 14 color themes
│       ├── config.go           # Theme persistence
│       ├── banner.go           # Startup banner
│       └── mascot.go           # Axolotl mascot ASCII art
```

---

## Contributing

Pull requests are welcome. For major changes, open an issue first to discuss what you'd like to change.

```bash
git clone https://github.com/alejoo548/axoncli.git
cd axoncli
go run ./cmd/axoncli/   # run in development
go build ./...          # verify all platforms compile
GOOS=windows go build ./...   # verify Windows build
```

---

## License

[MIT](LICENSE) — © 2025 Alejandro Hernandez
