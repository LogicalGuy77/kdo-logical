// Package mcp provides the Model Context Protocol server implementation.
package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	mcplib "github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/actualyze-ai/kdo/internal/adapters/storage"
	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/memory"
)

// MemoryHandlers provides MCP tool handlers for operational memory.
// It wires the MCP protocol to the underlying storage adapters and use cases.
type MemoryHandlers struct {
	sessionStorage *storage.FileSessionStorage
	lessonStorage  *storage.FileLessonStorage
	detectUseCase  *memory.DetectUseCase
}

// NewMemoryHandlers creates a new MemoryHandlers instance.
// worktreePath is the path to the repository root.
// sessionID is the unique identifier for the current session.
func NewMemoryHandlers(worktreePath, sessionID string) *MemoryHandlers {
	sessionStorage := storage.NewFileSessionStorage(worktreePath, sessionID)
	lessonStorage := storage.NewFileLessonStorage(worktreePath)
	detectUseCase := memory.NewDetectUseCase(sessionStorage, lessonStorage)

	return &MemoryHandlers{
		sessionStorage: sessionStorage,
		lessonStorage:  lessonStorage,
		detectUseCase:  detectUseCase,
	}
}

// RegisterMemoryTools adds all memory tools to the MCP server.
func RegisterMemoryTools(srv *server.MCPServer, handlers *MemoryHandlers) {
	definitions := GetMemoryToolDefinitions()

	for _, def := range definitions {
		tool := createMemoryTool(def)
		handler := handlers.createHandler(def.Name)
		srv.AddTool(tool, handler)
	}
}

// createMemoryTool creates an MCP tool from a memory tool definition.
func createMemoryTool(def ToolDefinition) mcplib.Tool {
	opts := []mcplib.ToolOption{
		mcplib.WithDescription(def.Description),
	}

	for _, param := range def.Parameters {
		opts = append(opts, createMemoryParameterOption(param))
	}

	return mcplib.NewTool(def.Name, opts...)
}

// createMemoryParameterOption creates an MCP parameter option from a parameter definition.
func createMemoryParameterOption(param ParameterDef) mcplib.ToolOption {
	var opts []mcplib.PropertyOption

	opts = append(opts, mcplib.Description(param.Description))

	if param.Required {
		opts = append(opts, mcplib.Required())
	}

	switch param.Type {
	case "string":
		return mcplib.WithString(param.Name, opts...)
	case "boolean":
		return mcplib.WithBoolean(param.Name, opts...)
	case "array":
		return mcplib.WithArray(param.Name, opts...)
	default:
		return mcplib.WithString(param.Name, opts...)
	}
}

// createHandler returns the appropriate handler for the given tool name.
func (h *MemoryHandlers) createHandler(toolName string) server.ToolHandlerFunc {
	switch toolName {
	case "remember_issue":
		return h.HandleRememberIssue
	case "list_issues":
		return h.HandleListIssues
	case "forget_issue":
		return h.HandleForgetIssue
	case "detect_issues":
		return h.HandleDetectIssues
	case "add_lesson":
		return h.HandleAddLesson
	case "promote_lesson":
		return h.HandlePromoteLesson
	case "list_lessons":
		return h.HandleListLessons
	case "remove_lesson":
		return h.HandleRemoveLesson
	case "check_lessons":
		return h.HandleCheckLessons
	default:
		return h.handleUnknownTool
	}
}

// handleUnknownTool returns an error for unknown tool names.
func (h *MemoryHandlers) handleUnknownTool(
	_ context.Context,
	request mcplib.CallToolRequest,
) (*mcplib.CallToolResult, error) {
	return mcplib.NewToolResultError(fmt.Sprintf("unknown tool: %s", request.Params.Name)), nil
}

// parseIssueFromRequest extracts issue fields from an MCP request.
func parseIssueFromRequest(request mcplib.CallToolRequest) (entities.Issue, error) {
	title, err := extractString(request, "title")
	if err != nil {
		return entities.Issue{}, err
	}

	symptom, err := extractString(request, "symptom")
	if err != nil {
		return entities.Issue{}, err
	}

	rootCause, err := extractString(request, "rootCause")
	if err != nil {
		return entities.Issue{}, err
	}

	fixSteps, err := extractStringArray(request, "fixSteps")
	if err != nil {
		return entities.Issue{}, err
	}

	files, _ := extractStringArray(request, "files")
	commands, _ := extractStringArray(request, "commands")

	return entities.Issue{
		Title:     title,
		Symptom:   symptom,
		RootCause: rootCause,
		FixSteps:  fixSteps,
		Files:     files,
		Commands:  commands,
	}, nil
}

