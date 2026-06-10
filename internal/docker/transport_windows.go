//go:build windows

package docker

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/Microsoft/go-winio"
)

const (
	dockerPipe         = `\\.\pipe\docker_engine`
	dockerDesktopPipe  = `\\.\pipe\dockerDesktopLinuxEngine`
	podmanPipe         = `\\.\pipe\podman-machine-default`
)

func buildTransport(socketPath string) *http.Transport {
	return &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return winio.DialPipeContext(ctx, socketPath)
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
		if strings.HasPrefix(host, "npipe://") {
			pipe := strings.TrimPrefix(host, "npipe://")
			pipe = strings.ReplaceAll(pipe, "/", `\`)
			return pipe, "http://localhost", nil
		}
		if strings.HasPrefix(host, "unix://") {
			return strings.TrimPrefix(host, "unix://"), "http://localhost", nil
		}
	}

	for _, pipe := range []string{dockerPipe, dockerDesktopPipe, podmanPipe} {
		if pipeExists(pipe) {
			return pipe, "http://localhost", nil
		}
	}

	return "", "", fmt.Errorf("no Docker or Podman named pipe found. Tried:\n" +
		"  - " + dockerPipe + "\n" +
		"  - " + dockerDesktopPipe + "\n" +
		"  - " + podmanPipe + "\n\n" +
		"Make sure Docker Desktop or Podman Desktop is running.")
}

func pipeExists(pipe string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	conn, err := winio.DialPipeContext(ctx, pipe)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}
