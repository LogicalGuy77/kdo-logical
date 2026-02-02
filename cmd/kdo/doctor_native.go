package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"

	"github.com/actualyze-ai/kdo/internal/opencode"
	"github.com/actualyze-ai/kdo/internal/ui"
	"github.com/spf13/cobra"
)

var (
	doctorNativeJSON bool
)

var doctorNativeCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Diagnose OpenCode installation",
	Long: `Check the health of the OpenCode installation.

Verifies:
  - OpenCode binary installation
  - Configuration directories
  - Required environment variables
  - MCP server dependencies (npx, uvx)

Examples:
  kdo doctor
  kdo doctor --json`,
	RunE: runDoctorNative,
}

func init() {
	doctorNativeCmd.Flags().BoolVar(&doctorNativeJSON, "json", false, "output as JSON")
}

// NativeDoctorReport holds the diagnostic report.
type NativeDoctorReport struct {
	Status  string              `json:"status"`
	Checks  []NativeDoctorCheck `json:"checks"`
	Summary NativeDoctorSummary `json:"summary"`
}

// NativeDoctorCheck represents a single diagnostic check.
type NativeDoctorCheck struct {
	Name       string `json:"name"`
	Category   string `json:"category"`
	Status     string `json:"status"`
	Message    string `json:"message,omitempty"`
	Suggestion string `json:"suggestion,omitempty"`
}

// NativeDoctorSummary holds check summary counts.
type NativeDoctorSummary struct {
	Total   int `json:"total"`
	Passed  int `json:"passed"`
	Warning int `json:"warning"`
	Failed  int `json:"failed"`
}

func runDoctorNative(_ *cobra.Command, _ []string) error {
	// Load .env file if it exists in current workspace
	cwd, _ := os.Getwd()
	_ = opencode.LoadDotenvIfExists(cwd)

	report := runNativeDoctorChecks()

	if doctorNativeJSON {
		return outputNativeDoctorJSON(report)
	}

	outputNativeDoctorTable(report)
	return nil
}

// runNativeDoctorChecks runs all diagnostic checks.
func runNativeDoctorChecks() *NativeDoctorReport {
	checks := []NativeDoctorCheck{
		checkOpenCodeBinary(),
		checkGlobalConfig(),
		checkWorkspaceConfig(),
		checkOpenRouterKey(),
		checkGitHubToken(),
		checkEXAKey(),
		checkTavilyMigration(),
		checkNpx(),
		checkUvx(),
	}
	checks = append(checks, checkMCPServers()...)

	return buildNativeDoctorReport(checks)
}

// checkOpenCodeBinary checks if OpenCode binary is installed.
func checkOpenCodeBinary() NativeDoctorCheck {
	check := NativeDoctorCheck{
		Name:     "OpenCode Binary",
		Category: "Installation",
	}

	bm, err := opencode.NewBinaryManager()
	if err != nil {
		check.Status = "failed"
		check.Message = fmt.Sprintf("Error: %v", err)
		return check
	}

	binaryPath, err := bm.GetBinaryPath()
	if err != nil {
		check.Status = "failed"
		check.Message = fmt.Sprintf("Error: %v", err)
		return check
	}

	if !opencode.IsBinaryInstalled(binaryPath) {
		check.Status = "failed"
		check.Message = "Not installed"
		check.Suggestion = "Install OpenCode from https://github.com/sst/opencode"
		return check
	}

	// Try to get version, but it's okay if we can't
	version, err := bm.GetInstalledVersion()
	if err != nil || version == "" {
		check.Status = "passed"
		check.Message = fmt.Sprintf("Installed at %s", binaryPath)
	} else {
		check.Status = "passed"
		check.Message = fmt.Sprintf("Version %s", version)
	}

	return check
}

// checkWorkspaceConfig checks if current workspace has .kdo config (Req 3.4, 7.5).
func checkWorkspaceConfig() NativeDoctorCheck {
	check := NativeDoctorCheck{
		Name:     "Workspace Config",
		Category: "Configuration",
	}

	cwd, err := os.Getwd()
	if err != nil {
		check.Status = "warning"
		check.Message = "Could not determine current directory"
		return check
	}

	if opencode.HasWorkspaceConfig(cwd) {
		check.Status = "passed"
		check.Message = fmt.Sprintf("%s/.kdo (found)", cwd)
	} else {
		check.Status = "warning"
		check.Message = "No .kdo directory in current workspace"
		check.Suggestion = "Create .kdo/ for project-specific config"
	}

	return check
}

