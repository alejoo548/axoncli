package docker

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Client is a lightweight Docker/Podman client that talks directly to the
// Engine API over a Unix socket or TCP. It avoids the heavy github.com/docker/docker
// SDK to keep the tool small and avoid dependency hell.
type Client struct {
	httpClient *http.Client
	baseURL    string // e.g. http://localhost or unix socket is handled via Transport
	socketPath string
}

// ContainerInfo is the UI-friendly container representation used across the app.
type ContainerInfo struct {
	ID      string
	ShortID string
	Names   []string
	Name    string
	Image   string
	State   string
	Status  string
	Created time.Time
	Ports   string // Pre-formatted port string, e.g. "8080->80, 443->443"
}

// port represents a port mapping from the Docker API.
type port struct {
	IP          string `json:"IP"`
	PrivatePort int    `json:"PrivatePort"`
	PublicPort  int    `json:"PublicPort"`
	Type        string `json:"Type"`
}

// dockerContainer is the shape returned by GET /containers/json.
type dockerContainer struct {
	ID      string   `json:"Id"`
	Names   []string `json:"Names"`
	Image   string   `json:"Image"`
	State   string   `json:"State"`
	Status  string   `json:"Status"`
	Created int64    `json:"Created"`
	Ports   []port   `json:"Ports"`
}

// NewClient creates a Docker/Podman client.
// It follows the same rules as the official docker CLI:
//
//   - Honors DOCKER_HOST (unix://..., tcp://..., etc.)
//   - Falls back to the default Docker socket
//   - Tries common rootless Podman socket locations as a last resort
//
// The client performs a quick ping on creation to verify connectivity.
func NewClient() (*Client, error) {
	socketPath, baseURL, err := resolveSocket()
	if err != nil {
		return nil, err
	}

	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			dialer := &net.Dialer{
				Timeout:   5 * time.Second,
				KeepAlive: 30 * time.Second,
			}
			return dialer.DialContext(ctx, "unix", socketPath)
		},
		// Reasonable defaults for a local daemon
		ForceAttemptHTTP2:     false,
		MaxIdleConns:          10,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   5 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}

	httpClient := &http.Client{
		Transport: transport,
		Timeout:   15 * time.Second,
	}

	c := &Client{
		httpClient: httpClient,
		baseURL:    baseURL,
		socketPath: socketPath,
	}

	// Verify we can actually talk to the daemon
	if err := c.ping(context.Background()); err != nil {
		return nil, fmt.Errorf("cannot connect to Docker/Podman daemon at %s: %w", socketPath, err)
	}

	return c, nil
}

// Close is a no-op for the socket-based client (kept for API compatibility).
func (c *Client) Close() error {
	return nil
}

// ListContainers returns all containers (running + stopped).
func (c *Client) ListContainers(ctx context.Context) ([]ContainerInfo, error) {
	reqURL := c.baseURL + "/containers/json?all=true"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call Docker API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Docker API returned %s: %s", resp.Status, string(body))
	}

	var raw []dockerContainer
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("failed to decode container list: %w", err)
	}

	result := make([]ContainerInfo, 0, len(raw))
	for _, r := range raw {
		info := ContainerInfo{
			ID:      r.ID,
			ShortID: shortID(r.ID),
			Names:   r.Names,
			Name:    primaryName(r.Names),
			Image:   r.Image,
			State:   r.State,
			Status:  r.Status,
			Created: time.Unix(r.Created, 0),
			Ports:   formatPorts(r.Ports),
		}
		result = append(result, info)
	}

	return result, nil
}

// ping performs a lightweight version check against the daemon.
func (c *Client) ping(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/version", nil)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status: %s", resp.Status)
	}
	return nil
}

