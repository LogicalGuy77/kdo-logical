package docker

import (
	"fmt"
	"strings"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/go-connections/nat"
)

func buildEnvSlice(envMap map[string]string) []string {
	var result []string
	for k, v := range envMap {
		result = append(result, fmt.Sprintf("%s=%s", k, v))
	}
	return result
}

func buildMounts(mounts []MountConfig) []mount.Mount {
	var result []mount.Mount
	for _, m := range mounts {
		if m.TmpFS {
			// Mount as tmpfs to shadow existing directory
			result = append(result, mount.Mount{
				Type:   mount.TypeTmpfs,
				Target: m.Target,
				TmpfsOptions: &mount.TmpfsOptions{
					SizeBytes: 1024 * 1024, // 1MB - just needs to be empty
				},
			})
		} else {
			result = append(result, mount.Mount{
				Type:     mount.TypeBind,
				Source:   m.Source,
				Target:   m.Target,
				ReadOnly: m.ReadOnly,
			})
		}
	}
	return result
}

func modeLabel(devMode bool) string {
	if devMode {
		return "dev"
	}
	return "prod"
}

func trimContainerName(names []string) string {
	if len(names) == 0 {
		return ""
	}
	name := names[0]
	if name != "" && name[0] == '/' {
		return name[1:]
	}
	return name
}

func formatCreatedTime(created int64) string {
	createdAt := time.Unix(created, 0)
	return createdAt.Format(time.RFC3339)
}

func formatUnixTime(created int64) string {
	createdAt := time.Unix(created, 0)
	return createdAt.Format(time.RFC3339)
}

func formatPorts(ports []container.Port) string {
	if len(ports) == 0 {
		return ""
	}
	var result []string
	for _, p := range ports {
		if p.PublicPort != 0 {
			result = append(result, fmt.Sprintf("%d->%d/%s", p.PublicPort, p.PrivatePort, p.Type))
		} else {
			result = append(result, fmt.Sprintf("%d/%s", p.PrivatePort, p.Type))
		}
	}
	return strings.Join(result, ", ")
}

func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

func isKDOImage(tag string) bool {
	return strings.Contains(tag, "ghcr.io/actualyze-ai/kdo")
}

// buildPortBindings converts PortBinding slice to Docker's port binding format.
func buildPortBindings(ports []PortBinding) (nat.PortSet, nat.PortMap) {
	if len(ports) == 0 {
		return nil, nil
	}

	exposedPorts := nat.PortSet{}
	portBindings := nat.PortMap{}

	for _, p := range ports {
		protocol := p.Protocol
		if protocol == "" {
			protocol = "tcp"
		}

		containerPort := nat.Port(fmt.Sprintf("%s/%s", p.ContainerPort, protocol))
		exposedPorts[containerPort] = struct{}{}
		portBindings[containerPort] = []nat.PortBinding{
			{
				HostIP:   "0.0.0.0",
				HostPort: p.HostPort,
			},
		}
	}

	return exposedPorts, portBindings
}
