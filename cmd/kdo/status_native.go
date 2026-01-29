package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/actualyze-ai/kdo/internal/opencode"
	"github.com/actualyze-ai/kdo/internal/ui"
	"github.com/spf13/cobra"
)

var (
	statusNativeJSON bool
)

var statusNativeCmd = &cobra.Command{
	Use:   "status",
	Short: "Show OpenCode installation status",
	Long: `Display status information for the OpenCode installation.

Shows:
  - OpenCode binary installation status and version
  - Global and workspace configuration paths
  - Environment variable status

Examples:
  kdo status
  kdo status --json`,
	RunE: runStatusNative,
}

func init() {
	statusNativeCmd.Flags().BoolVar(&statusNativeJSON, "json", false, "output as JSON")
}

// NativeStatus holds native installation status information.
type NativeStatus struct {
	Binary      BinaryStatus      `json:"binary"`
	Config      ConfigStatus      `json:"config"`
	Environment EnvironmentStatus `json:"environment"`
}

// BinaryStatus holds binary installation information.
type BinaryStatus struct {
	Installed bool   `json:"installed"`
	Version   string `json:"version,omitempty"`
	Path      string `json:"path"`
}

// ConfigStatus holds configuration directory information.
type ConfigStatus struct {
	GlobalPath      string `json:"globalPath"`
	GlobalExists    bool   `json:"globalExists"`
	WorkspacePath   string `json:"workspacePath"`
	WorkspaceExists bool   `json:"workspaceExists"`
}

// EnvironmentStatus holds environment variable information.
type EnvironmentStatus struct {
	OpenRouterKey bool `json:"openRouterKey"`
	GitHubToken   bool `json:"githubToken"`
	TavilyKey     bool `json:"tavilyKey"`
}

func runStatusNative(_ *cobra.Command, _ []string) error {
	status, err := gatherNativeStatus()
	if err != nil {
		return err
	}

	if statusNativeJSON {
		return outputNativeStatusJSON(status)
	}

	outputNativeStatusTable(status)
	return nil
}

// gatherNativeStatus collects all status information.
func gatherNativeStatus() (*NativeStatus, error) {
	status := &NativeStatus{}

	if err := gatherBinaryStatus(status); err != nil {
		return nil, err
	}

	if err := gatherConfigStatus(status); err != nil {
		return nil, err
	}

	gatherEnvironmentStatus(status)

	return status, nil
}

// gatherBinaryStatus collects binary installation status.
func gatherBinaryStatus(status *NativeStatus) error {
	bm, err := opencode.NewBinaryManager()
	if err != nil {
		return fmt.Errorf("creating binary manager: %w", err)
	}

	binaryPath, err := bm.GetBinaryPath()
	if err != nil {
		return fmt.Errorf("getting binary path: %w", err)
	}

	status.Binary.Path = binaryPath

	// Check if binary exists (regardless of version file)
	if opencode.IsBinaryInstalled(status.Binary.Path) {
		status.Binary.Installed = true

		// Try to get version from sidecar file
		version, err := bm.GetInstalledVersion()
		if err == nil && version != "" {
			status.Binary.Version = version
		} else {
			status.Binary.Version = "unknown"
		}
	}

	return nil
}

// gatherConfigStatus collects configuration directory status.
func gatherConfigStatus(status *NativeStatus) error {
	configMgr, err := opencode.NewConfigManager()
	if err != nil {
		return fmt.Errorf("creating config manager: %w", err)
	}

	status.Config.GlobalPath = configMgr.GetGlobalConfigPath()
	status.Config.GlobalExists = configMgr.GlobalConfigExists()

	workdir, _ := os.Getwd()
	status.Config.WorkspacePath = configMgr.GetWorkspaceConfigPath(workdir)
	status.Config.WorkspaceExists = opencode.HasWorkspaceConfig(workdir)

	return nil
}

// gatherEnvironmentStatus collects environment variable status.
func gatherEnvironmentStatus(status *NativeStatus) {
	status.Environment.OpenRouterKey = os.Getenv("OPENROUTER_API_KEY") != ""
	status.Environment.GitHubToken = os.Getenv("GITHUB_TOKEN") != ""
	status.Environment.TavilyKey = os.Getenv("TAVILY_API_KEY") != ""
}

// outputNativeStatusJSON outputs status as JSON.
func outputNativeStatusJSON(status *NativeStatus) error {
	data, err := json.MarshalIndent(status, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling status: %w", err)
	}
	fmt.Println(string(data))
	return nil
}

// outputNativeStatusTable outputs status as a formatted table.
func outputNativeStatusTable(status *NativeStatus) {
	printNativeBinaryStatus(status)
	printNativeConfigStatus(status)
	printNativeEnvironmentStatus(status)
}

// printNativeBinaryStatus prints binary installation status.
func printNativeBinaryStatus(status *NativeStatus) {
	fmt.Println(ui.SubheaderStyle.Render("Binary"))
	table := ui.NewTable("Property", "Value", "Status")

	if status.Binary.Installed {
		table.AddRow("OpenCode", status.Binary.Version, renderOK())
	} else {
		table.AddRow("OpenCode", "Not installed", renderMissing())
	}
	table.AddRow("Path", status.Binary.Path, "")

	fmt.Println(table.Render())
	fmt.Println()
}

// printNativeConfigStatus prints configuration directory status.
func printNativeConfigStatus(status *NativeStatus) {
	fmt.Println(ui.SubheaderStyle.Render("Configuration"))
	table := ui.NewTable("Directory", "Path", "Status")

	globalStatus := renderMissing()
	if status.Config.GlobalExists {
		globalStatus = renderOK()
	}
	table.AddRow("Global", status.Config.GlobalPath, globalStatus)

	workspaceStatus := ui.StyleWarning.Render("Not found (optional)")
	if status.Config.WorkspaceExists {
		workspaceStatus = renderOK()
	}
	table.AddRow("Workspace", status.Config.WorkspacePath, workspaceStatus)

	fmt.Println(table.Render())
	fmt.Println()
}

// printNativeEnvironmentStatus prints environment variable status.
func printNativeEnvironmentStatus(status *NativeStatus) {
	fmt.Println(ui.SubheaderStyle.Render("Environment"))
	table := ui.NewTable("Variable", "Status")

	table.AddRow("OPENROUTER_API_KEY", envStatus(status.Environment.OpenRouterKey, true))
	table.AddRow("GITHUB_TOKEN", envStatus(status.Environment.GitHubToken, false))
	table.AddRow("TAVILY_API_KEY", envStatus(status.Environment.TavilyKey, false))

	fmt.Println(table.Render())
}

// envStatus returns a status string for an environment variable.
func envStatus(set, required bool) string {
	if set {
		return renderOK()
	}
	if required {
		return renderMissing()
	}
	return ui.StyleWarning.Render("Not set (optional)")
}

// renderOK returns a styled OK status.
func renderOK() string {
	return ui.StyleSuccess.Render(ui.IconSuccess + " OK")
}

// renderMissing returns a styled missing status.
func renderMissing() string {
	return ui.StyleError.Render(ui.IconError + " Missing")
}
