package docker

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type Client struct {
	httpClient      *http.Client
	streamingClient *http.Client
	baseURL         string
	socketPath      string
}

type ContainerInfo struct {
	ID      string
	ShortID string
	Names   []string
	Name    string
	Image   string
	State   string
	Status  string
	Created time.Time
	Ports   string
}

type port struct {
	IP          string `json:"IP"`
	PrivatePort int    `json:"PrivatePort"`
	PublicPort  int    `json:"PublicPort"`
	Type        string `json:"Type"`
}

type dockerContainer struct {
	ID      string   `json:"Id"`
	Names   []string `json:"Names"`
	Image   string   `json:"Image"`
	State   string   `json:"State"`
	Status  string   `json:"Status"`
	Created int64    `json:"Created"`
	Ports   []port   `json:"Ports"`
}

func NewClient() (*Client, error) {
	socketPath, baseURL, err := resolveSocket()
	if err != nil {
		return nil, err
	}

	transport := buildTransport(socketPath)

	httpClient := &http.Client{
		Transport: transport,
		Timeout:   15 * time.Second,
	}

	streamingClient := &http.Client{
		Transport: transport,
	}

	c := &Client{
		httpClient:      httpClient,
		streamingClient: streamingClient,
		baseURL:         baseURL,
		socketPath:      socketPath,
	}

	if err := c.ping(context.Background()); err != nil {
		return nil, fmt.Errorf("cannot connect to Docker/Podman daemon at %s: %w", socketPath, err)
	}

	return c, nil
}

func (c *Client) Close() error {
	return nil
}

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

func (c ContainerInfo) IsRunning() bool {
	return strings.EqualFold(c.State, "running")
}

func (c ContainerInfo) IsExited() bool {
	return strings.EqualFold(c.State, "exited")
}

func (c ContainerInfo) DisplayStatus() string {
	if c.IsRunning() {
		return "● " + c.Status
	}
	if c.IsExited() {
		return "○ " + c.Status
	}
	return "◌ " + c.Status
}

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

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusNotModified {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to start container: %s", string(body))
	}
	return nil
}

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

func (c *Client) GetLogs(ctx context.Context, id string, tail int) (string, error) {
	reqURL := fmt.Sprintf("%s/containers/%s/logs?stdout=1&stderr=1&tail=%d", c.baseURL, id, tail)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return "", err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("failed to get logs: %s", string(body))
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	logs := cleanDockerLogs(data)
	return logs, nil
}

type dockerLogStripper struct {
	r         io.ReadCloser
	remaining int
}

func (d *dockerLogStripper) Read(p []byte) (n int, err error) {
	if len(p) == 0 {
		return 0, nil
	}
	for d.remaining == 0 {
		var hdr [8]byte
		if _, err := io.ReadFull(d.r, hdr[:]); err != nil {
			return 0, err
		}
		d.remaining = int(hdr[4])<<24 | int(hdr[5])<<16 | int(hdr[6])<<8 | int(hdr[7])
	}
	if len(p) > d.remaining {
		p = p[:d.remaining]
	}
	n, err = d.r.Read(p)
	d.remaining -= n
	return
}

func (d *dockerLogStripper) Close() error { return d.r.Close() }

func (c *Client) StreamLogs(ctx context.Context, id string, tail int) (io.ReadCloser, error) {
	reqURL := fmt.Sprintf("%s/containers/%s/logs?stdout=1&stderr=1&tail=%d&follow=1", c.baseURL, id, tail)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.streamingClient.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, fmt.Errorf("failed to stream logs: %s", string(body))
	}

	return &dockerLogStripper{r: resp.Body}, nil
}



type ContainerStats struct {
	CPUPercent float64
	MemUsed    uint64
	MemLimit   uint64
	NetRxBytes uint64 
	NetTxBytes uint64 
}

type rawStats struct {
	CPUStats struct {
		CPUUsage struct {
			TotalUsage uint64 `json:"total_usage"`
		} `json:"cpu_usage"`
		SystemCPUUsage uint64 `json:"system_cpu_usage"`
		OnlineCPUs     int    `json:"online_cpus"`
	} `json:"cpu_stats"`
	PreCPUStats struct {
		CPUUsage struct {
			TotalUsage uint64 `json:"total_usage"`
		} `json:"cpu_usage"`
		SystemCPUUsage uint64 `json:"system_cpu_usage"`
	} `json:"precpu_stats"`
	MemoryStats struct {
		Usage uint64 `json:"usage"`
		Limit uint64 `json:"limit"`
		Stats struct {
			Cache        uint64 `json:"cache"`
			InactiveFile uint64 `json:"inactive_file"`
		} `json:"stats"`
	} `json:"memory_stats"`
	Networks map[string]struct {
		RxBytes uint64 `json:"rx_bytes"`
		TxBytes uint64 `json:"tx_bytes"`
	} `json:"networks"`
}

func ParseStats(data []byte) (ContainerStats, error) {
	var raw rawStats
	if err := json.Unmarshal(data, &raw); err != nil {
		return ContainerStats{}, err
	}

	cpuDelta := float64(raw.CPUStats.CPUUsage.TotalUsage - raw.PreCPUStats.CPUUsage.TotalUsage)
	sysDelta := float64(raw.CPUStats.SystemCPUUsage - raw.PreCPUStats.SystemCPUUsage)
	cpus := raw.CPUStats.OnlineCPUs
	if cpus == 0 {
		cpus = 1
	}
	var cpuPct float64
	if sysDelta > 0 && cpuDelta >= 0 {
		cpuPct = (cpuDelta / sysDelta) * float64(cpus) * 100.0
	}

	memUsed := raw.MemoryStats.Usage
	if cache := raw.MemoryStats.Stats.InactiveFile; cache > 0 && memUsed > cache {
		memUsed -= cache
	} else if cache := raw.MemoryStats.Stats.Cache; cache > 0 && memUsed > cache {
		memUsed -= cache
	}

	var rxTotal, txTotal uint64
	for _, iface := range raw.Networks {
		rxTotal += iface.RxBytes
		txTotal += iface.TxBytes
	}

	return ContainerStats{
		CPUPercent: cpuPct,
		MemUsed:    memUsed,
		MemLimit:   raw.MemoryStats.Limit,
		NetRxBytes: rxTotal,
		NetTxBytes: txTotal,
	}, nil
}

func (c *Client) StreamStats(ctx context.Context, id string) (io.ReadCloser, error) {
	reqURL := fmt.Sprintf("%s/containers/%s/stats?stream=1", c.baseURL, id)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.streamingClient.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, fmt.Errorf("stats: %s", string(body))
	}

	return resp.Body, nil
}

func cleanDockerLogs(data []byte) string {
	var out []byte
	i := 0
	for i < len(data) {
		if i+8 > len(data) {
			out = append(out, data[i:]...)
			break
		}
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