// HandleRememberIssue stores an operational issue in session memory.
func (h *MemoryHandlers) HandleRememberIssue(
	_ context.Context,
	request mcplib.CallToolRequest,
) (*mcplib.CallToolResult, error) {
	issue, err := parseIssueFromRequest(request)
	if err != nil {
		return mcplib.NewToolResultError(err.Error()), nil
	}

	session, err := h.sessionStorage.Load()
	if err != nil {
		return mcplib.NewToolResultError(err.Error()), nil
	}

	if err := session.AddIssue(issue); err != nil {
		return mcplib.NewToolResultError(err.Error()), nil
	}

	if err := h.sessionStorage.Save(session); err != nil {
		return mcplib.NewToolResultError(err.Error()), nil
	}

	return mcplib.NewToolResultText(fmt.Sprintf("Issue %q remembered successfully", issue.Title)), nil
}

// HandleListIssues returns all issues in the current session.
func (h *MemoryHandlers) HandleListIssues(
	_ context.Context,
	_ mcplib.CallToolRequest,
) (*mcplib.CallToolResult, error) {
	session, err := h.sessionStorage.Load()
	if err != nil {
		return mcplib.NewToolResultError(err.Error()), nil
	}

	result := listIssuesResult{
		Count:  len(session.Issues),
		Issues: session.Issues,
	}

	jsonBytes, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcplib.NewToolResultError(fmt.Sprintf("failed to format result: %v", err)), nil
	}

	return mcplib.NewToolResultText(string(jsonBytes)), nil
}

// listIssuesResult is the JSON response for list_issues.
type listIssuesResult struct {
	Count  int              `json:"count"`
	Issues []entities.Issue `json:"issues"`
}

// HandleForgetIssue removes an issue from session memory.
func (h *MemoryHandlers) HandleForgetIssue(
	_ context.Context,
	request mcplib.CallToolRequest,
) (*mcplib.CallToolResult, error) {
	title, err := extractString(request, "title")
	if err != nil {
		return mcplib.NewToolResultError(err.Error()), nil
	}

	session, err := h.sessionStorage.Load()
	if err != nil {
		return mcplib.NewToolResultError(err.Error()), nil
	}

	if err := session.RemoveIssue(title); err != nil {
		return mcplib.NewToolResultError(err.Error()), nil
	}

	if err := h.sessionStorage.Save(session); err != nil {
		return mcplib.NewToolResultError(err.Error()), nil
	}

	return mcplib.NewToolResultText(fmt.Sprintf("Issue %q forgotten successfully", title)), nil
}

// HandleDetectIssues searches for matching issues in session and repo.
func (h *MemoryHandlers) HandleDetectIssues(
	ctx context.Context,
	request mcplib.CallToolRequest,
) (*mcplib.CallToolResult, error) {
	query, err := extractString(request, "query")
	if err != nil {
		return mcplib.NewToolResultError(err.Error()), nil
	}

	output, err := h.detectUseCase.Execute(ctx, memory.DetectInput{Query: query})
	if err != nil {
		return mcplib.NewToolResultError(err.Error()), nil
	}

	response := detectIssuesResult{
		Query:   query,
		Count:   len(output.Results),
		Results: output.Results,
	}

	jsonBytes, err := json.MarshalIndent(response, "", "  ")
	if err != nil {
		return mcplib.NewToolResultError(fmt.Sprintf("failed to format result: %v", err)), nil
	}

	return mcplib.NewToolResultText(string(jsonBytes)), nil
}

// detectIssuesResult is the JSON response for detect_issues.
type detectIssuesResult struct {
	Query   string                `json:"query"`
	Count   int                   `json:"count"`
	Results []memory.DetectResult `json:"results"`
}

// HandleAddLesson adds a lesson directly to repo lessons.
func (h *MemoryHandlers) HandleAddLesson(
	_ context.Context,
	request mcplib.CallToolRequest,
) (*mcplib.CallToolResult, error) {
	title, err := extractString(request, "title")
	if err != nil {
		return mcplib.NewToolResultError(err.Error()), nil
	}

	symptom, err := extractString(request, "symptom")
	if err != nil {
		return mcplib.NewToolResultError(err.Error()), nil
	}

	rootCause, err := extractString(request, "rootCause")
	if err != nil {
		return mcplib.NewToolResultError(err.Error()), nil
	}

	fix, err := extractStringArray(request, "fix")
	if err != nil {
		return mcplib.NewToolResultError(err.Error()), nil
	}

	files, _ := extractStringArray(request, "files")

	lesson := entities.Lesson{
		Title:     title,
		Symptom:   symptom,
		RootCause: rootCause,
		Fix:       fix,
		Files:     files,
	}

	if err := h.lessonStorage.Add(lesson); err != nil {
		return mcplib.NewToolResultError(err.Error()), nil
	}

	return mcplib.NewToolResultText(fmt.Sprintf("Lesson %q added successfully", title)), nil
}

