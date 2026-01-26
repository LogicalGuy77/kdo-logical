# Design Document: KDO Container Lifecycle CLI

## Overview

This design document describes the transformation of the `kdo` binary from a minimal placeholder into a full-featured CLI that manages the complete lifecycle of the KodeOps Docker container. The CLI will use Cobra for command structure, Viper for configuration management, the Docker SDK for container operations, and Lip Gloss for beautiful terminal output.

The implementation follows KodeOps' established design principles:
- **Cobra/Viper Pattern**: Industry-standard CLI framework with hierarchical commands, persistent flags, and multi-source configuration
- **Docker SDK Integration**: Native Go Docker client for container lifecycle management (pull, create, start, stop, logs, exec, attach)
- **Lip Gloss Styling**: Consistent, beautiful terminal output with styled tables, status badges, and error boxes
- **12-Factor Configuration**: Environment variables take precedence, with config file and flag overrides
- **Zero Docker Knowledge Required**: Users interact with `kdo` commands, never raw Docker commands

The CLI provides 11 commands covering the complete container lifecycle: `install`, `start`, `stop`, `status`, `logs`, `exec`, `attach`, `config`, `version`, `clean`, and `completion`. Each command follows consistent patterns for error handling, output formatting, and configuration binding.

## Architecture

### Package Structure

```
cmd/kdo/
├── main.go                    # Entry point, root command initialization
├── root.go                    # Root command definition, global flags, Viper setup
├── install.go                 # kdo install command
├── start.go                   # kdo start command
├── stop.go                    # kdo stop command
├── status.go                  # kdo status command
├── logs.go                    # kdo logs command
├── exec.go                    # kdo exec command
├── attach.go                  # kdo attach command
├── config.go                  # kdo config command (with subcommands)
├── version.go                 # kdo version command
├── clean.go                   # kdo clean command
└── completion.go              # kdo completion command

internal/
├── docker/                    # Docker SDK wrapper
│   ├── client.go              # Docker client initialization and lifecycle
│   ├── container.go           # Container operations (create, start, stop, etc.)
│   ├── image.go               # Image operations (pull, list, remove)
│   ├── exec.go                # Exec operations
│   └── types.go               # Container configuration types
├── config/                    # Configuration management
│   ├── config.go              # Viper configuration setup
│   ├── defaults.go            # Default configuration values
│   └── validation.go          # Configuration validation
├── ui/                        # Terminal UI components
│   ├── styles.go              # Lip Gloss style definitions
│   ├── table.go               # Table rendering utilities
│   ├── progress.go            # Progress indicators
│   ├── status.go              # Status badges and indicators
│   └── errors.go              # Error box rendering
└── version/                   # Version information
    └── version.go             # Build-time version injection
```

### Data Flow

**Command Execution Flow**:
1. User runs `kdo <command>` -> `cmd/kdo/main.go`
2. Cobra parses command and flags -> `cmd/kdo/<command>.go`
3. Viper resolves configuration (flags > env > file > defaults)
4. Command handler validates inputs
5. Docker client executes operation -> `internal/docker/`
6. UI renders output -> `internal/ui/`
7. Exit with appropriate code

**Configuration Resolution Flow**:
1. `cobra.OnInitialize(initConfig)` called at startup
2. Viper loads config file from `~/.kdo/config.yaml` (if exists)
3. Viper binds environment variables with `KDO_` prefix
4. Cobra flags bound to Viper keys
5. Precedence: CLI flags > Environment > Config file > Defaults

**Docker Operation Flow**:
1. Command handler calls `internal/docker` functions
2. Docker client created via `client.NewClientWithOpts(client.FromEnv)`
3. Operation executed with context and timeout
4. Results returned to command handler
5. UI renders success/error output

### Key Design Decisions

1. **Cobra Command Per File**: Each command in its own file for maintainability and clear ownership. Subcommands (e.g., `config list`, `config set`) grouped in parent command file.

2. **Docker SDK Over Shell Commands**: Use `github.com/docker/docker/client` directly instead of shelling out to `docker` CLI. Provides better error handling, progress tracking, and cross-platform compatibility.

3. **Centralized Lip Gloss Styles**: All styles defined in `internal/ui/styles.go` for consistency. Commands import and use these styles rather than defining their own.

4. **Viper for All Configuration**: Single source of truth for configuration. Commands access config via `viper.GetString()`, `viper.GetBool()`, etc.

5. **Context-Based Timeouts**: All Docker operations use `context.Context` with configurable timeouts for graceful cancellation.

6. **Graceful Degradation**: When terminal doesn't support colors (piped output, CI), Lip Gloss automatically degrades to plain text.

## Components and Interfaces

### Root Command (`cmd/kdo/root.go`)

```go
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile string
	verbose bool
	quiet   bool
	noColor bool
)

var rootCmd = &cobra.Command{
	Use:   "kdo",
	Short: "KodeOps Container Lifecycle Manager",
	Long: `kdo manages the complete lifecycle of the KodeOps Docker container.

KodeOps is an AI-powered SDLC automation platform built on OpenCode.
Use kdo to install, start, stop, and interact with the KodeOps container
without needing to know Docker commands.

Examples:
  kdo install              # Pull the latest KodeOps container image
  kdo start                # Start KodeOps in interactive mode
  kdo start --dev          # Start in development mode with hot-reloading
  kdo status               # Check container status
  kdo logs -f              # Follow container logs
  kdo exec bash            # Open a shell in the container
  kdo stop                 # Stop the running container`,
	SilenceUsage:  true,
	SilenceErrors: true,
}

