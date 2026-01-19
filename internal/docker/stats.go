package docker

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/docker/docker/api/types/container"
)

// ContainerStats returns CPU and memory usage for a running container.
func (c *Client) ContainerStats(ctx context.Context, containerID string) (cpu, mem string, err error) {
	resp, err := c.api.ContainerStats(ctx, containerID, false)
	if err != nil {
		return "", "", err
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	var stats container.StatsResponse
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		return "", "", err
	}

	cpuPercent := calculateCPUPercent(stats)
	memUsage := calculateMemoryUsage(stats)

	cpuStr := fmt.Sprintf("%.1f%%", cpuPercent)
	memStr := fmt.Sprintf("%s / %s", formatBytes(memUsage), formatBytes(int64(stats.MemoryStats.Limit)))

	return cpuStr, memStr, nil
}

func calculateCPUPercent(stats container.StatsResponse) float64 {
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

func calculateMemoryUsage(stats container.StatsResponse) int64 {
	usage := int64(stats.MemoryStats.Usage)
	if cache, ok := stats.MemoryStats.Stats["cache"]; ok {
		return usage - int64(cache)
	}
	return usage
}
