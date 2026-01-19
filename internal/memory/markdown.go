// Package memory provides operational memory storage for AI agents.
package memory

import (
	"strings"
)

// LessonsFileHeader is the standard header for the lessons-learned.md file.
const LessonsFileHeader = `# Lessons Learned

> Repository-specific operational knowledge. Auto-consulted by AI agents.
> Maximum 25 lessons to prevent context bloat.

`

// LessonSeparator is the separator between lessons in the Markdown file.
const LessonSeparator = "\n---\n"

// ToMarkdown formats the lesson as Markdown.
// The format follows the design specification with Symptom, Root Cause, Fix, and Files sections.
func (l *Lesson) ToMarkdown() string {
	var sb strings.Builder

	writeTitle(&sb, l.Title)
	writeSection(&sb, "Symptom", l.Symptom)
	writeSection(&sb, "Root Cause", l.RootCause)
	writeFixSteps(&sb, l.Fix)
	writeFiles(&sb, l.Files)

	return sb.String()
}

// writeTitle writes the lesson title as an H2 heading.
func writeTitle(sb *strings.Builder, title string) {
	sb.WriteString("## ")
	sb.WriteString(title)
	sb.WriteString("\n\n")
}

// writeSection writes a labeled section with bold label.
func writeSection(sb *strings.Builder, label, value string) {
	sb.WriteString("**")
	sb.WriteString(label)
	sb.WriteString("**: ")
	sb.WriteString(value)
	sb.WriteString("\n\n")
}

// writeFixSteps writes the fix steps as a numbered list.
func writeFixSteps(sb *strings.Builder, steps []string) {
	sb.WriteString("**Fix**:\n")

	for idx, step := range steps {
		sb.WriteString(itoa(idx + 1))
		sb.WriteString(". ")
		sb.WriteString(step)
		sb.WriteString("\n")
	}
}

// writeFiles writes the files section with backtick-wrapped paths.
func writeFiles(sb *strings.Builder, files []string) {
	if len(files) == 0 {
		return
	}

	sb.WriteString("\n**Files**: ")

	for idx, file := range files {
		if idx > 0 {
			sb.WriteString(", ")
		}

		sb.WriteString("`")
		sb.WriteString(file)
		sb.WriteString("`")
	}

	sb.WriteString("\n")
}

// FromMarkdown parses a lesson section from Markdown.
// The section should start with "## Title" and contain Symptom, Root Cause, Fix, and optionally Files.
func FromMarkdown(section string) (*Lesson, error) {
	section = strings.TrimSpace(section)

	if section == "" {
		return nil, &ErrParse{Source: "markdown", Message: "empty section"}
	}

	return parseLessonFields(section)
}

// parseLessonFields extracts all lesson fields from a Markdown section.
func parseLessonFields(section string) (*Lesson, error) {
	lesson := &Lesson{}

	title, err := parseTitle(section)
	if err != nil {
		return nil, err
	}

	lesson.Title = title

	symptom, err := parseSection(section, "**Symptom**:")
	if err != nil {
		return nil, err
	}

	lesson.Symptom = symptom

	rootCause, err := parseSection(section, "**Root Cause**:")
	if err != nil {
		return nil, err
	}

	lesson.RootCause = rootCause

	fix, err := parseFixStepsFromSection(section)
	if err != nil {
		return nil, err
	}

	lesson.Fix = fix
	lesson.Files = parseFilesFromSection(section)

	return lesson, nil
}

// parseTitle extracts the title from a Markdown section.
func parseTitle(section string) (string, error) {
	lines := strings.Split(section, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "## ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "## ")), nil
		}
	}

	return "", &ErrParse{
		Source:  "markdown",
		Message: "missing title (expected ## Title)",
	}
}

// parseSection extracts a section value from Markdown.
// Handles both inline format (**Label**: value) and multi-line format.
func parseSection(section, label string) (string, error) {
	lines := strings.Split(section, "\n")
	for idx, line := range lines {
		if strings.HasPrefix(line, label) {
			// Inline format: **Label**: value
			value := strings.TrimSpace(strings.TrimPrefix(line, label))
			if value != "" {
				return value, nil
			}

			// Multi-line format: value on next line
			if idx+1 < len(lines) {
				return strings.TrimSpace(lines[idx+1]), nil
			}
		}
	}

	return "", &ErrParse{
		Source:  "markdown",
		Message: "missing section: " + label,
	}
}