// Execute runs the root command
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		// Error already printed by command
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	// Global persistent flags
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", 
		"config file (default is $HOME/.kdo/config.yaml)")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, 
		"enable verbose output for debugging")
	rootCmd.PersistentFlags().BoolVarP(&quiet, "quiet", "q", false, 
		"suppress non-essential output")
	rootCmd.PersistentFlags().BoolVar(&noColor, "no-color", false, 
		"disable colored output")

	// Bind flags to Viper
	viper.BindPFlag("verbose", rootCmd.PersistentFlags().Lookup("verbose"))
	viper.BindPFlag("quiet", rootCmd.PersistentFlags().Lookup("quiet"))
	viper.BindPFlag("no-color", rootCmd.PersistentFlags().Lookup("no-color"))

	// Add subcommands
	rootCmd.AddCommand(installCmd)
	rootCmd.AddCommand(startCmd)
	rootCmd.AddCommand(stopCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(logsCmd)
	rootCmd.AddCommand(execCmd)
	rootCmd.AddCommand(attachCmd)
	rootCmd.AddCommand(configCmd)
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(cleanCmd)
	rootCmd.AddCommand(completionCmd)
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)

		configDir := filepath.Join(home, ".kdo")
		viper.AddConfigPath(configDir)
		viper.SetConfigType("yaml")
		viper.SetConfigName("config")
	}

	// Environment variable binding with KDO_ prefix
	viper.SetEnvPrefix("KDO")
	viper.AutomaticEnv()

	// Read config file if it exists
	if err := viper.ReadInConfig(); err == nil {
		if verbose {
			fmt.Println("Using config file:", viper.ConfigFileUsed())
		}
	}

	// Set defaults
	setDefaults()
}

func setDefaults() {
	viper.SetDefault("default-mode", "prod")
	viper.SetDefault("image", "ghcr.io/actualyze-ai/kdo")
	viper.SetDefault("image-tag", "latest")
	viper.SetDefault("container-name", "kdo")
	viper.SetDefault("stop-timeout", 10)
	viper.SetDefault("verbose", false)
}
```

### Docker Client Interface (`internal/docker/client.go`)

```go
package docker

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/client"
)

// Client wraps the Docker API client with KDO-specific operations
type Client struct {
	api     *client.Client
	timeout time.Duration
}

// NewClient creates a new Docker client from environment
func NewClient() (*Client, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, fmt.Errorf("failed to create Docker client: %w", err)
	}

	return &Client{
		api:     cli,
		timeout: 30 * time.Second,
	}, nil
}

// Close closes the Docker client connection
func (c *Client) Close() error {
	return c.api.Close()
}

// Ping checks if Docker daemon is accessible
func (c *Client) Ping(ctx context.Context) error {
	_, err := c.api.Ping(ctx)
	if err != nil {
		return fmt.Errorf("Docker daemon not accessible: %w", err)
	}
	return nil
}

// IsDockerRunning checks if Docker is installed and running
func (c *Client) IsDockerRunning() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return c.Ping(ctx) == nil
}
```

### Container Operations (`internal/docker/container.go`)

```go
package docker

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/pkg/stdcopy"
)

// ContainerConfig holds configuration for creating a container
type ContainerConfig struct {
	Name        string
	Image       string
	DevMode     bool
	Detached    bool
	WorkDir     string
	EnvVars     map[string]string
	Mounts      []MountConfig
	Interactive bool
}

// MountConfig represents a volume mount
type MountConfig struct {
	Source   string
	Target   string
	ReadOnly bool
}

// ContainerInfo holds information about a container
type ContainerInfo struct {
	ID        string
	Name      string
	Image     string
	Status    string
	State     string
	Created   string
	Ports     string
	Mode      string // "dev" or "prod"
	CPUUsage  string
	MemUsage  string
}

// CreateContainer creates a new KDO container
func (c *Client) CreateContainer(ctx context.Context, cfg ContainerConfig) (string, error) {
	// Build container configuration
	containerCfg := &container.Config{
		Image:        cfg.Image,
		Tty:          cfg.Interactive,
		OpenStdin:    cfg.Interactive,
		AttachStdin:  cfg.Interactive,
		AttachStdout: true,
		AttachStderr: true,
		Env:          buildEnvSlice(cfg.EnvVars),
		WorkingDir:   "/workspace",
		Labels: map[string]string{
			"com.kodeops.managed": "true",
			"com.kodeops.mode":    modeLabel(cfg.DevMode),
		},
	}

	// Build host configuration with mounts
	hostCfg := &container.HostConfig{
		Mounts: buildMounts(cfg.Mounts),
	}

	// Create the container
	resp, err := c.api.ContainerCreate(ctx, containerCfg, hostCfg, nil, nil, cfg.Name)
	if err != nil {
		return "", fmt.Errorf("failed to create container: %w", err)
	}

	return resp.ID, nil
}

// StartContainer starts a container by ID
func (c *Client) StartContainer(ctx context.Context, containerID string) error {
	return c.api.ContainerStart(ctx, containerID, container.StartOptions{})
}

// StopContainer stops a container with timeout
func (c *Client) StopContainer(ctx context.Context, containerID string, timeout int) error {
	timeoutSec := timeout
	return c.api.ContainerStop(ctx, containerID, container.StopOptions{
		Timeout: &timeoutSec,
	})
}

// RemoveContainer removes a container
func (c *Client) RemoveContainer(ctx context.Context, containerID string, force bool) error {
	return c.api.ContainerRemove(ctx, containerID, container.RemoveOptions{
		Force: force,
	})
}

