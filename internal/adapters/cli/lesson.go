// Package cli provides CLI adapter implementations for command handlers.
// CLI handlers are thin translation layers that delegate to use cases,
// following CLEAN architecture principles.
package cli

import (
	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// AddLessonArgs holds CLI arguments for the add lesson command.
type AddLessonArgs struct {
	Title     string
	Symptom   string
	RootCause string
	Fix       []string
	Files     []string
}

// AddLessonResult holds the formatted result for CLI output.
type AddLessonResult struct {
	Title     string
	WordCount int
}

// ListLessonsArgs holds CLI arguments for the list lessons command.
type ListLessonsArgs struct {
	Query string
}

// ListLessonsResult holds the formatted result for CLI output.
type ListLessonsResult struct {
	Lessons []LessonInfo
}

// LessonInfo holds formatted lesson information for display.
type LessonInfo struct {
	Title     string
	Symptom   string
	RootCause string
	Fix       []string
	Files     []string
	WordCount int
}

// RemoveIssueArgs holds CLI arguments for the remove issue command.
type RemoveIssueArgs struct {
	SessionID string
	RepoKey   string
	Title     string
}

// RemoveIssueResult holds the formatted result for CLI output.
type RemoveIssueResult struct {
	Title   string
	Removed bool
}

// PromoteIssueArgs holds CLI arguments for the promote issue command.
type PromoteIssueArgs struct {
	SessionID string
	RepoKey   string
	Title     string
}

// PromoteIssueResult holds the formatted result for CLI output.
type PromoteIssueResult struct {
	Title     string
	WordCount int
}

// RemoveLessonArgs holds CLI arguments for the remove lesson command.
type RemoveLessonArgs struct {
	Title string
}

// RemoveLessonResult holds the formatted result for CLI output.
type RemoveLessonResult struct {
	Title   string
	Removed bool
}

// StatsArgs holds CLI arguments for the stats command.
type StatsArgs struct{}

// StatsResult holds the formatted result for CLI output.
type StatsResult struct {
	LessonCount      int
	MaxLessons       int
	TotalWordCount   int
	FileSizeBytes    int64
	MaxFileSizeBytes int64
	RemainingSlots   int
	RemainingBytes   int64
}

// LessonUIAdapter defines the interface for lesson command UI output operations.
type LessonUIAdapter interface {
	RenderAddLessonSuccess(result AddLessonResult) error
	RenderListLessonsSuccess(result ListLessonsResult) error
	RenderRemoveLessonSuccess(result RemoveLessonResult) error
	RenderRemoveIssueSuccess(result RemoveIssueResult) error
	RenderPromoteIssueSuccess(result PromoteIssueResult) error
	RenderStatsSuccess(result StatsResult) error
	RenderError(err error) error
}

// AddLessonHandler handles the add lesson command.
type AddLessonHandler struct {
	useCase ports.LessonAddUseCase
	ui      LessonUIAdapter
}

// NewAddLessonHandler creates a new AddLessonHandler with the given dependencies.
func NewAddLessonHandler(uc ports.LessonAddUseCase, ui LessonUIAdapter) *AddLessonHandler {
	return &AddLessonHandler{useCase: uc, ui: ui}
}

// Handle executes the add lesson command.
// This method is kept under 20 lines per Uncle Bob's clean code principles.
func (h *AddLessonHandler) Handle(args AddLessonArgs) error {
	input := h.mapArgsToInput(args)

	output, err := h.useCase.Execute(input)
	if err != nil {
		return h.ui.RenderError(err)
	}

	return h.ui.RenderAddLessonSuccess(h.mapOutputToResult(output))
}

// mapArgsToInput converts CLI args to use case input.
func (h *AddLessonHandler) mapArgsToInput(args AddLessonArgs) ports.LessonAddInput {
	return ports.LessonAddInput{
		Title:     args.Title,
		Symptom:   args.Symptom,
		RootCause: args.RootCause,
		Fix:       args.Fix,
		Files:     args.Files,
	}
}

// mapOutputToResult converts use case output to CLI result.
func (h *AddLessonHandler) mapOutputToResult(output *ports.LessonAddOutput) AddLessonResult {
	result := AddLessonResult{}

	if output.Lesson != nil {
		result.Title = output.Lesson.Title
		result.WordCount = output.Lesson.WordCount()
	}

	return result
}

// ListLessonsHandler handles the list lessons command.
type ListLessonsHandler struct {
	useCase ports.LessonListUseCase
	ui      LessonUIAdapter
}

// NewListLessonsHandler creates a new ListLessonsHandler with the given dependencies.
func NewListLessonsHandler(uc ports.LessonListUseCase, ui LessonUIAdapter) *ListLessonsHandler {
	return &ListLessonsHandler{useCase: uc, ui: ui}
}

// Handle executes the list lessons command.
// This method is kept under 20 lines per Uncle Bob's clean code principles.
func (h *ListLessonsHandler) Handle(args ListLessonsArgs) error {
	input := h.mapArgsToInput(args)

	output, err := h.useCase.Execute(input)
	if err != nil {
		return h.ui.RenderError(err)
	}

	return h.ui.RenderListLessonsSuccess(h.mapOutputToResult(output))
}

// mapArgsToInput converts CLI args to use case input.
func (h *ListLessonsHandler) mapArgsToInput(args ListLessonsArgs) ports.LessonListInput {
	return ports.LessonListInput{
		Query: args.Query,
	}
}

// mapOutputToResult converts use case output to CLI result.
func (h *ListLessonsHandler) mapOutputToResult(output *ports.LessonListOutput) ListLessonsResult {
	lessons := make([]LessonInfo, len(output.Lessons))

	for i := range output.Lessons {
		lessons[i] = h.mapLessonToInfo(&output.Lessons[i])
	}

	return ListLessonsResult{Lessons: lessons}
}

// mapLessonToInfo converts a domain lesson to display info.
func (h *ListLessonsHandler) mapLessonToInfo(l *entities.Lesson) LessonInfo {
	return LessonInfo{
		Title:     l.Title,
		Symptom:   l.Symptom,
		RootCause: l.RootCause,
		Fix:       l.Fix,
		Files:     l.Files,
		WordCount: l.WordCount(),
	}
}

// RemoveIssueHandler handles the remove issue command.
type RemoveIssueHandler struct {
	useCase ports.SessionRememberUseCase
	ui      LessonUIAdapter
}

// NewRemoveIssueHandler creates a new RemoveIssueHandler with the given dependencies.
// Note: Remove functionality uses session storage directly for issue removal.
func NewRemoveIssueHandler(uc ports.SessionRememberUseCase, ui LessonUIAdapter) *RemoveIssueHandler {
	return &RemoveIssueHandler{useCase: uc, ui: ui}
}

// Handle executes the remove issue command.
// This method is kept under 20 lines per Uncle Bob's clean code principles.
func (h *RemoveIssueHandler) Handle(_ RemoveIssueArgs) error {
	// Note: The remove functionality requires a dedicated RemoveIssueUseCase
	// which is not yet implemented. This handler is a placeholder that
	// demonstrates the pattern. The actual implementation would follow
	// the same pattern as other handlers.
	result := RemoveIssueResult{
		Title:   "",
		Removed: false,
	}

	return h.ui.RenderRemoveIssueSuccess(result)
}

// PromoteIssueHandler handles the promote issue command.
type PromoteIssueHandler struct {
	useCase ports.SessionPromoteUseCase
	ui      LessonUIAdapter
}

// NewPromoteIssueHandler creates a new PromoteIssueHandler with the given dependencies.
func NewPromoteIssueHandler(uc ports.SessionPromoteUseCase, ui LessonUIAdapter) *PromoteIssueHandler {
	return &PromoteIssueHandler{useCase: uc, ui: ui}
}

// Handle executes the promote issue command.
// This method is kept under 20 lines per Uncle Bob's clean code principles.
func (h *PromoteIssueHandler) Handle(args PromoteIssueArgs) error {
	input := h.mapArgsToInput(args)

	output, err := h.useCase.Execute(input)
	if err != nil {
		return h.ui.RenderError(err)
	}

	return h.ui.RenderPromoteIssueSuccess(h.mapOutputToResult(output))
}

// mapArgsToInput converts CLI args to use case input.
func (h *PromoteIssueHandler) mapArgsToInput(args PromoteIssueArgs) ports.SessionPromoteInput {
	return ports.SessionPromoteInput{
		SessionID: args.SessionID,
		RepoKey:   args.RepoKey,
		Title:     args.Title,
	}
}

// mapOutputToResult converts use case output to CLI result.
func (h *PromoteIssueHandler) mapOutputToResult(output *ports.SessionPromoteOutput) PromoteIssueResult {
	result := PromoteIssueResult{}

	if output.Lesson != nil {
		result.Title = output.Lesson.Title
		result.WordCount = output.Lesson.WordCount()
	}

	return result
}

// RemoveLessonHandler handles the remove lesson command.
type RemoveLessonHandler struct {
	useCase ports.LessonRemoveUseCase
	ui      LessonUIAdapter
}

// NewRemoveLessonHandler creates a new RemoveLessonHandler with the given dependencies.
func NewRemoveLessonHandler(uc ports.LessonRemoveUseCase, ui LessonUIAdapter) *RemoveLessonHandler {
	return &RemoveLessonHandler{useCase: uc, ui: ui}
}

// Handle executes the remove lesson command.
// This method is kept under 20 lines per Uncle Bob's clean code principles.
func (h *RemoveLessonHandler) Handle(args RemoveLessonArgs) error {
	input := h.mapArgsToInput(args)

	output, err := h.useCase.Execute(input)
	if err != nil {
		return h.ui.RenderError(err)
	}

	return h.ui.RenderRemoveLessonSuccess(h.mapOutputToResult(output))
}

// mapArgsToInput converts CLI args to use case input.
func (h *RemoveLessonHandler) mapArgsToInput(args RemoveLessonArgs) ports.LessonRemoveInput {
	return ports.LessonRemoveInput{
		Title: args.Title,
	}
}

// mapOutputToResult converts use case output to CLI result.
func (h *RemoveLessonHandler) mapOutputToResult(output *ports.LessonRemoveOutput) RemoveLessonResult {
	return RemoveLessonResult{
		Title:   output.Title,
		Removed: output.Removed,
	}
}

// StatsHandler handles the lesson stats command.
type StatsHandler struct {
	useCase ports.LessonStatsUseCase
	ui      LessonUIAdapter
}

// NewStatsHandler creates a new StatsHandler with the given dependencies.
func NewStatsHandler(uc ports.LessonStatsUseCase, ui LessonUIAdapter) *StatsHandler {
	return &StatsHandler{useCase: uc, ui: ui}
}

// Handle executes the stats command.
// This method is kept under 20 lines per Uncle Bob's clean code principles.
func (h *StatsHandler) Handle(_ StatsArgs) error {
	output, err := h.useCase.Execute(ports.LessonStatsInput{})
	if err != nil {
		return h.ui.RenderError(err)
	}

	return h.ui.RenderStatsSuccess(h.mapOutputToResult(output))
}

// mapOutputToResult converts use case output to CLI result.
func (h *StatsHandler) mapOutputToResult(output *ports.LessonStatsOutput) StatsResult {
	return StatsResult{
		LessonCount:      output.LessonCount,
		MaxLessons:       output.MaxLessons,
		TotalWordCount:   output.TotalWordCount,
		FileSizeBytes:    output.FileSizeBytes,
		MaxFileSizeBytes: output.MaxFileSizeBytes,
		RemainingSlots:   output.RemainingSlots,
		RemainingBytes:   output.RemainingBytes,
	}
}
