package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	dockeradapter "github.com/actualyze-ai/kdo/internal/adapters/docker"
	"github.com/actualyze-ai/kdo/internal/ui"
	"github.com/spf13/cobra"
)

var (
	doctorImage string
	doctorDev   bool
	doctorJSON  bool
)

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Diagnose KodeOps image and show installed tool versions",
	Long: `Examine a KodeOps Docker image and display a formatted list of all
major tools and their versions.

This command creates a temporary container from the specified image,
runs version commands for each tool, and displays the results in a
colored table format.

Examples:
  kdo doctor                # Check default image
  kdo doctor --dev          # Check dev image
  kdo doctor --image myimg  # Check specific image
  kdo doctor --json         # Output as JSON`,
	RunE: runDoctor,
}

func init() {
	doctorCmd.Flags().StringVarP(&doctorImage, "image", "i", "", "specific image to examine")
	doctorCmd.Flags().BoolVarP(&doctorDev, "dev", "d", false, "use dev image")
	doctorCmd.Flags().BoolVarP(&doctorJSON, "json", "j", false, "output as JSON")
}

const doctorTimeout = 60 * time.Second

func runDoctor(_ *cobra.Command, _ []string) error {
	client, err := ensureDocker()
	if err != nil {
		return err
	}
	defer func() { _ = client.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), doctorTimeout)
	defer cancel()

	imageName := resolveImageName(doctorDev, doctorImage)

	report, err := checkImage(ctx, client, imageName, doctorDev)
	if err != nil {
		return err
	}

	if doctorJSON {
		return outputJSON(report)
	}

	outputTable(report)
	return nil
}

func checkImage(ctx context.Context, client *dockeradapter.Client, image string, dev bool) (*DoctorReport, error) {
	exists, err := client.ImageExists(ctx, image)
	if err != nil {
		return nil, fmt.Errorf("checking image: %w", err)
	}
	if !exists {
		return nil, fmt.Errorf("image not found: %s", image)
	}

	imageInfo, err := client.GetImageInfo(ctx, image)
	if err != nil {
		return nil, fmt.Errorf("getting image info: %w", err)
	}

	containerID, err := createTempContainer(ctx, client, image)
	if err != nil {
		return nil, err
	}
	defer cleanupContainer(ctx, client, containerID)

	tools := getAllTools(dev)
	results := checkAllTools(ctx, client, containerID, tools)

	return buildReport(image, imageInfo.ID, results), nil
}

func createTempContainer(ctx context.Context, client *dockeradapter.Client, image string) (string, error) {
	cfg := dockeradapter.ContainerConfig{
		Name:       fmt.Sprintf("kdo-doctor-%d", time.Now().Unix()),
		Image:      image,
		Entrypoint: []string{}, // Disable image entrypoint
		Cmd:        []string{"sleep", "infinity"},
	}

	containerID, err := client.CreateContainer(ctx, cfg)
	if err != nil {
		return "", fmt.Errorf("creating temp container: %w", err)
	}

	if err := client.StartContainer(ctx, containerID); err != nil {
		_ = client.RemoveContainer(ctx, containerID, true)
		return "", fmt.Errorf("starting temp container: %w", err)
	}

	return containerID, nil
}

func cleanupContainer(ctx context.Context, client *dockeradapter.Client, containerID string) {
	_ = client.StopContainer(ctx, containerID, 1)
	_ = client.RemoveContainer(ctx, containerID, true)
}

func checkAllTools(ctx context.Context, client *dockeradapter.Client, containerID string, tools []ToolDef) []ToolResult {
	results := make([]ToolResult, 0, len(tools))
	for _, tool := range tools {
		result := checkTool(ctx, client, containerID, tool)
		results = append(results, result)
	}
	return results
}

func checkTool(ctx context.Context, client *dockeradapter.Client, containerID string, tool ToolDef) ToolResult {
	result := ToolResult{
		Name:        tool.Name,
		DisplayName: tool.DisplayName,
		Category:    tool.Category,
	}

	output, err := runVersionCmd(ctx, client, containerID, tool.VersionCmd)
	if err != nil {
		result.Status = StatusMissing
		result.Version = "-"
		return result
	}

	version := parseVersion(output, tool.VersionRegex)
	if version == "" {
		result.Status = StatusUnknown
		result.Version = "-"
		return result
	}

	result.Status = StatusOK
	result.Version = version
	return result
}