// ListKDOContainers lists all KDO-managed containers
func (c *Client) ListKDOContainers(ctx context.Context, all bool) ([]ContainerInfo, error) {
	filters := filters.NewArgs()
	filters.Add("label", "com.kodeops.managed=true")

	containers, err := c.api.ContainerList(ctx, container.ListOptions{
		All:     all,
		Filters: filters,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list containers: %w", err)
	}

	var result []ContainerInfo
	for _, c := range containers {
		info := ContainerInfo{
			ID:      c.ID[:12],
			Name:    trimContainerName(c.Names),
			Image:   c.Image,
			Status:  c.Status,
			State:   c.State,
			Created: formatCreatedTime(c.Created),
			Mode:    c.Labels["com.kodeops.mode"],
		}
		result = append(result, info)
	}

	return result, nil
}

// GetContainerLogs retrieves container logs
func (c *Client) GetContainerLogs(ctx context.Context, containerID string, opts LogOptions) (io.ReadCloser, error) {
	return c.api.ContainerLogs(ctx, containerID, container.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Follow:     opts.Follow,
		Tail:       opts.Tail,
		Since:      opts.Since,
		Timestamps: opts.Timestamps,
	})
}

// AttachContainer attaches to a running container
func (c *Client) AttachContainer(ctx context.Context, containerID string) (types.HijackedResponse, error) {
	return c.api.ContainerAttach(ctx, containerID, container.AttachOptions{
		Stream: true,
		Stdin:  true,
		Stdout: true,
		Stderr: true,
	})
}

// ExecInContainer executes a command in a running container
func (c *Client) ExecInContainer(ctx context.Context, containerID string, cmd []string, opts ExecOptions) error {
	execCfg := container.ExecOptions{
		Cmd:          cmd,
		AttachStdin:  opts.Interactive,
		AttachStdout: true,
		AttachStderr: true,
		Tty:          opts.TTY,
		WorkingDir:   opts.WorkDir,
		User:         opts.User,
	}

	execID, err := c.api.ContainerExecCreate(ctx, containerID, execCfg)
	if err != nil {
		return fmt.Errorf("failed to create exec: %w", err)
	}

	resp, err := c.api.ContainerExecAttach(ctx, execID.ID, container.ExecAttachOptions{
		Tty: opts.TTY,
	})
	if err != nil {
		return fmt.Errorf("failed to attach to exec: %w", err)
	}
	defer resp.Close()

	// Handle I/O
	if opts.TTY {
		_, err = io.Copy(os.Stdout, resp.Reader)
	} else {
		_, err = stdcopy.StdCopy(os.Stdout, os.Stderr, resp.Reader)
	}

	return err
}

// Helper types
type LogOptions struct {
	Follow     bool
	Tail       string
	Since      string
	Timestamps bool
}

type ExecOptions struct {
	Interactive bool
	TTY         bool
	WorkDir     string
	User        string
}

// Helper functions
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
		result = append(result, mount.Mount{
			Type:     mount.TypeBind,
			Source:   m.Source,
			Target:   m.Target,
			ReadOnly: m.ReadOnly,
		})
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
	// Docker prefixes names with /
	name := names[0]
	if len(name) > 0 && name[0] == '/' {
		return name[1:]
	}
	return name
}
```

### Image Operations (`internal/docker/image.go`)

```go
package docker

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/docker/docker/api/types/image"
)

// PullProgress represents image pull progress
type PullProgress struct {
	Status         string `json:"status"`
	Progress       string `json:"progress"`
	ProgressDetail struct {
		Current int64 `json:"current"`
		Total   int64 `json:"total"`
	} `json:"progressDetail"`
	ID string `json:"id"`
}

// PullImage pulls a Docker image with progress reporting
func (c *Client) PullImage(ctx context.Context, imageName string, progressFn func(PullProgress)) error {
	reader, err := c.api.ImagePull(ctx, imageName, image.PullOptions{})
	if err != nil {
		return fmt.Errorf("failed to pull image: %w", err)
	}
	defer reader.Close()

	decoder := json.NewDecoder(reader)
	for {
		var progress PullProgress
		if err := decoder.Decode(&progress); err != nil {
			if err == io.EOF {
				break
			}
			return fmt.Errorf("failed to decode pull progress: %w", err)
		}
		if progressFn != nil {
			progressFn(progress)
		}
	}

	return nil
}