// resolveSocket figures out which Unix socket to use.
// Priority:
//  1. DOCKER_HOST env var (if set and is a unix socket)
//  2. Default Docker socket: /var/run/docker.sock
//  3. Rootless Docker: $XDG_RUNTIME_DIR/docker.sock
//  4. Rootless Podman: $XDG_RUNTIME_DIR/podman/podman.sock or /run/user/$UID/podman/podman.sock
func resolveSocket() (socketPath, baseURL string, err error) {
	// 1. Explicit DOCKER_HOST
	if host := os.Getenv("DOCKER_HOST"); host != "" {
		if strings.HasPrefix(host, "unix://") {
			path := strings.TrimPrefix(host, "unix://")
			return path, "http://localhost", nil
		}
		// For tcp:// we would need a different transport.
		// For MVP we focus on local Unix sockets (most common on Linux).
		if strings.HasPrefix(host, "tcp://") {
			return "", "", fmt.Errorf("tcp:// DOCKER_HOST is not supported in this MVP (use unix:// socket instead)")
		}
	}

	// 2. Default system Docker socket
	defaultDocker := "/var/run/docker.sock"
	if fileExists(defaultDocker) {
		return defaultDocker, "http://localhost", nil
	}

	// 3. Rootless Docker socket
	if xdg := os.Getenv("XDG_RUNTIME_DIR"); xdg != "" {
		rootlessDocker := filepath.Join(xdg, "docker.sock")
		if fileExists(rootlessDocker) {
			return rootlessDocker, "http://localhost", nil
		}

		// 4. Rootless Podman (very common on Fedora)
		rootlessPodman := filepath.Join(xdg, "podman", "podman.sock")
		if fileExists(rootlessPodman) {
			return rootlessPodman, "http://localhost", nil
		}
	}

	// 5. Fallback Podman system socket (rootful Podman or user service)
	userID := os.Getenv("UID")
	if userID == "" {
		userID = fmt.Sprintf("%d", os.Getuid())
	}
	systemPodman := "/run/user/" + userID + "/podman/podman.sock"
	if fileExists(systemPodman) {
		return systemPodman, "http://localhost", nil
	}

	return "", "", fmt.Errorf("no Docker or Podman socket found. Tried:\n"+
		"  - /var/run/docker.sock\n"+
		"  - $XDG_RUNTIME_DIR/docker.sock\n"+
		"  - $XDG_RUNTIME_DIR/podman/podman.sock\n"+
		"  - /run/user/<uid>/podman/podman.sock\n\n"+
		"Make sure Docker is running (sudo systemctl start docker) or Podman socket is enabled.")
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func shortID(id string) string {
	if len(id) > 12 {
		return id[:12]
	}
	return id
}

func primaryName(names []string) string {
	if len(names) == 0 {
		return "<unnamed>"
	}
	name := names[0]
	return strings.TrimPrefix(name, "/")
}

// formatPorts turns Docker port mappings into a compact human string.
func formatPorts(ports []port) string {
	if len(ports) == 0 {
		return ""
	}
	var parts []string
	for _, p := range ports {
		if p.PublicPort > 0 {
			parts = append(parts, fmt.Sprintf("%d->%d/%s", p.PublicPort, p.PrivatePort, p.Type))
		} else {
			parts = append(parts, fmt.Sprintf("%d/%s", p.PrivatePort, p.Type))
		}
	}
	return strings.Join(parts, ", ")
}

// StateColor returns a suggested color name for the container state (used by UI).
func StateColor(state string) string {
	switch strings.ToLower(state) {
	case "running":
		return "green"
	case "exited":
		return "red"
	case "paused":
		return "yellow"
	case "restarting":
		return "cyan"
	case "created":
		return "blue"
	case "removing", "dead":
		return "magenta"
	default:
		return "gray"
	}
}

// IsRunning reports whether the container is currently running.
func (c ContainerInfo) IsRunning() bool {
	return strings.EqualFold(c.State, "running")
}

// IsExited reports whether the container has exited.
func (c ContainerInfo) IsExited() bool {
	return strings.EqualFold(c.State, "exited")
}

// DisplayStatus returns a pretty status string with a visual indicator.
func (c ContainerInfo) DisplayStatus() string {
	if c.IsRunning() {
		return "● " + c.Status
	}
	if c.IsExited() {
		return "○ " + c.Status
	}
	return "◌ " + c.Status
}

// ============================================================================
// Container control operations (for the TUI actions)
// ============================================================================

// StartContainer starts a stopped container.
func (c *Client) StartContainer(ctx context.Context, id string) error {
	reqURL := c.baseURL + "/containers/" + id + "/start"

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, nil)
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Docker returns 204 on success, 304 if already running
	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusNotModified {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to start container: %s", string(body))
	}
	return nil
}

// StopContainer stops a running container.
func (c *Client) StopContainer(ctx context.Context, id string) error {
	reqURL := c.baseURL + "/containers/" + id + "/stop"

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, nil)
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusNotModified {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to stop container: %s", string(body))
	}
	return nil
}

// RestartContainer restarts a container.
func (c *Client) RestartContainer(ctx context.Context, id string) error {
	reqURL := c.baseURL + "/containers/" + id + "/restart"

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, nil)
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to restart container: %s", string(body))
	}
	return nil
}

// RemoveContainer removes a container (force remove).
func (c *Client) RemoveContainer(ctx context.Context, id string) error {
	reqURL := c.baseURL + "/containers/" + id + "?force=true"

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, reqURL, nil)
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to remove container: %s", string(body))
	}
	return nil
}

// GetLogs fetches the last N lines of logs for a container.
// It returns stdout+stderr combined.
func (c *Client) GetLogs(ctx context.Context, id string, tail int) (string, error) {
	reqURL := fmt.Sprintf("%s/containers/%s/logs?stdout=1&stderr=1&tail=%d", c.baseURL, id, tail)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return "", err
	}

	// Docker logs endpoint returns raw stream with headers, but for simplicity
	// we ask for non-stream and read the body. For follow we would need hijack.
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("failed to get logs: %s", string(body))
	}

	// Docker log API prepends 8-byte headers per frame.
	// For a simple "last N lines" we can strip them or just read.
	// To keep it simple and reliable, we'll read and clean common prefixes.
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	logs := cleanDockerLogs(data)
	return logs, nil
}

// cleanDockerLogs strips the 8-byte Docker log headers.
func cleanDockerLogs(data []byte) string {
	var out []byte
	i := 0
	for i < len(data) {
		if i+8 > len(data) {
			out = append(out, data[i:]...)
			break
		}
		// header: [streamType, 0,0,0, size(4 bytes big endian)]
		size := int(data[i+4])<<24 | int(data[i+5])<<16 | int(data[i+6])<<8 | int(data[i+7])
		start := i + 8
		end := start + size
		if end > len(data) {
			end = len(data)
		}
		out = append(out, data[start:end]...)
		i = end
	}
	return string(out)
}
