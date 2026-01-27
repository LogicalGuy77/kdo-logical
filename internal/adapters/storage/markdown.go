// Package storage provides file-based storage adapters for the lesson and session ports.
package storage

import (
	"strings"

	"github.com/actualyze-ai/kdo/internal/entities"
)

// LessonsFileHeader is the standard header for the lessons-learned.md file.
const LessonsFileHeader = `# Lessons Learned

> Repository-specific operational knowledge. Auto-consulted by AI agents.
> Maximum 25 lessons to prevent context bloat.

`

// LessonSeparator is the separator between lessons in the Markdown file.
const LessonSeparator = "\n---\n"

// FormatLessonsFile formats all lessons to a complete Markdown file.
func FormatLessonsFile(lessons []entities.Lesson) string {
	var sb strings.Builder

	sb.WriteString(LessonsFileHeader)

	for idx, lesson := range lessons {
		sb.WriteString(LessonToMarkdown(&lesson))

		if idx < len(lessons)-1 {
			sb.WriteString(LessonSeparator)
		}
	}

	return sb.String()
}

// LessonToMarkdown formats a lesson as Markdown.
func LessonToMarkdown(l *entities.Lesson) string {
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

// ParseLessonsFile parses an entire lessons-learned.md file.
func ParseLessonsFile(content string) ([]entities.Lesson, error) {
	if content == "" {
		return nil, nil
	}

	content = removeHeader(content)
	sections := strings.Split(content, "---")

	var lessons []entities.Lesson

	for _, section := range sections {
		section = strings.TrimSpace(section)
		if section == "" || !strings.Contains(section, "## ") {
			continue
		}

		lesson, err := parseLessonFromMarkdown(section)
		if err != nil {
			return nil, &ParseError{Source: "lessons file", Message: err.Error()}
		}

		lessons = append(lessons, *lesson)
	}

	return lessons, nil
}

// parseLessonFromMarkdown parses a lesson section from Markdown.
func parseLessonFromMarkdown(section string) (*entities.Lesson, error) {
	section = strings.TrimSpace(section)

	if section == "" {
		return nil, &ParseError{Source: "markdown", Message: "empty section"}
	}

	return parseLessonFields(section)
}

// parseLessonFields extracts all lesson fields from a Markdown section.
func parseLessonFields(section string) (*entities.Lesson, error) {
	lesson := &entities.Lesson{}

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

	fix, err := parseFixSteps(section)
	if err != nil {
		return nil, err
	}

	lesson.Fix = fix
	lesson.Files = parseFiles(section)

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

	return "", &ParseError{Source: "markdown", Message: "missing title (expected ## Title)"}
}

// parseSection extracts a section value from Markdown.
func parseSection(section, label string) (string, error) {
	lines := strings.Split(section, "\n")

	for idx, line := range lines {
		if strings.HasPrefix(line, label) {
			value := strings.TrimSpace(strings.TrimPrefix(line, label))
			if value != "" {
				return value, nil
			}

			if idx+1 < len(lines) {
				return strings.TrimSpace(lines[idx+1]), nil
			}
		}
	}

	return "", &ParseError{Source: "markdown", Message: "missing section: " + label}
}

// parseFixSteps extracts the numbered fix steps from Markdown.
func parseFixSteps(section string) ([]string, error) {
	lines := strings.Split(section, "\n")
	var steps []string
	inFixSection := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "**Fix**:") {
			inFixSection = true
			continue
		}

		if inFixSection && (strings.HasPrefix(trimmed, "**") || trimmed == "---") {
			break
		}

		if inFixSection && isNumberedItem(trimmed) {
			step := extractNumberedItem(trimmed)
			if step != "" {
				steps = append(steps, step)
			}
		}
	}

	if len(steps) == 0 {
		return nil, &ParseError{Source: "markdown", Message: "missing or empty fix steps"}
	}

	return steps, nil
}

// isNumberedItem checks if a line is a numbered list item.
func isNumberedItem(line string) bool {
	if len(line) < 3 {
		return false
	}

	dotIdx := strings.Index(line, ".")
	if dotIdx < 1 {
		return false
	}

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

// parseFiles extracts the file list from Markdown.
func parseFiles(section string) []string {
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

// removeHeader removes the standard file header from content.
func removeHeader(content string) string {
	idx := strings.Index(content, "## ")
	if idx < 0 {
		return content
	}

	return content[idx:]
}

// itoa converts an integer to a string without importing strconv.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}

	if n < 0 {
		return "-" + itoa(-n)
	}

	var digits []byte

	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}

	return string(digits)
}