// ImageExists checks if an image exists locally
func (c *Client) ImageExists(ctx context.Context, imageName string) (bool, error) {
	_, _, err := c.api.ImageInspectWithRaw(ctx, imageName)
	if err != nil {
		if client.IsErrNotFound(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// GetImageInfo returns information about an image
func (c *Client) GetImageInfo(ctx context.Context, imageName string) (*ImageInfo, error) {
	inspect, _, err := c.api.ImageInspectWithRaw(ctx, imageName)
	if err != nil {
		return nil, err
	}

	return &ImageInfo{
		ID:      inspect.ID[:12],
		Size:    formatBytes(inspect.Size),
		Created: inspect.Created,
		Tags:    inspect.RepoTags,
	}, nil
}

// RemoveImage removes a Docker image
func (c *Client) RemoveImage(ctx context.Context, imageName string, force bool) error {
	_, err := c.api.ImageRemove(ctx, imageName, image.RemoveOptions{
		Force:         force,
		PruneChildren: true,
	})
	return err
}

// ListKDOImages lists KDO-related images
func (c *Client) ListKDOImages(ctx context.Context) ([]ImageInfo, error) {
	images, err := c.api.ImageList(ctx, image.ListOptions{})
	if err != nil {
		return nil, err
	}

	var result []ImageInfo
	for _, img := range images {
		for _, tag := range img.RepoTags {
			if isKDOImage(tag) {
				result = append(result, ImageInfo{
					ID:      img.ID[:12],
					Size:    formatBytes(img.Size),
					Created: formatUnixTime(img.Created),
					Tags:    []string{tag},
				})
			}
		}
	}

	return result, nil
}

// ImageInfo holds information about a Docker image
type ImageInfo struct {
	ID      string
	Size    string
	Created string
	Tags    []string
}

func isKDOImage(tag string) bool {
	return strings.Contains(tag, "ghcr.io/actualyze-ai/kdo")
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
```

### Lip Gloss Styles (`internal/ui/styles.go`)

```go
package ui

import (
	"os"

	"github.com/charmbracelet/lipgloss"
)

// Color palette
var (
	ColorSuccess   = lipgloss.Color("#00FF00") // Green
	ColorError     = lipgloss.Color("#FF0000") // Red
	ColorWarning   = lipgloss.Color("#FFAA00") // Orange/Yellow
	ColorInfo      = lipgloss.Color("#00AAFF") // Cyan/Blue
	ColorMuted     = lipgloss.Color("#888888") // Gray
	ColorPrimary   = lipgloss.Color("#7B68EE") // Purple (KDO brand)
	ColorSecondary = lipgloss.Color("#4169E1") // Royal Blue
)

// Text styles
var (
	StyleBold      = lipgloss.NewStyle().Bold(true)
	StyleMuted     = lipgloss.NewStyle().Foreground(ColorMuted)
	StyleSuccess   = lipgloss.NewStyle().Foreground(ColorSuccess)
	StyleError     = lipgloss.NewStyle().Foreground(ColorError)
	StyleWarning   = lipgloss.NewStyle().Foreground(ColorWarning)
	StyleInfo      = lipgloss.NewStyle().Foreground(ColorInfo)
	StylePrimary   = lipgloss.NewStyle().Foreground(ColorPrimary)
)

// Status badge styles
var (
	BadgeRunning = lipgloss.NewStyle().
			Background(ColorSuccess).
			Foreground(lipgloss.Color("#FFFFFF")).
			Padding(0, 1).
			Bold(true)

	BadgeStopped = lipgloss.NewStyle().
			Background(ColorMuted).
			Foreground(lipgloss.Color("#FFFFFF")).
			Padding(0, 1)

	BadgeError = lipgloss.NewStyle().
			Background(ColorError).
			Foreground(lipgloss.Color("#FFFFFF")).
			Padding(0, 1).
			Bold(true)
)

// Box styles
var (
	ErrorBox = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(ColorError).
			Padding(1, 2).
			MarginTop(1).
			MarginBottom(1)

	SuccessBox = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(ColorSuccess).
			Padding(1, 2).
			MarginTop(1).
			MarginBottom(1)

	InfoBox = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(ColorInfo).
		Padding(1, 2).
		MarginTop(1).
		MarginBottom(1)
)

// Header styles
var (
	HeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorPrimary).
			MarginBottom(1)

	SubheaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorSecondary)
)

// Table styles
var (
	TableHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(ColorPrimary).
				Align(lipgloss.Center).
				Padding(0, 1)

	TableCellStyle = lipgloss.NewStyle().
			Padding(0, 1)

	TableOddRowStyle = TableCellStyle.Foreground(ColorMuted)

	TableEvenRowStyle = TableCellStyle.Foreground(lipgloss.Color("#CCCCCC"))
)

// Icons
const (
	IconSuccess = "✓"
	IconError   = "✗"
	IconWarning = "⚠"
	IconInfo    = "ℹ"
	IconArrow   = "→"
	IconBullet  = "•"
)

// ColorEnabled returns true if color output is enabled
func ColorEnabled() bool {
	// Check for --no-color flag or NO_COLOR env var
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	// Check if stdout is a terminal
	if fileInfo, _ := os.Stdout.Stat(); (fileInfo.Mode() & os.ModeCharDevice) == 0 {
		return false
	}
	return true
}

// DisableColors disables all Lip Gloss styling
func DisableColors() {
	lipgloss.SetColorProfile(lipgloss.Ascii)
}

// EnableColors enables Lip Gloss styling based on terminal capabilities
func EnableColors() {
	// Lip Gloss auto-detects terminal capabilities
	lipgloss.SetColorProfile(lipgloss.TrueColor)
}
```

### Error Rendering (`internal/ui/errors.go`)

```go
package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// RenderError renders a styled error message with remediation suggestions
func RenderError(title string, message string, suggestions []string) string {
	var sb strings.Builder

	// Error icon and title
	titleLine := fmt.Sprintf("%s %s", 
		StyleError.Render(IconError), 
		StyleBold.Render(title))
	sb.WriteString(titleLine)
	sb.WriteString("\n\n")

	// Error message
	sb.WriteString(message)

	// Suggestions
	if len(suggestions) > 0 {
		sb.WriteString("\n\n")
		sb.WriteString(StyleMuted.Render("Suggestions:"))
		sb.WriteString("\n")
		for _, s := range suggestions {
			sb.WriteString(fmt.Sprintf("  %s %s\n", IconBullet, s))
		}
	}

	return ErrorBox.Render(sb.String())
}

// RenderSuccess renders a styled success message
func RenderSuccess(message string) string {
	return fmt.Sprintf("%s %s", 
		StyleSuccess.Render(IconSuccess), 
		message)
}

// RenderWarning renders a styled warning message
func RenderWarning(message string) string {
	return fmt.Sprintf("%s %s", 
		StyleWarning.Render(IconWarning), 
		message)
}

// RenderInfo renders a styled info message
func RenderInfo(message string) string {
	return fmt.Sprintf("%s %s", 
		StyleInfo.Render(IconInfo), 
		message)
}

// DockerNotRunningError returns a formatted error for Docker not running
func DockerNotRunningError() string {
	return RenderError(
		"Docker Not Running",
		"The Docker daemon is not accessible.",
		[]string{
			"Ensure Docker Desktop is running",
			"On Linux, check: sudo systemctl status docker",
			"Verify Docker installation: docker --version",
		},
	)
}

// MissingAPIKeyError returns a formatted error for missing API key
func MissingAPIKeyError() string {
	return RenderError(
		"Missing API Key",
		"OPENROUTER_API_KEY environment variable is not set.",
		[]string{
			"Set the environment variable: export OPENROUTER_API_KEY='sk-or-v1-xxxxx'",
			"Get your API key at: https://openrouter.ai/keys",
			"Or use: kdo start --api-key <key>",
		},
	)
}

// NoContainerRunningError returns a formatted error for no running container
func NoContainerRunningError() string {
	return RenderError(
		"No Container Running",
		"No KDO container is currently running.",
		[]string{
			"Start a container: kdo start",
			"Check container status: kdo status --all",
		},
	)
}

// ImageNotFoundError returns a formatted error for missing image
func ImageNotFoundError(imageName string) string {
	return RenderError(
		"Image Not Found",
		fmt.Sprintf("The image '%s' is not available locally.", imageName),
		[]string{
			"Install the image: kdo install",
			"Pull a specific version: kdo install --version <tag>",
		},
	)
}
```

### Table Rendering (`internal/ui/table.go`)

```go
package ui

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
)

// Table wraps lipgloss table with KDO styling
type Table struct {
	headers []string
	rows    [][]string
}

// NewTable creates a new styled table
func NewTable(headers ...string) *Table {
	return &Table{
		headers: headers,
		rows:    [][]string{},
	}
}

// AddRow adds a row to the table
func (t *Table) AddRow(cells ...string) {
	t.rows = append(t.rows, cells)
}

// Render renders the table as a string
func (t *Table) Render() string {
	tbl := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(ColorPrimary)).
		StyleFunc(func(row, col int) lipgloss.Style {
			switch {
			case row == table.HeaderRow:
				return TableHeaderStyle
			case row%2 == 0:
				return TableEvenRowStyle
			default:
				return TableOddRowStyle
			}
		}).
		Headers(t.headers...).
		Rows(t.rows...)

	return tbl.String()
}

