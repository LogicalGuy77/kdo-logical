// Package mcp provides the Model Context Protocol server implementation.
package mcp

// GetMemoryToolDefinitions returns MCP tool definitions for operational memory.
// These tools enable AI agents to remember operational knowledge across sessions.
//
// Session-scoped tools (ephemeral):
//   - remember_issue: Store an issue in session memory
//   - list_issues: List all session issues
//   - forget_issue: Remove an issue from session
//   - detect_issues: Search for matching issues
//
// Repo-scoped tools (persistent):
//   - add_lesson: Add a lesson directly to repo
//   - promote_lesson: Promote session issue to repo
//   - list_lessons: List all repo lessons
//   - remove_lesson: Remove a lesson from repo
//   - check_lessons: Validate and return statistics
//
//nolint:funlen // This is a data definition function listing all 9 memory tools
func GetMemoryToolDefinitions() []ToolDefinition {
	return []ToolDefinition{
		// Session-scoped tools
		{
			Name:        "remember_issue",
			Description: "Store an operational issue in session memory",
			Parameters: []ParameterDef{
				{
					Name:        "title",
					Type:        "string",
					Description: "Short title for the issue (max 200 chars)",
					Required:    true,
				},
				{
					Name:        "symptom",
					Type:        "string",
					Description: "Observable symptom or error message (max 500 chars)",
					Required:    true,
				},
				{
					Name:        "rootCause",
					Type:        "string",
					Description: "Underlying cause of the issue (max 300 chars)",
					Required:    true,
				},
				{
					Name:        "fixSteps",
					Type:        "array",
					Description: "Steps to fix the issue (max 6 items, each max 200 chars)",
					Required:    true,
				},
				{
					Name:        "files",
					Type:        "array",
					Description: "Related file paths (max 10 items)",
					Required:    false,
				},
				{
					Name:        "commands",
					Type:        "array",
					Description: "Related commands (max 5 items, each max 200 chars)",
					Required:    false,
				},
			},
		},
		{
			Name:        "list_issues",
			Description: "List all issues in the current session",
		},
		{
			Name:        "forget_issue",
			Description: "Remove an issue from session memory",
			Parameters: []ParameterDef{
				{
					Name:        "title",
					Type:        "string",
					Description: "Title of the issue to remove",
					Required:    true,
				},
			},
		},
		{
			Name:        "detect_issues",
			Description: "Search for matching issues in session and repo",
			Parameters: []ParameterDef{
				{
					Name:        "query",
					Type:        "string",
					Description: "Search query to match against issues",
					Required:    true,
				},
			},
		},

		// Repo-scoped tools
		{
			Name:        "add_lesson",
			Description: "Add a lesson directly to repo lessons",
			Parameters: []ParameterDef{
				{
					Name:        "title",
					Type:        "string",
					Description: "Short title for the lesson (max 200 chars)",
					Required:    true,
				},
				{
					Name:        "symptom",
					Type:        "string",
					Description: "Observable symptom or error message (max 500 chars)",
					Required:    true,
				},
				{
					Name:        "rootCause",
					Type:        "string",
					Description: "Underlying cause of the issue (max 300 chars)",
					Required:    true,
				},
				{
					Name:        "fix",
					Type:        "array",
					Description: "Steps to fix the issue (max 6 items, each max 200 chars)",
					Required:    true,
				},
				{
					Name:        "files",
					Type:        "array",
					Description: "Related file paths (max 10 items)",
					Required:    false,
				},
			},
		},
		{
			Name:        "promote_lesson",
			Description: "Promote a session issue to repo lessons",
			Parameters: []ParameterDef{
				{
					Name:        "title",
					Type:        "string",
					Description: "Title of the session issue to promote",
					Required:    true,
				},
				{
					Name:        "removeFromSession",
					Type:        "boolean",
					Description: "Whether to remove the issue from session after promotion",
					Required:    false,
				},
			},
		},
		{
			Name:        "list_lessons",
			Description: "List all lessons from the repo",
		},
		{
			Name:        "remove_lesson",
			Description: "Remove a lesson from repo lessons",
			Parameters: []ParameterDef{
				{
					Name:        "title",
					Type:        "string",
					Description: "Title of the lesson to remove",
					Required:    true,
				},
			},
		},
		{
			Name:        "check_lessons",
			Description: "Validate lessons file and return statistics",
		},
	}
}