func runVersionCmd(ctx context.Context, client *dockeradapter.Client, containerID string, cmd []string) (string, error) {
	var stdout, stderr bytes.Buffer
	opts := dockeradapter.RunOptions{
		Stdout: &stdout,
		Stderr: &stderr,
	}

	err := client.RunCommand(ctx, containerID, cmd, opts)
	if err != nil {
		return "", err
	}

	return stdout.String() + stderr.String(), nil
}

func buildReport(image, imageID string, results []ToolResult) *DoctorReport {
	summary := calculateSummary(results)
	status := "healthy"
	if summary.Missing > 0 || summary.Unknown > 0 {
		status = "degraded"
	}

	return &DoctorReport{
		Image:     image,
		ImageID:   imageID,
		CheckedAt: time.Now().UTC().Format(time.RFC3339),
		Status:    status,
		Tools:     results,
		Summary:   summary,
	}
}

func calculateSummary(results []ToolResult) Summary {
	var s Summary
	s.Total = len(results)
	for _, r := range results {
		switch r.Status {
		case StatusOK:
			s.OK++
		case StatusMissing:
			s.Missing++
		case StatusUnknown:
			s.Unknown++
		}
	}
	return s
}

func outputJSON(report *DoctorReport) error {
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding JSON: %w", err)
	}
	_, _ = fmt.Fprintln(os.Stdout, string(data))
	return nil
}

func outputTable(report *DoctorReport) {
	printHeader(report.Image)
	printToolsByCategory(report.Tools, CategoryPrimary, "Primary Tools")
	printToolsByCategory(report.Tools, CategorySecondary, "Secondary Tools")
	printToolsByCategory(report.Tools, CategoryDev, "Dev Tools")
	printSummary(report.Summary)
}

func printHeader(image string) {
	header := ui.InfoBox.Render(fmt.Sprintf("  KDO Doctor - Image Health Check\n  Image: %s", image))
	_, _ = fmt.Fprintln(os.Stdout, header)
	_, _ = fmt.Fprintln(os.Stdout)
}

func printToolsByCategory(results []ToolResult, category ToolCategory, title string) {
	filtered := filterByCategory(results, category)
	if len(filtered) == 0 {
		return
	}

	_, _ = fmt.Fprintln(os.Stdout, ui.SubheaderStyle.Render(title))
	table := ui.NewTable("Tool", "Version", "Status")
	for _, r := range filtered {
		table.AddRow(r.DisplayName, r.Version, renderStatus(r.Status))
	}
	_, _ = fmt.Fprintln(os.Stdout, table.Render())
	_, _ = fmt.Fprintln(os.Stdout)
}

func filterByCategory(results []ToolResult, category ToolCategory) []ToolResult {
	var filtered []ToolResult
	for _, r := range results {
		if r.Category == category {
			filtered = append(filtered, r)
		}
	}
	return filtered
}

func renderStatus(status ToolStatus) string {
	switch status {
	case StatusOK:
		return ui.StyleSuccess.Render(ui.IconSuccess + " OK")
	case StatusMissing:
		return ui.StyleError.Render(ui.IconError + " Not found")
	case StatusUnknown:
		return ui.StyleWarning.Render(ui.IconWarning + " Version unknown")
	default:
		return string(status)
	}
}

func printSummary(s Summary) {
	var msg string
	if s.Missing == 0 && s.Unknown == 0 {
		msg = fmt.Sprintf("Summary: All %d tools detected %s", s.Total, ui.IconSuccess)
		_, _ = fmt.Fprintln(os.Stdout, ui.StyleSuccess.Render(msg))
	} else {
		msg = fmt.Sprintf("Summary: %d/%d OK, %d missing, %d unknown %s",
			s.OK, s.Total, s.Missing, s.Unknown, ui.IconError)
		_, _ = fmt.Fprintln(os.Stdout, ui.StyleError.Render(msg))
	}
}
