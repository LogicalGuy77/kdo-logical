// Package docker provides Docker adapter implementations for the container repository port.
package docker

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
)

// LogsAdapter provides container log operations.
type LogsAdapter struct {
	client *client.Client
}

// NewLogsAdapter creates a new LogsAdapter.
func NewLogsAdapter(cli *client.Client) *LogsAdapter {
	return &LogsAdapter{client: cli}
}

// GetLogs retrieves container logs.
func (a *LogsAdapter) GetLogs(ctx context.Context, containerID string, opts LogOptions) (io.ReadCloser, error) {
	return a.client.ContainerLogs(ctx, containerID, container.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Follow:     opts.Follow,
		Tail:       opts.Tail,
		Since:      opts.Since,
		Timestamps: opts.Timestamps,
	})
}

// Attach attaches to a running container.
func (a *LogsAdapter) Attach(ctx context.Context, containerID string) (types.HijackedResponse, error) {
	return a.client.ContainerAttach(ctx, containerID, container.AttachOptions{
		Stream: true,
		Stdin:  true,
		Stdout: true,
		Stderr: true,
	})
}

// Inspect returns detailed container information.
func (a *LogsAdapter) Inspect(ctx context.Context, containerID string) (container.InspectResponse, error) {
	return a.client.ContainerInspect(ctx, containerID)
}

// GetStats returns container resource usage statistics.
func (a *LogsAdapter) GetStats(ctx context.Context, containerID string) (*ContainerStats, error) {
	resp, err := a.client.ContainerStats(ctx, containerID, false)
	if err != nil {
		return nil, fmt.Errorf("getting container stats: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	var stats container.StatsResponse
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		return nil, fmt.Errorf("decoding container stats: %w", err)
	}

	return a.calculateStats(stats), nil
}

// calculateStats computes CPU and memory statistics.
func (a *LogsAdapter) calculateStats(stats container.StatsResponse) *ContainerStats {
	cpuPercent := a.calculateCPUPercent(stats)
	memUsage := a.calculateMemoryUsage(stats)
	memLimit := stats.MemoryStats.Limit
	memPercent := float64(0)
	if memLimit > 0 {
		memPercent = float64(memUsage) / float64(memLimit) * 100
	}

	return &ContainerStats{
		CPUPercent:    cpuPercent,
		MemoryUsage:   memUsage,
		MemoryLimit:   memLimit,
		MemoryPercent: memPercent,
		CPUString:     fmt.Sprintf("%.1f%%", cpuPercent),
		MemoryString:  fmt.Sprintf("%s / %s", formatBytes(int64(memUsage)), formatBytes(int64(memLimit))),
	}
}

// calculateCPUPercent calculates CPU usage percentage.
func (a *LogsAdapter) calculateCPUPercent(stats container.StatsResponse) float64 {
	cpuDelta := float64(stats.CPUStats.CPUUsage.TotalUsage - stats.PreCPUStats.CPUUsage.TotalUsage)
	systemDelta := float64(stats.CPUStats.SystemUsage - stats.PreCPUStats.SystemUsage)
	if systemDelta <= 0 || cpuDelta <= 0 {
		return 0
	}
	cpuCount := float64(len(stats.CPUStats.CPUUsage.PercpuUsage))
	if cpuCount == 0 {
		cpuCount = 1
	}
	return (cpuDelta / systemDelta) * cpuCount * 100.0
}

// calculateMemoryUsage calculates memory usage excluding cache.
func (a *LogsAdapter) calculateMemoryUsage(stats container.StatsResponse) uint64 {
	usage := stats.MemoryStats.Usage
	if cache, ok := stats.MemoryStats.Stats["cache"]; ok {
		return usage - cache
	}
	return usage
}
