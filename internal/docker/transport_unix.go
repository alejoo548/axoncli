//go:build !windows

package docker

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func buildTransport(socketPath string) *http.Transport {
	return &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			dialer := &net.Dialer{
				Timeout:   5 * time.Second,
				KeepAlive: 30 * time.Second,
			}
			return dialer.DialContext(ctx, "unix", socketPath)
		},
		ForceAttemptHTTP2:     false,
		MaxIdleConns:          10,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   5 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
}

func resolveSocket() (socketPath, baseURL string, err error) {
	if host := os.Getenv("DOCKER_HOST"); host != "" {
		if strings.HasPrefix(host, "unix://") {
			return strings.TrimPrefix(host, "unix://"), "http://localhost", nil
		}
		if strings.HasPrefix(host, "tcp://") {
			return "", "", fmt.Errorf("tcp:// DOCKER_HOST not supported — use unix:// socket instead")
		}
	}

	defaultDocker := "/var/run/docker.sock"
	if fileExists(defaultDocker) {
		return defaultDocker, "http://localhost", nil
	}

	if xdg := os.Getenv("XDG_RUNTIME_DIR"); xdg != "" {
		rootlessDocker := filepath.Join(xdg, "docker.sock")
		if fileExists(rootlessDocker) {
			return rootlessDocker, "http://localhost", nil
		}
		rootlessPodman := filepath.Join(xdg, "podman", "podman.sock")
		if fileExists(rootlessPodman) {
			return rootlessPodman, "http://localhost", nil
		}
	}

	userID := os.Getenv("UID")
	if userID == "" {
		userID = fmt.Sprintf("%d", os.Getuid())
	}
	systemPodman := "/run/user/" + userID + "/podman/podman.sock"
	if fileExists(systemPodman) {
		return systemPodman, "http://localhost", nil
	}

	return "", "", fmt.Errorf("no Docker or Podman socket found. Tried:\n" +
		"  - /var/run/docker.sock\n" +
		"  - $XDG_RUNTIME_DIR/docker.sock\n" +
		"  - $XDG_RUNTIME_DIR/podman/podman.sock\n" +
		"  - /run/user/<uid>/podman/podman.sock\n\n" +
		"Make sure Docker is running (sudo systemctl start docker) or Podman socket is enabled.")
}