// RenderStatusBadge renders a status badge based on container state
func RenderStatusBadge(state string) string {
	switch state {
	case "running":
		return BadgeRunning.Render("RUNNING")
	case "exited", "dead":
		return BadgeError.Render("STOPPED")
	default:
		return BadgeStopped.Render(strings.ToUpper(state))
	}
}

// RenderModeBadge renders a mode badge (dev/prod)
func RenderModeBadge(mode string) string {
	if mode == "dev" {
		return lipgloss.NewStyle().
			Background(ColorWarning).
			Foreground(lipgloss.Color("#000000")).
			Padding(0, 1).
			Render("DEV")
	}
	return lipgloss.NewStyle().
		Background(ColorInfo).
		Foreground(lipgloss.Color("#FFFFFF")).
		Padding(0, 1).
		Render("PROD")
}
```

## Data Models

### Configuration Structure (`internal/config/config.go`)

```go
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

// Config represents the KDO configuration
type Config struct {
	// API Keys (sensitive - prefer env vars)
	APIKey       string `yaml:"api-key,omitempty" mapstructure:"api-key"`
	Model        string `yaml:"model,omitempty" mapstructure:"model"`
	GitHubToken  string `yaml:"github-token,omitempty" mapstructure:"github-token"`
	TavilyAPIKey string `yaml:"tavily-api-key,omitempty" mapstructure:"tavily-api-key"`

	// Container settings
	DefaultMode   string `yaml:"default-mode" mapstructure:"default-mode"`
	Image         string `yaml:"image" mapstructure:"image"`
	ImageTag      string `yaml:"image-tag" mapstructure:"image-tag"`
	WorkDir       string `yaml:"workdir,omitempty" mapstructure:"workdir"`
	ContainerName string `yaml:"container-name" mapstructure:"container-name"`

	// Behavior settings
	Verbose bool `yaml:"verbose" mapstructure:"verbose"`
	Quiet   bool `yaml:"quiet" mapstructure:"quiet"`
	NoColor bool `yaml:"no-color" mapstructure:"no-color"`

	// Timeouts
	StopTimeout int `yaml:"stop-timeout" mapstructure:"stop-timeout"`
}

// ConfigPath returns the path to the config file
func ConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".kdo", "config.yaml")
}

// ConfigDir returns the path to the config directory
func ConfigDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".kdo")
}

// EnsureConfigDir creates the config directory if it doesn't exist
func EnsureConfigDir() error {
	dir := ConfigDir()
	return os.MkdirAll(dir, 0755)
}

