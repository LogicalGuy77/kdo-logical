package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/actualyze-ai/kdo/internal/memory"
	"github.com/actualyze-ai/kdo/internal/ui"
	"github.com/spf13/cobra"
)

// lessonCmd is the parent command for lesson operations.
var lessonCmd = &cobra.Command{
	Use:   "lesson",
	Short: "Manage operational lessons",
	Long: `Manage operational lessons stored in the repository.

Lessons are persistent, version-controlled knowledge shared with the team
via the .kdo/lessons-learned.md file.

Examples:
  kdo lesson              # List all repo lessons
  kdo lesson list         # List all repo lessons
  kdo lesson save <title> # Promote session issue to repo
  kdo lesson add          # Add a lesson interactively
  kdo lesson remove <title> # Remove a lesson
  kdo lesson check        # Show statistics`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runLessonList()
	},
}

// lessonListCmd lists all repo lessons.
var lessonListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all repo lessons",
	Long: `List all lessons stored in .kdo/lessons-learned.md.

Examples:
  kdo lesson list`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runLessonList()
	},
}

// lessonSaveCmd promotes a session issue to repo lessons.
var lessonSaveCmd = &cobra.Command{
	Use:   "save <title>",
	Short: "Promote a session issue to repo lessons",
	Long: `Promote a session issue to repo lessons.

This command finds an issue in session memory by title and promotes it
to the repository's lessons-learned.md file.

Examples:
  kdo lesson save "Docker build fails on M1"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runLessonSave(args[0])
	},
}

// lessonAddCmd adds a lesson manually.
var lessonAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a lesson interactively",
	Long: `Add a lesson directly to repo lessons.

This command prompts for lesson details and adds it directly to
the repository's lessons-learned.md file.

Examples:
  kdo lesson add`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runLessonAdd()
	},
}

// lessonRemoveCmd removes a lesson by title.
var lessonRemoveCmd = &cobra.Command{
	Use:   "remove <title>",
	Short: "Remove a lesson from repo lessons",
	Long: `Remove a lesson from the repository's lessons-learned.md file.

Examples:
  kdo lesson remove "Docker build fails on M1"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runLessonRemove(args[0])
	},
}

// lessonCheckCmd validates and shows statistics.
var lessonCheckCmd = &cobra.Command{
	Use:   "check",
	Short: "Validate lessons file and show statistics",
	Long: `Validate the lessons file and display statistics.

Shows the current count, total size, and remaining capacity.

Examples:
  kdo lesson check`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runLessonCheck()
	},
}

func init() {
	lessonCmd.AddCommand(lessonListCmd)
	lessonCmd.AddCommand(lessonSaveCmd)
	lessonCmd.AddCommand(lessonAddCmd)
	lessonCmd.AddCommand(lessonRemoveCmd)
	lessonCmd.AddCommand(lessonCheckCmd)
}

// runLessonList lists all repo lessons.
func runLessonList() error {
	store, err := createLessonStore()
	if err != nil {
		return err
	}

	lessons, err := store.List()
	if err != nil {
		return fmt.Errorf("listing lessons: %w", err)
	}

	if len(lessons) == 0 {
		printInfo("No lessons found in .kdo/lessons-learned.md")
		printInfo("Add lessons with: kdo lesson add")
		return nil
	}

	table := ui.NewTable("Title", "Symptom", "Files")

	for idx := range lessons {
		lesson := &lessons[idx]
		files := formatFilesList(lesson.Files)
		symptom := truncateString(lesson.Symptom, 50)
		table.AddRow(lesson.Title, symptom, files)
	}

	fmt.Println(table.Render())
	printInfo(fmt.Sprintf("Total: %d lesson(s)", len(lessons)))

	return nil
}

// runLessonSave promotes a session issue to repo lessons.
func runLessonSave(title string) error {
	sessionStore, err := createSessionStore()
	if err != nil {
		return err
	}

	lessonStore, err := createLessonStore()
	if err != nil {
		return err
	}

	if err := sessionStore.Promote(title, lessonStore, false); err != nil {
		return fmt.Errorf("promoting issue: %w", err)
	}

	printSuccess(fmt.Sprintf("Promoted issue %q to repo lessons", title))

	return nil
}

// runLessonAdd adds a lesson interactively.
func runLessonAdd() error {
	reader := bufio.NewReader(os.Stdin)

	lesson, err := promptLessonDetails(reader)
	if err != nil {
		return err
	}

	store, err := createLessonStore()
	if err != nil {
		return err
	}

	if err := store.Add(lesson); err != nil {
		return fmt.Errorf("adding lesson: %w", err)
	}

	printSuccess(fmt.Sprintf("Added lesson %q to repo lessons", lesson.Title))

	return nil
}