// checkGlobalConfig checks if global config directory exists.
func checkGlobalConfig() NativeDoctorCheck {
	check := NativeDoctorCheck{
		Name:     "Global Config",
		Category: "Configuration",
	}

	configMgr, err := opencode.NewConfigManager()
	if err != nil {
		check.Status = "failed"
		check.Message = fmt.Sprintf("Error: %v", err)
		return check
	}

	if !configMgr.GlobalConfigExists() {
		check.Status = "warning"
		check.Message = "Not initialized"
		check.Suggestion = "Will be created on first 'kdo start'"
		return check
	}

	check.Status = "passed"
	check.Message = configMgr.GetGlobalConfigPath()
	return check
}

// checkOpenRouterKey checks if OPENROUTER_API_KEY is set.
func checkOpenRouterKey() NativeDoctorCheck {
	check := NativeDoctorCheck{
		Name:     "OPENROUTER_API_KEY",
		Category: "Environment",
	}

	if os.Getenv("OPENROUTER_API_KEY") == "" {
		check.Status = "failed"
		check.Message = "Not set"
		check.Suggestion = "Set OPENROUTER_API_KEY environment variable"
		return check
	}

	check.Status = "passed"
	check.Message = "Set"
	return check
}

// checkGitHubToken checks if GITHUB_TOKEN is set.
func checkGitHubToken() NativeDoctorCheck {
	check := NativeDoctorCheck{
		Name:     "GITHUB_TOKEN",
		Category: "Environment",
	}

	if os.Getenv("GITHUB_TOKEN") == "" {
		check.Status = "warning"
		check.Message = "Not set (optional)"
		check.Suggestion = "Set for GitHub MCP server"
		return check
	}

	check.Status = "passed"
	check.Message = "Set"
	return check
}

// checkNpx checks if npx is available for MCP servers.
func checkNpx() NativeDoctorCheck {
	check := NativeDoctorCheck{
		Name:     "npx",
		Category: "MCP Dependencies",
	}

	path, err := exec.LookPath("npx")
	if err != nil {
		check.Status = "warning"
		check.Message = "Not found"
		check.Suggestion = "Install Node.js for some MCP servers"
		return check
	}

	check.Status = "passed"
	check.Message = path
	return check
}

// checkUvx checks if uvx is available for MCP servers.
func checkUvx() NativeDoctorCheck {
	check := NativeDoctorCheck{
		Name:     "uvx",
		Category: "MCP Dependencies",
	}

	path, err := exec.LookPath("uvx")
	if err != nil {
		check.Status = "warning"
		check.Message = "Not found"
		check.Suggestion = "Install uv for Python MCP servers"
		return check
	}

	check.Status = "passed"
	check.Message = path
	return check
}

// checkEXAKey checks if EXA_API_KEY is set.
func checkEXAKey() NativeDoctorCheck {
	check := NativeDoctorCheck{
		Name:     "EXA_API_KEY",
		Category: "Environment",
	}

	if os.Getenv("EXA_API_KEY") == "" {
		check.Status = "warning"
		check.Message = "Not set (optional)"
		check.Suggestion = "Set for AI-native web search capabilities"
		return check
	}

	check.Status = "passed"
	check.Message = "Set"
	return check
}

// checkTavilyMigration checks for TAVILY usage and suggests migration to EXA.
func checkTavilyMigration() NativeDoctorCheck {
	check := NativeDoctorCheck{
		Name:     "Search Provider Migration",
		Category: "Environment",
	}

	hasTavily := os.Getenv("TAVILY_API_KEY") != ""
	hasEXA := os.Getenv("EXA_API_KEY") != ""
	tavilyEnabled := os.Getenv("KDO_ENABLE_TAVILY") == "true"

	if hasTavily && !hasEXA && !tavilyEnabled {
		check.Status = "warning"
		check.Message = "TAVILY_API_KEY detected"
		check.Suggestion = "Consider migrating to EXA for better performance. Set EXA_API_KEY or enable TAVILY with KDO_ENABLE_TAVILY=true"
		return check
	}

	if hasTavily && hasEXA && !tavilyEnabled {
		check.Status = "info"
		check.Message = "Both TAVILY and EXA keys detected"
		check.Suggestion = "Defaulting to EXA. Set KDO_ENABLE_TAVILY=true to use TAVILY"
		return check
	}

	if tavilyEnabled && hasTavily {
		check.Status = "info"
		check.Message = "Using legacy TAVILY (KDO_ENABLE_TAVILY=true)"
		check.Suggestion = "Consider migrating to EXA for native OpenCode integration"
		return check
	}

	check.Status = "passed"
	check.Message = "Using recommended search provider (EXA)"
	return check
}