// SaveConfig saves a configuration value to the config file
func SaveConfig(key, value string) error {
	if err := EnsureConfigDir(); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Load existing config
	cfg := make(map[string]interface{})
	configPath := ConfigPath()
	
	if data, err := os.ReadFile(configPath); err == nil {
		yaml.Unmarshal(data, &cfg)
	}

	// Update value
	cfg[key] = value

	// Write back
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

// RemoveConfig removes a configuration key from the config file
func RemoveConfig(key string) error {
	cfg := make(map[string]interface{})
	configPath := ConfigPath()
	
	if data, err := os.ReadFile(configPath); err == nil {
		yaml.Unmarshal(data, &cfg)
	}

	delete(cfg, key)

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	return os.WriteFile(configPath, data, 0600)
}

// IsSensitiveKey returns true if the key contains sensitive data
func IsSensitiveKey(key string) bool {
	sensitiveKeys := []string{"api-key", "github-token", "tavily-api-key"}
	for _, k := range sensitiveKeys {
		if k == key {
			return true
		}
	}
	return false
}

// ValidateConfig validates configuration values
func ValidateConfig(key, value string) error {
	switch key {
	case "default-mode":
		if value != "dev" && value != "prod" {
			return fmt.Errorf("default-mode must be 'dev' or 'prod'")
		}
	case "stop-timeout":
		// Must be a positive integer
		var timeout int
		if _, err := fmt.Sscanf(value, "%d", &timeout); err != nil || timeout < 0 {
			return fmt.Errorf("stop-timeout must be a positive integer")
		}
	case "image":
		if value == "" {
			return fmt.Errorf("image cannot be empty")
		}
	}
	return nil
}
```

### Version Information (`internal/version/version.go`)

```go
package version

import (
	"fmt"
	"runtime"
)

// Build-time variables (set via ldflags)
var (
	Version   = "dev"
	Commit    = "unknown"
	BuildDate = "unknown"
)

// Info holds version information
type Info struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	BuildDate string `json:"buildDate"`
	GoVersion string `json:"goVersion"`
	Platform  string `json:"platform"`
}

// Get returns the current version info
func Get() Info {
	return Info{
		Version:   Version,
		Commit:    Commit,
		BuildDate: BuildDate,
		GoVersion: runtime.Version(),
		Platform:  fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH),
	}
}

// String returns a formatted version string
func (i Info) String() string {
	return fmt.Sprintf("kdo version %s\n  Commit:     %s\n  Built:      %s\n  Go version: %s\n  Platform:   %s",
		i.Version, i.Commit, i.BuildDate, i.GoVersion, i.Platform)
}

// Short returns just the version number
func (i Info) Short() string {
	return i.Version
}
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Configuration Precedence

*For any* configuration key, the resolved value SHALL follow precedence: CLI flag > environment variable > config file > default value.

**Validates: Requirements 1.10**

### Property 2: Help Text Completeness

*For any* command or subcommand, running with `--help` SHALL display usage, description, available flags, and at least one example.

**Validates: Requirements 1.3, 1.4**

### Property 3: Docker Daemon Validation

*For any* command that requires Docker (install, start, stop, status, logs, exec, attach, clean), the system SHALL validate Docker daemon accessibility before proceeding.

**Validates: Requirements 12.1**

### Property 4: API Key Requirement

*For any* `kdo start` invocation, the system SHALL require OPENROUTER_API_KEY to be set (via env, config, or flag) and display a clear error with remediation if missing.

**Validates: Requirements 3.6**

### Property 5: Container Labeling

*For any* container created by `kdo start`, the container SHALL have labels `com.kodeops.managed=true` and `com.kodeops.mode={dev|prod}`.

**Validates: Requirements 5.7**

### Property 6: Volume Mount Correctness (Dev Mode)

*For any* `kdo start --dev` invocation, the container SHALL have all required volume mounts: defaults, cmd, internal, go.mod, go.sum, workspace, .kdo, and .ssh (read-only).

**Validates: Requirements 3.4**

### Property 7: Environment Variable Passthrough

*For any* `kdo start` invocation, the container SHALL receive environment variables OPENROUTER_API_KEY, OPENROUTER_MODEL, GITHUB_TOKEN, and TAVILY_API_KEY if set in the host environment.

**Validates: Requirements 3.5**

### Property 8: Graceful Stop Timeout

*For any* `kdo stop` invocation without `--force`, the system SHALL wait the configured timeout (default 10s) before forcefully terminating.

**Validates: Requirements 4.3, 4.4**

### Property 9: Container Name Uniqueness

*For any* `kdo start` invocation, if a container with the same name already exists and is running, the system SHALL NOT create a new container but instead offer to attach or stop.

**Validates: Requirements 3.9**

### Property 10: Log Streaming Continuity

*For any* `kdo logs --follow` invocation, the log stream SHALL continue until interrupted by the user (Ctrl+C) or container termination.

**Validates: Requirements 6.2**

### Property 11: Exec Default Shell

*For any* `kdo exec` invocation without a command argument, the system SHALL start an interactive `/bin/bash` shell.

**Validates: Requirements 7.2**

### Property 12: Config File Permissions

*For any* config file write operation that includes sensitive values, the file permissions SHALL be set to 0600 (owner read/write only).

**Validates: Requirements 15.6, NFR Security 3**

### Property 13: Exit Code Semantics

*For any* command execution, the exit code SHALL be: 0 for success, 1 for general errors, 2 for usage errors.

**Validates: Requirements 12.8**

### Property 14: Color Graceful Degradation

*For any* command execution where stdout is not a TTY or `--no-color` is set, the output SHALL be plain text without ANSI escape codes.

**Validates: Requirements 14.8, 14.9**

### Property 15: Shell Completion Correctness

