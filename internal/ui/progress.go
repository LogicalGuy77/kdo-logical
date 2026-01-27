package ui

import (
	"fmt"

	dockeradapter "github.com/actualyze-ai/kdo/internal/adapters/docker"
)

// RenderPullProgress renders a single image pull progress line.
func RenderPullProgress(progress dockeradapter.PullProgress) string {
	if progress.ID == "" {
		return progress.Status
	}

	if progress.ProgressDetail.Total > 0 {
		percent := float64(progress.ProgressDetail.Current) / float64(progress.ProgressDetail.Total) * 100
		return fmt.Sprintf("%s %s %.1f%%", progress.ID, progress.Status, percent)
	}

	if progress.Progress != "" {
		return fmt.Sprintf("%s %s %s", progress.ID, progress.Status, progress.Progress)
	}

	return fmt.Sprintf("%s %s", progress.ID, progress.Status)
}
