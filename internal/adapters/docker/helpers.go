// Package docker provides Docker adapter implementations for the container repository port.
package docker

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/go-connections/nat"
)

// containerNameRe validates container names against Docker naming rules.
var containerNameRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)

// IsValidContainerName validates a container name against Docker naming rules.
func IsValidContainerName(name string) bool {
	return containerNameRe.MatchString(name)
}

// formatBytes converts bytes to human-readable format.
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

// formatUnixTime converts Unix timestamp to RFC3339 format.
func formatUnixTime(created int64) string {
	return time.Unix(created, 0).Format(time.RFC3339)
}

// formatPorts converts Docker ports to human-readable string.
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

// isKDOImage checks if an image tag belongs to KDO.
func isKDOImage(tag string) bool {
	return strings.Contains(tag, "ghcr.io/actualyze-ai/kdo")
}

// buildEnvSlice converts environment map to Docker env slice.
func buildEnvSlice(envMap map[string]string) []string {
	var result []string
	for k, v := range envMap {
		result = append(result, fmt.Sprintf("%s=%s", k, v))
	}
	return result
}

// buildMounts converts MountConfig slice to Docker mount slice.
func buildMounts(mounts []MountConfig) []mount.Mount {
	var result []mount.Mount
	for _, m := range mounts {
		if m.TmpFS {
			result = append(result, mount.Mount{
				Type:   mount.TypeTmpfs,
				Target: m.Target,
				TmpfsOptions: &mount.TmpfsOptions{
					SizeBytes: 1024 * 1024,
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

// buildPortBindings converts PortBinding slice to Docker port binding format.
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
			{HostIP: "0.0.0.0", HostPort: p.HostPort},
		}
	}

	return exposedPorts, portBindings
}

// modeLabel returns the mode label value.
func modeLabel(devMode bool) string {
	if devMode {
		return "dev"
	}
	return "prod"
}

// trimContainerName removes leading slash from container name.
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

// formatCreatedTime converts Unix timestamp to RFC3339 format.
func formatCreatedTime(created int64) string {
	return time.Unix(created, 0).Format(time.RFC3339)
}

// buildEnvVarsWithUserInfo adds user info to environment variables.
func buildEnvVarsWithUserInfo(cfg ContainerConfig) map[string]string {
	envVars := cfg.EnvVars
	if envVars == nil {
		envVars = make(map[string]string)
	}
	if cfg.User != "" {
		envVars["KDO_USER"] = cfg.User
	}
	if cfg.UID > 0 {
		envVars["KDO_UID"] = fmt.Sprintf("%d", cfg.UID)
	}
	if cfg.GID > 0 {
		envVars["KDO_GID"] = fmt.Sprintf("%d", cfg.GID)
	}
	return envVars
}