*For any* shell completion script generated by `kdo completion {bash|zsh|fish|powershell}`, the script SHALL provide completions for all commands, subcommands, and flags.

**Validates: Requirements 13.5**

### Property 16: Image Pull Progress

*For any* `kdo install` invocation, the system SHALL display progress information during the image pull operation unless `--quiet` is set.

**Validates: Requirements 2.7**

### Property 17: Clean Confirmation

*For any* `kdo clean --all` invocation that would remove running containers, the system SHALL prompt for confirmation unless `--force` is provided.

**Validates: Requirements 11.4**

### Property 18: Version Check Network Isolation

*For any* `kdo version` invocation without `--check`, the system SHALL NOT perform any network operations.

**Validates: NFR Performance 2**

### Property 19: Startup Performance

*For any* `kdo --help` invocation, the command SHALL complete within 100 milliseconds.

**Validates: NFR Performance 1**

### Property 20: Container Mode Detection

*For any* `kdo status` output, the system SHALL correctly identify and display whether each container is running in Development_Mode or Production_Mode.

**Validates: Requirements 5.7**

## Error Handling

### Error Types

```go
package errors

import (
	"errors"
	"fmt"
)

// Sentinel errors
var (
	ErrDockerNotRunning    = errors.New("docker daemon not running")
	ErrContainerNotFound   = errors.New("container not found")
	ErrContainerNotRunning = errors.New("container not running")
	ErrImageNotFound       = errors.New("image not found")
	ErrMissingAPIKey       = errors.New("OPENROUTER_API_KEY not set")
	ErrInvalidConfig       = errors.New("invalid configuration")
	ErrContainerExists     = errors.New("container already exists")
)

// CommandError wraps errors with command context
type CommandError struct {
	Command string
	Err     error
}

func (e *CommandError) Error() string {
	return fmt.Sprintf("%s: %v", e.Command, e.Err)
}

func (e *CommandError) Unwrap() error {
	return e.Err
}

// DockerError wraps Docker API errors
type DockerError struct {
	Operation string
	Resource  string
	Err       error
}

func (e *DockerError) Error() string {
	return fmt.Sprintf("docker %s %s: %v", e.Operation, e.Resource, e.Err)
}

func (e *DockerError) Unwrap() error {
	return e.Err
}

// ConfigError represents configuration errors
type ConfigError struct {
	Key     string
	Value   string
	Message string
}

func (e *ConfigError) Error() string {
	return fmt.Sprintf("config error for '%s': %s", e.Key, e.Message)
}
```

### Exit Code Mapping

| Exit Code | Meaning | Example |
|-----------|---------|---------|
| 0 | Success | Command completed successfully |
| 1 | General error | Docker operation failed, container error |
| 2 | Usage error | Invalid flags, missing required arguments |

## Testing Strategy

### Test Layer Assignment (MANDATORY)

| Property | Test Layer | Test File | Rationale |
|----------|------------|-----------|-----------|
| Property 1: Config Precedence | Unit | `internal/config/config_test.go` | Pure Viper logic testing |
| Property 2: Help Text Completeness | Unit | `cmd/kdo/commands_test.go` | Cobra command inspection |
| Property 3: Docker Daemon Validation | Integration | `test/integration/docker_test.go` | Requires Docker daemon |
| Property 4: API Key Requirement | Unit | `cmd/kdo/start_test.go` | Validation logic testing |
| Property 5: Container Labeling | Integration | `test/integration/container_test.go` | Requires container creation |
| Property 6: Volume Mount Correctness | Integration | `test/integration/start_test.go` | Requires container inspection |
| Property 7: Env Var Passthrough | Integration | `test/integration/start_test.go` | Requires container creation |
| Property 8: Graceful Stop Timeout | Integration | `test/integration/stop_test.go` | Requires running container |
| Property 9: Container Name Uniqueness | Integration | `test/integration/start_test.go` | Requires container state |
| Property 10: Log Streaming | Integration | `test/integration/logs_test.go` | Requires running container |
| Property 11: Exec Default Shell | Unit | `cmd/kdo/exec_test.go` | Command argument handling |
| Property 12: Config File Permissions | Unit | `internal/config/config_test.go` | File permission verification |
| Property 13: Exit Code Semantics | Integration | `test/integration/exitcode_test.go` | Requires command execution |
| Property 14: Color Degradation | Unit | `internal/ui/styles_test.go` | Terminal detection logic |
| Property 15: Shell Completion | Unit | `cmd/kdo/completion_test.go` | Cobra completion generation |
| Property 16: Image Pull Progress | Integration | `test/integration/install_test.go` | Requires image pull |
| Property 17: Clean Confirmation | Unit | `cmd/kdo/clean_test.go` | Prompt logic testing |
| Property 18: Version Network Isolation | Unit | `cmd/kdo/version_test.go` | No network calls verification |
| Property 19: Startup Performance | Property | `cmd/kdo/performance_property_test.go` | Timing verification |
| Property 20: Container Mode Detection | Integration | `test/integration/status_test.go` | Requires container inspection |

### Unit Tests (Standard Go Testing)

Test pure business logic and validation (NO infrastructure):

- **Configuration Logic**: `internal/config/config_test.go`
  - Viper precedence verification
  - Config file parsing
  - Validation functions

- **UI Rendering**: `internal/ui/*_test.go`
  - Style application
  - Table rendering
  - Error formatting

- **Command Setup**: `cmd/kdo/*_test.go`
  - Flag definitions
  - Help text presence
  - Argument validation

### Property-Based Tests (gopter)

Test universal properties across random inputs:

