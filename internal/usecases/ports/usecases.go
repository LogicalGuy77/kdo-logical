// Package ports defines interfaces for external dependencies.
// Port interfaces use only domain types from the entities package,
// ensuring the use cases layer remains independent of infrastructure concerns.
package ports

import (
	"context"

	"github.com/actualyze-ai/kdo/internal/entities"
)

// ContainerStartInput holds parameters for starting a container.
type ContainerStartInput struct {
	Name     string
	Image    string
	Mode     entities.ContainerMode
	Detached bool
	WorkDir  string
	EnvVars  map[string]string
	Mounts   []entities.MountMapping
	Ports    []entities.PortMapping
	User     string
	UID      int
	GID      int
}

// ContainerStartOutput holds the result of starting a container.
type ContainerStartOutput struct {
	ContainerID string
	IsNew       bool
	Container   *entities.Container
}

// ContainerStartUseCase defines the interface for starting containers.
type ContainerStartUseCase interface {
	// Execute starts or reuses a container based on the input parameters.
	Execute(ctx context.Context, input ContainerStartInput) (*ContainerStartOutput, error)
}

// ContainerStopInput holds parameters for stopping a container.
type ContainerStopInput struct {
	ID      string
	Timeout int
	Force   bool
}

// ContainerStopOutput holds the result of stopping a container.
type ContainerStopOutput struct {
	Stopped   bool
	Container *entities.Container
}

// ContainerStopUseCase defines the interface for stopping containers.
type ContainerStopUseCase interface {
	// Execute stops a container based on the input parameters.
	Execute(ctx context.Context, input ContainerStopInput) (*ContainerStopOutput, error)
}

// ContainerListInput holds parameters for listing containers.
type ContainerListInput struct {
	All bool
}

// ContainerListOutput holds the result of listing containers.
type ContainerListOutput struct {
	Containers []entities.Container
}

// ContainerListUseCase defines the interface for listing containers.
type ContainerListUseCase interface {
	// Execute lists containers based on the input parameters.
	Execute(ctx context.Context, input ContainerListInput) (*ContainerListOutput, error)
}

// LessonAddInput holds parameters for adding a lesson.
type LessonAddInput struct {
	Title     string
	Symptom   string
	RootCause string
	Fix       []string
	Files     []string
}

// LessonAddOutput holds the result of adding a lesson.
type LessonAddOutput struct {
	Lesson *entities.Lesson
}

// LessonAddUseCase defines the interface for adding lessons.
type LessonAddUseCase interface {
	// Execute adds a lesson to storage after validation.
	Execute(input LessonAddInput) (*LessonAddOutput, error)
}

// LessonListInput holds parameters for listing lessons.
type LessonListInput struct {
	Query string
}

// LessonListOutput holds the result of listing lessons.
type LessonListOutput struct {
	Lessons []entities.Lesson
}

// LessonListUseCase defines the interface for listing lessons.
type LessonListUseCase interface {
	// Execute lists lessons from storage based on the input parameters.
	Execute(input LessonListInput) (*LessonListOutput, error)
}

// LessonRemoveInput holds parameters for removing a lesson.
type LessonRemoveInput struct {
	Title string
}

// LessonRemoveOutput holds the result of removing a lesson.
type LessonRemoveOutput struct {
	Title   string
	Removed bool
}

// LessonRemoveUseCase defines the interface for removing lessons.
type LessonRemoveUseCase interface {
	// Execute removes a lesson from storage by title.
	Execute(input LessonRemoveInput) (*LessonRemoveOutput, error)
}

// LessonStatsInput holds parameters for getting lesson statistics.
type LessonStatsInput struct{}

// LessonStatsOutput holds the result of getting lesson statistics.
type LessonStatsOutput struct {
	LessonCount      int
	MaxLessons       int
	TotalWordCount   int
	FileSizeBytes    int64
	MaxFileSizeBytes int64
	RemainingSlots   int
	RemainingBytes   int64
}

// LessonStatsUseCase defines the interface for getting lesson statistics.
type LessonStatsUseCase interface {
	// Execute retrieves lesson storage statistics.
	Execute(input LessonStatsInput) (*LessonStatsOutput, error)
}

// SessionRememberInput holds parameters for remembering an issue.
type SessionRememberInput struct {
	SessionID string
	RepoKey   string
	Title     string
	Symptom   string
	RootCause string
	Fix       []string
	Files     []string
}

// SessionRememberOutput holds the result of remembering an issue.
type SessionRememberOutput struct {
	Issue   *entities.Issue
	Session *entities.Session
}

// SessionRememberUseCase defines the interface for remembering issues.
type SessionRememberUseCase interface {
	// Execute stores an issue in session memory after validation.
	Execute(input SessionRememberInput) (*SessionRememberOutput, error)
}

// SessionPromoteInput holds parameters for promoting an issue to a lesson.
type SessionPromoteInput struct {
	SessionID string
	RepoKey   string
	Title     string
}

// SessionPromoteOutput holds the result of promoting an issue.
type SessionPromoteOutput struct {
	Lesson  *entities.Lesson
	Session *entities.Session
}

// SessionPromoteUseCase defines the interface for promoting issues to lessons.
type SessionPromoteUseCase interface {
	// Execute promotes an issue from session memory to a permanent lesson.
	Execute(input SessionPromoteInput) (*SessionPromoteOutput, error)
}