// HandlePromoteLesson promotes a session issue to repo lessons.
func (h *MemoryHandlers) HandlePromoteLesson(
	_ context.Context,
	request mcplib.CallToolRequest,
) (*mcplib.CallToolResult, error) {
	title, err := extractString(request, "title")
	if err != nil {
		return mcplib.NewToolResultError(err.Error()), nil
	}

	removeFromSession := extractBool(request, "removeFromSession")

	session, err := h.sessionStorage.Load()
	if err != nil {
		return mcplib.NewToolResultError(err.Error()), nil
	}

	issue, _ := session.FindIssue(title)
	if issue == nil {
		return mcplib.NewToolResultError(fmt.Sprintf("issue %q not found", title)), nil
	}

	lesson := issue.ToLesson()
	if err := h.lessonStorage.Add(lesson); err != nil {
		return mcplib.NewToolResultError(err.Error()), nil
	}

	if removeFromSession {
		if err := session.RemoveIssue(title); err != nil {
			return mcplib.NewToolResultError(err.Error()), nil
		}
		if err := h.sessionStorage.Save(session); err != nil {
			return mcplib.NewToolResultError(err.Error()), nil
		}
	}

	msg := fmt.Sprintf("Issue %q promoted to repo lessons", title)
	if removeFromSession {
		msg += " and removed from session"
	}

	return mcplib.NewToolResultText(msg), nil
}

// HandleListLessons returns all lessons from the repo.
func (h *MemoryHandlers) HandleListLessons(
	_ context.Context,
	_ mcplib.CallToolRequest,
) (*mcplib.CallToolResult, error) {
	lessons, err := h.lessonStorage.List()
	if err != nil {
		return mcplib.NewToolResultError(err.Error()), nil
	}

	result := listLessonsResult{
		Count:   len(lessons),
		Lessons: lessons,
	}

	jsonBytes, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcplib.NewToolResultError(fmt.Sprintf("failed to format result: %v", err)), nil
	}

	return mcplib.NewToolResultText(string(jsonBytes)), nil
}

// listLessonsResult is the JSON response for list_lessons.
type listLessonsResult struct {
	Count   int               `json:"count"`
	Lessons []entities.Lesson `json:"lessons"`
}

// HandleRemoveLesson removes a lesson from repo lessons.
func (h *MemoryHandlers) HandleRemoveLesson(
	_ context.Context,
	request mcplib.CallToolRequest,
) (*mcplib.CallToolResult, error) {
	title, err := extractString(request, "title")
	if err != nil {
		return mcplib.NewToolResultError(err.Error()), nil
	}

	if err := h.lessonStorage.Remove(title); err != nil {
		return mcplib.NewToolResultError(err.Error()), nil
	}

	return mcplib.NewToolResultText(fmt.Sprintf("Lesson %q removed successfully", title)), nil
}

// HandleCheckLessons validates lessons file and returns statistics.
func (h *MemoryHandlers) HandleCheckLessons(
	_ context.Context,
	_ mcplib.CallToolRequest,
) (*mcplib.CallToolResult, error) {
	stats, err := h.lessonStorage.Stats()
	if err != nil {
		return mcplib.NewToolResultError(err.Error()), nil
	}

	result := checkLessonsResult{
		Count:          stats.LessonCount,
		TotalSize:      int(stats.FileSizeBytes),
		RemainingSlots: stats.MaxLessons - stats.LessonCount,
		RemainingBytes: int(stats.MaxFileSizeBytes - stats.FileSizeBytes),
		MaxLessons:     entities.MaxRepoLessons,
		MaxFileSize:    entities.MaxLessonsFileSize,
	}

	jsonBytes, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcplib.NewToolResultError(fmt.Sprintf("failed to format result: %v", err)), nil
	}

	return mcplib.NewToolResultText(string(jsonBytes)), nil
}

// checkLessonsResult is the JSON response for check_lessons.
type checkLessonsResult struct {
	Count          int `json:"count"`
	TotalSize      int `json:"totalSize"`
	RemainingSlots int `json:"remainingSlots"`
	RemainingBytes int `json:"remainingBytes"`
	MaxLessons     int `json:"maxLessons"`
	MaxFileSize    int `json:"maxFileSize"`
}

// extractString extracts a required string parameter from the request.
func extractString(request mcplib.CallToolRequest, name string) (string, error) {
	str, err := request.RequireString(name)
	if err != nil {
		return "", fmt.Errorf("missing required parameter: %s", name)
	}

	if str == "" {
		return "", fmt.Errorf("parameter %s cannot be empty", name)
	}

	return str, nil
}

// extractStringArray extracts an array parameter from the request.
// Returns nil if the parameter is not present or empty.
func extractStringArray(request mcplib.CallToolRequest, name string) ([]string, error) {
	result, err := request.RequireStringSlice(name)
	if err != nil {
		args := request.GetArguments()
		if args == nil {
			return nil, nil
		}

		if _, ok := args[name]; !ok {
			return nil, nil
		}

		return nil, fmt.Errorf("parameter %s must be an array of strings", name)
	}

	return result, nil
}

// extractBool extracts an optional boolean parameter from the request.
// Returns false if the parameter is not present.
func extractBool(request mcplib.CallToolRequest, name string) bool {
	return request.GetBool(name, false)
}