// checkMCPServers checks the status of MCP servers (Req 4.4).
func checkMCPServers() []NativeDoctorCheck {
	var checks []NativeDoctorCheck

	// Collect environment variables including KDO-specific vars
	allEnvVars := make([]string, 0, len(opencode.RequiredEnvVars)+len(opencode.OptionalEnvVars)+len(opencode.KDOEnvVars))
	allEnvVars = append(allEnvVars, opencode.RequiredEnvVars...)
	allEnvVars = append(allEnvVars, opencode.OptionalEnvVars...)
	allEnvVars = append(allEnvVars, opencode.KDOEnvVars...)
	env := opencode.CollectEnvVars(allEnvVars)

	// Generate MCP config
	config := opencode.GenerateMCPConfig(env)

	// Check each server status
	for _, status := range config.GetServerStatuses() {
		check := NativeDoctorCheck{
			Name:     fmt.Sprintf("MCP: %s", status.Name),
			Category: "MCP Servers",
		}

		if status.Enabled {
			check.Status = "passed"
			check.Message = fmt.Sprintf("Enabled (%s)", status.Command)
		} else {
			check.Status = "warning"
			check.Message = fmt.Sprintf("Disabled: %s", status.Reason)
		}

		checks = append(checks, check)
	}

	return checks
}

// buildNativeDoctorReport builds the final report from checks.
func buildNativeDoctorReport(checks []NativeDoctorCheck) *NativeDoctorReport {
	summary := NativeDoctorSummary{Total: len(checks)}

	for _, check := range checks {
		switch check.Status {
		case "passed":
			summary.Passed++
		case "warning":
			summary.Warning++
		case "failed":
			summary.Failed++
		}
	}

	status := "healthy"
	if summary.Failed > 0 {
		status = "unhealthy"
	} else if summary.Warning > 0 {
		status = "degraded"
	}

	return &NativeDoctorReport{
		Status:  status,
		Checks:  checks,
		Summary: summary,
	}
}

// outputNativeDoctorJSON outputs the report as JSON.
func outputNativeDoctorJSON(report *NativeDoctorReport) error {
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling report: %w", err)
	}
	fmt.Println(string(data))
	return nil
}

// outputNativeDoctorTable outputs the report as a formatted table.
func outputNativeDoctorTable(report *NativeDoctorReport) {
	printNativeDoctorHeader()
	printNativeDoctorChecks(report.Checks)
	printNativeDoctorSummary(report)
}

// printNativeDoctorHeader prints the doctor header.
func printNativeDoctorHeader() {
	header := ui.InfoBox.Render("  KDO Doctor - Native Installation Health Check")
	fmt.Println(header)
	fmt.Println()
}

// printNativeDoctorChecks prints all checks grouped by category.
func printNativeDoctorChecks(checks []NativeDoctorCheck) {
	categories := []string{"Installation", "Configuration", "Environment", "MCP Dependencies", "MCP Servers"}

	for _, category := range categories {
		printNativeDoctorCategory(checks, category)
	}
}

// printNativeDoctorCategory prints checks for a specific category.
func printNativeDoctorCategory(checks []NativeDoctorCheck, category string) {
	filtered := filterNativeChecksByCategory(checks, category)
	if len(filtered) == 0 {
		return
	}

	fmt.Println(ui.SubheaderStyle.Render(category))
	table := ui.NewTable("Check", "Status", "Details")

	for _, check := range filtered {
		table.AddRow(check.Name, renderNativeCheckStatus(check.Status), check.Message)
	}

	fmt.Println(table.Render())
	fmt.Println()
}

// filterNativeChecksByCategory filters checks by category.
func filterNativeChecksByCategory(checks []NativeDoctorCheck, category string) []NativeDoctorCheck {
	var filtered []NativeDoctorCheck
	for _, check := range checks {
		if check.Category == category {
			filtered = append(filtered, check)
		}
	}
	return filtered
}

// renderNativeCheckStatus renders a check status with styling.
func renderNativeCheckStatus(status string) string {
	switch status {
	case "passed":
		return ui.StyleSuccess.Render(ui.IconSuccess + " OK")
	case "warning":
		return ui.StyleWarning.Render(ui.IconWarning + " Warning")
	case "failed":
		return ui.StyleError.Render(ui.IconError + " Failed")
	default:
		return status
	}
}

// printNativeDoctorSummary prints the summary line.
func printNativeDoctorSummary(report *NativeDoctorReport) {
	s := report.Summary
	var msg string

	switch {
	case s.Failed == 0 && s.Warning == 0:
		msg = fmt.Sprintf("All %d checks passed %s", s.Total, ui.IconSuccess)
		fmt.Println(ui.StyleSuccess.Render(msg))
	case s.Failed == 0:
		msg = fmt.Sprintf("%d/%d passed, %d warnings %s", s.Passed, s.Total, s.Warning, ui.IconWarning)
		fmt.Println(ui.StyleWarning.Render(msg))
	default:
		msg = fmt.Sprintf("%d/%d passed, %d failed %s", s.Passed, s.Total, s.Failed, ui.IconError)
		fmt.Println(ui.StyleError.Render(msg))
	}
}