**Property Test 1: Configuration Key Normalization**
- **File**: `internal/config/config_property_test.go`
- Generate random configuration keys
- Apply normalization (env prefix, case conversion)
- Assert consistent resolution
- **Validates: Property 1, Requirements 1.9, 1.10**

**Property Test 2: Container Name Validation**
- **File**: `internal/docker/container_property_test.go`
- Generate random container names
- Validate against Docker naming rules
- Assert valid names accepted, invalid rejected
- **Validates: Property 9, Requirements 3.10**

**Property Test 3: Startup Performance**
- **File**: `cmd/kdo/performance_property_test.go`
- Run `kdo --help` multiple times
- Measure execution time
- Assert all executions complete within 100ms
- **Validates: Property 19, NFR Performance 1**

### Integration Tests (Go + Docker)

Test actual Docker operations:

| Command | Test File | Scenarios |
|---------|-----------|-----------|
| `kdo install` | `test/integration/install_test.go` | Pull success, already exists, force pull |
| `kdo start` | `test/integration/start_test.go` | Interactive, detached, dev mode, missing API key |
| `kdo stop` | `test/integration/stop_test.go` | Graceful, force, timeout, not running |
| `kdo status` | `test/integration/status_test.go` | Running, stopped, no containers |
| `kdo logs` | `test/integration/logs_test.go` | Tail, follow, timestamps |
| `kdo exec` | `test/integration/exec_test.go` | Command, shell, workdir |
| `kdo clean` | `test/integration/clean_test.go` | Containers, images, dry-run |

### E2E Tests

N/A - No Kubernetes-specific features in CLI.

## Implementation Notes

### Configuration

All configuration via environment variables (12-factor principles):

```bash
# Required for container operation
KDO_API_KEY=sk-or-v1-xxxxx           # Or OPENROUTER_API_KEY

# Optional configuration
KDO_MODEL=anthropic/claude-sonnet-4   # Or OPENROUTER_MODEL
KDO_GITHUB_TOKEN=ghp_xxxxx            # Or GITHUB_TOKEN
KDO_TAVILY_API_KEY=tvly-xxxxx         # Or TAVILY_API_KEY

# CLI behavior
KDO_DEFAULT_MODE=dev                  # Default start mode
KDO_IMAGE=ghcr.io/actualyze-ai/kdo      # Container image
KDO_IMAGE_TAG=latest                  # Image tag
KDO_CONTAINER_NAME=kdo                # Container name
KDO_VERBOSE=true                      # Verbose output
```

### Security Considerations

- **API Key Masking**: API keys are never logged or displayed in verbose output
- **Command-Line Warning**: Warn users when API keys are passed via `--api-key` flag (visible in process list)
- **Config File Permissions**: Set 0600 permissions on config files containing sensitive values
- **Environment Variable Preference**: Recommend environment variables over config file for secrets
- **No Credential Caching**: Credentials are read fresh on each command execution

### Performance Considerations

- **Lazy Docker Client**: Docker client created only when needed, not at startup
- **Cached Container Status**: Container list cached within single command execution
- **Minimal Dependencies**: Only import packages needed for each command
- **Fast Help Display**: Help text rendered without Docker client initialization
- **Parallel Image Layers**: Docker SDK handles parallel layer downloads

### Build Integration

Update `magefiles/magefile.go` to inject version information:

```go
func buildBinary(goos, goarch string) error {
	version := getVersion()
	commit := getCommit()
	buildDate := time.Now().UTC().Format(time.RFC3339)
	
	ldflags := fmt.Sprintf("-s -w -X github.com/actualyze-ai/kdo/internal/version.Version=%s -X github.com/actualyze-ai/kdo/internal/version.Commit=%s -X github.com/actualyze-ai/kdo/internal/version.BuildDate=%s",
		version, commit, buildDate)
	
	// ... rest of build
}
```

## Dependencies

### External Libraries

| Library | Version | Purpose |
|---------|---------|---------|
| `github.com/spf13/cobra` | v1.8+ | CLI framework |
| `github.com/spf13/viper` | v1.18+ | Configuration management |
| `github.com/docker/docker` | v25+ | Docker SDK for Go |
| `github.com/charmbracelet/lipgloss` | v0.10+ | Terminal styling |
| `gopkg.in/yaml.v3` | v3.0+ | YAML parsing for config |

### Internal Dependencies

| Package | Purpose |
|---------|---------|
| `internal/docker` | Docker client wrapper and operations |
| `internal/config` | Configuration management |
| `internal/ui` | Terminal UI components and styling |
| `internal/version` | Version information |

### go.mod Updates

```go
module github.com/actualyze-ai/kdo

go 1.24

require (
	github.com/charmbracelet/lipgloss v0.10.0
	github.com/docker/docker v25.0.0+incompatible
	github.com/leanovate/gopter v0.2.11
	github.com/actualyze-ai/mage v1.16.1
	github.com/spf13/cobra v1.8.0
	github.com/spf13/viper v1.18.0
	gopkg.in/yaml.v3 v3.0.1
)
```

---

## Suggested Memory Persistence

**Type**: Architecture Decision
**Path**: `.basic-memory/decisions/adr-2026-01-13-kdo-cli-architecture.md`
**Summary**: Designed Cobra/Viper CLI architecture for KDO container lifecycle management with 11 commands. Key decisions include Docker SDK integration (not shell commands), centralized Lip Gloss styling in `internal/ui/`, Viper configuration with KDO_ prefix, and container labeling for mode detection. Commands follow consistent patterns for error handling with styled output boxes and exit codes.
