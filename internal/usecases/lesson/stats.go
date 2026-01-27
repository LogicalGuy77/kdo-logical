// Package lesson provides use cases for lesson management.
// Use cases orchestrate domain entities and port interfaces to implement
// application-specific business logic, following CLEAN architecture principles.
package lesson

import (
	"fmt"

	"github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// StatsInput is an alias for ports.LessonStatsInput for backward compatibility.
type StatsInput = ports.LessonStatsInput

// StatsOutput is an alias for ports.LessonStatsOutput for backward compatibility.
type StatsOutput = ports.LessonStatsOutput

// StatsUseCase handles retrieving lesson storage statistics.
// It provides information about storage capacity and usage.
type StatsUseCase struct {
	storage ports.LessonStorage
}

// NewStatsUseCase creates a new StatsUseCase with the given dependencies.
// The storage handles lesson persistence operations.
func NewStatsUseCase(storage ports.LessonStorage) *StatsUseCase {
	return &StatsUseCase{storage: storage}
}

// Execute retrieves lesson storage statistics.
// The method follows these steps:
// 1. Get storage statistics from the storage port
// 2. Calculate remaining capacity
// 3. Return the statistics
//
// Returns StatsOutput with the statistics, or an error if storage fails.
func (uc *StatsUseCase) Execute(_ StatsInput) (*StatsOutput, error) {
	stats, err := uc.fetchStats()
	if err != nil {
		return nil, err
	}

	return uc.buildOutput(stats), nil
}

// fetchStats retrieves statistics from storage.
func (uc *StatsUseCase) fetchStats() (*ports.StorageStats, error) {
	stats, err := uc.storage.Stats()
	if err != nil {
		return nil, fmt.Errorf("getting storage stats: %w", err)
	}

	return &stats, nil
}

// buildOutput converts storage stats to use case output.
func (uc *StatsUseCase) buildOutput(stats *ports.StorageStats) *StatsOutput {
	remainingSlots := stats.MaxLessons - stats.LessonCount
	if remainingSlots < 0 {
		remainingSlots = 0
	}

	remainingBytes := stats.MaxFileSizeBytes - stats.FileSizeBytes
	if remainingBytes < 0 {
		remainingBytes = 0
	}

	return &StatsOutput{
		LessonCount:      stats.LessonCount,
		MaxLessons:       stats.MaxLessons,
		TotalWordCount:   stats.TotalWordCount,
		FileSizeBytes:    stats.FileSizeBytes,
		MaxFileSizeBytes: stats.MaxFileSizeBytes,
		RemainingSlots:   remainingSlots,
		RemainingBytes:   remainingBytes,
	}
}