// parseFixStepsFromSection extracts the numbered fix steps from Markdown.
func parseFixStepsFromSection(section string) ([]string, error) {
	lines := strings.Split(section, "\n")
	var steps []string
	inFixSection := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		// Start of fix section
		if strings.HasPrefix(trimmed, "**Fix**:") {
			inFixSection = true
			continue
		}

		// End of fix section (next bold section or separator)
		if inFixSection && (strings.HasPrefix(trimmed, "**") || trimmed == "---") {
			break
		}

		// Parse numbered items
		if inFixSection && isNumberedItem(trimmed) {
			step := extractNumberedItem(trimmed)
			if step != "" {
				steps = append(steps, step)
			}
		}
	}

	if len(steps) == 0 {
		return nil, &ErrParse{
			Source:  "markdown",
			Message: "missing or empty fix steps",
		}
	}

	return steps, nil
}

// isNumberedItem checks if a line is a numbered list item (e.g., "1. Step").
func isNumberedItem(line string) bool {
	if len(line) < 3 {
		return false
	}

	// Find the first dot
	dotIdx := strings.Index(line, ".")
	if dotIdx < 1 {
		return false
	}

	// Check if everything before the dot is a number
	prefix := line[:dotIdx]
	for _, ch := range prefix {
		if ch < '0' || ch > '9' {
			return false
		}
	}

	return true
}

// extractNumberedItem extracts the content from a numbered list item.
func extractNumberedItem(line string) string {
	dotIdx := strings.Index(line, ".")
	if dotIdx < 0 || dotIdx+1 >= len(line) {
		return ""
	}

	return strings.TrimSpace(line[dotIdx+1:])
}

// parseFilesFromSection extracts the file list from Markdown.
// Files are in format: **Files**: `file1`, `file2`
func parseFilesFromSection(section string) []string {
	lines := strings.Split(section, "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "**Files**:") {
			return extractBacktickItems(strings.TrimPrefix(line, "**Files**:"))
		}
	}

	return nil
}

// extractBacktickItems extracts items wrapped in backticks from a string.
func extractBacktickItems(s string) []string {
	var items []string
	inBacktick := false
	var current strings.Builder

	for _, ch := range s {
		if ch == '`' {
			if inBacktick {
				// End of backtick item
				item := strings.TrimSpace(current.String())
				if item != "" {
					items = append(items, item)
				}
				current.Reset()
			}
			inBacktick = !inBacktick
			continue
		}

		if inBacktick {
			current.WriteRune(ch)
		}
	}

	return items
}

// ParseLessonsFile parses an entire lessons-learned.md file.
// Returns all lessons found in the file.
func ParseLessonsFile(content string) ([]Lesson, error) {
	if content == "" {
		return nil, nil
	}

	// Remove the header if present
	content = removeHeader(content)

	// Split by separator
	sections := strings.Split(content, "---")

	var lessons []Lesson
	for _, section := range sections {
		section = strings.TrimSpace(section)
		if section == "" {
			continue
		}

		// Skip if it doesn't look like a lesson (no ## title)
		if !strings.Contains(section, "## ") {
			continue
		}

		lesson, err := FromMarkdown(section)
		if err != nil {
			// Return parse error with context
			return nil, &ErrParse{
				Source:  "lessons file",
				Message: err.Error(),
			}
		}

		lessons = append(lessons, *lesson)
	}

	return lessons, nil
}

// removeHeader removes the standard file header from content.
func removeHeader(content string) string {
	// Find the first ## which starts the first lesson
	idx := strings.Index(content, "## ")
	if idx < 0 {
		return content
	}

	return content[idx:]
}

// FormatLessonsFile formats all lessons to a complete Markdown file.
// Includes the standard header and separators between lessons.
func FormatLessonsFile(lessons []Lesson) string {
	var sb strings.Builder

	// Write header
	sb.WriteString(LessonsFileHeader)

	// Write each lesson with separator
	for idx, lesson := range lessons {
		sb.WriteString(lesson.ToMarkdown())

		// Add separator after each lesson (except the last)
		if idx < len(lessons)-1 {
			sb.WriteString(LessonSeparator)
		}
	}

	return sb.String()
}
