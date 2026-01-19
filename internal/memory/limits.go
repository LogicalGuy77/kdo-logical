// Package memory provides operational memory storage for AI agents.
package memory

// Budget limits for session memory issues.
const (
	// MaxSessionIssues is the maximum number of issues in session memory.
	MaxSessionIssues = 15

	// MaxTitleLength is the maximum length of an issue title in characters.
	MaxTitleLength = 200

	// MaxSymptomLength is the maximum length of a symptom description in characters.
	MaxSymptomLength = 500

	// MaxRootCauseLength is the maximum length of a root cause description in characters.
	MaxRootCauseLength = 300

	// MaxFixSteps is the maximum number of fix steps per issue.
	MaxFixSteps = 6

	// MaxFixStepLength is the maximum length of a single fix step in characters.
	MaxFixStepLength = 200

	// MaxFiles is the maximum number of file paths per issue.
	MaxFiles = 10

	// MaxCommands is the maximum number of commands per issue.
	MaxCommands = 5

	// MaxCommandLength is the maximum length of a single command in characters.
	MaxCommandLength = 200
)

// Budget limits for repo lessons.
const (
	// MaxRepoLessons is the maximum number of lessons in the repo.
	MaxRepoLessons = 25

	// MaxLessonWords is the approximate maximum word count per lesson.
	MaxLessonWords = 200

	// MaxLessonsFileSize is the maximum size of the lessons file in bytes (6KB).
	MaxLessonsFileSize = 6 * 1024
)