// promptLessonDetails prompts for all lesson fields interactively.
func promptLessonDetails(reader *bufio.Reader) (memory.Lesson, error) {
	title, err := promptString(reader, "Title")
	if err != nil {
		return memory.Lesson{}, err
	}

	symptom, err := promptString(reader, "Symptom")
	if err != nil {
		return memory.Lesson{}, err
	}

	rootCause, err := promptString(reader, "Root Cause")
	if err != nil {
		return memory.Lesson{}, err
	}

	fix, err := promptStringList(reader, "Fix Steps (one per line, empty line to finish)")
	if err != nil {
		return memory.Lesson{}, err
	}

	files, err := promptStringList(reader, "Files (one per line, empty line to finish)")
	if err != nil {
		return memory.Lesson{}, err
	}

	return memory.Lesson{
		Title:     title,
		Symptom:   symptom,
		RootCause: rootCause,
		Fix:       fix,
		Files:     files,
	}, nil
}

// runLessonRemove removes a lesson by title.
func runLessonRemove(title string) error {
	store, err := createLessonStore()
	if err != nil {
		return err
	}

	if err := store.Remove(title); err != nil {
		return fmt.Errorf("removing lesson: %w", err)
	}

	printSuccess(fmt.Sprintf("Removed lesson %q from repo lessons", title))

	return nil
}

// runLessonCheck validates and shows statistics.
func runLessonCheck() error {
	store, err := createLessonStore()
	if err != nil {
		return err
	}

	stats, err := store.Check()
	if err != nil {
		return fmt.Errorf("checking lessons: %w", err)
	}

	table := ui.NewTable("Metric", "Value")
	table.AddRow("Lessons", fmt.Sprintf("%d / %d", stats.Count, memory.MaxRepoLessons))
	table.AddRow("File Size", fmt.Sprintf("%d / %d bytes", stats.TotalSize, memory.MaxLessonsFileSize))
	table.AddRow("Remaining Slots", fmt.Sprintf("%d", stats.RemainingSlots))
	table.AddRow("Remaining Bytes", fmt.Sprintf("%d", stats.RemainingBytes))

	fmt.Println(table.Render())

	if stats.RemainingSlots <= 5 {
		printWarning(fmt.Sprintf("Only %d lesson slots remaining", stats.RemainingSlots))
	}

	if stats.RemainingBytes < 1024 {
		printWarning(fmt.Sprintf("Only %d bytes remaining in lessons file", stats.RemainingBytes))
	}

	return nil
}

// createLessonStore creates a FileLessonStore for the current directory.
func createLessonStore() (*memory.FileLessonStore, error) {
	repoRoot, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("getting current directory: %w", err)
	}

	return memory.NewFileLessonStore(repoRoot), nil
}

// createSessionStore creates a FileSessionStore for the current directory.
func createSessionStore() (*memory.FileSessionStore, error) {
	worktreePath, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("getting current directory: %w", err)
	}

	currentSessionID := getSessionID()

	return memory.NewFileSessionStore(worktreePath, currentSessionID), nil
}

// getSessionID returns a session ID for CLI operations.
// Uses KDO_SESSION_ID environment variable if set, otherwise uses "cli".
func getSessionID() string {
	if envSessionID := os.Getenv("KDO_SESSION_ID"); envSessionID != "" {
		return envSessionID
	}

	return "cli"
}

// promptString prompts for a single string input.
func promptString(reader *bufio.Reader, prompt string) (string, error) {
	fmt.Printf("%s: ", prompt)

	input, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("reading input: %w", err)
	}

	return strings.TrimSpace(input), nil
}

// promptStringList prompts for multiple string inputs until empty line.
func promptStringList(reader *bufio.Reader, prompt string) ([]string, error) {
	fmt.Println(prompt)

	var items []string

	for {
		fmt.Print("> ")

		input, err := reader.ReadString('\n')
		if err != nil {
			return nil, fmt.Errorf("reading input: %w", err)
		}

		input = strings.TrimSpace(input)
		if input == "" {
			break
		}

		items = append(items, input)
	}

	return items, nil
}

// formatFilesList formats a list of files for display.
func formatFilesList(files []string) string {
	if len(files) == 0 {
		return "-"
	}

	if len(files) <= 2 {
		return strings.Join(files, ", ")
	}

	return fmt.Sprintf("%s, %s (+%d more)", files[0], files[1], len(files)-2)
}

// truncateString truncates a string to maxLen characters with ellipsis.
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}

	return s[:maxLen-3] + "..."
}
