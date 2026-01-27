package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/actualyze-ai/kdo/internal/adapters/cli"
	"github.com/actualyze-ai/kdo/internal/adapters/storage"
	"github.com/actualyze-ai/kdo/internal/ui"
	lessonuc "github.com/actualyze-ai/kdo/internal/usecases/lesson"
	sessionuc "github.com/actualyze-ai/kdo/internal/usecases/session"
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

// runLessonList lists all repo lessons using the handler.
func runLessonList() error {
	lessonStorage, err := createLessonStorage()
	if err != nil {
		return err
	}

	uiAdapter := &lessonUIAdapter{}
	result, err := executeListLessonsHandler(lessonStorage, uiAdapter)
	if err != nil {
		return err
	}

	return renderLessonList(result)
}

// executeListLessonsHandler creates and executes the list lessons handler.
func executeListLessonsHandler(
	lessonStorage *storage.FileLessonStorage,
	uiAdapter *lessonUIAdapter,
) (*cli.ListLessonsResult, error) {
	useCase := lessonuc.NewListUseCase(lessonStorage)
	handler := cli.NewListLessonsHandler(useCase, uiAdapter)

	args := cli.ListLessonsArgs{Query: ""}
	if err := handler.Handle(args); err != nil {
		return nil, err
	}

	return uiAdapter.lastListResult, nil
}

// renderLessonList renders the lesson list result.
func renderLessonList(result *cli.ListLessonsResult) error {
	if result == nil || len(result.Lessons) == 0 {
		printInfo("No lessons found in .kdo/lessons-learned.md")
		printInfo("Add lessons with: kdo lesson add")
		return nil
	}

	table := ui.NewTable("Title", "Symptom", "Files")

	for idx := range result.Lessons {
		lesson := &result.Lessons[idx]
		files := formatFilesList(lesson.Files)
		symptom := truncateString(lesson.Symptom, 50)
		table.AddRow(lesson.Title, symptom, files)
	}

	fmt.Println(table.Render())
	printInfo(fmt.Sprintf("Total: %d lesson(s)", len(result.Lessons)))

	return nil
}

// runLessonSave promotes a session issue to repo lessons using the handler.
func runLessonSave(title string) error {
	lessonStorage, err := createLessonStorage()
	if err != nil {
		return err
	}

	sessionStorage, err := createSessionStorage()
	if err != nil {
		return err
	}

	uiAdapter := &lessonUIAdapter{}
	result, err := executePromoteHandler(sessionStorage, lessonStorage, uiAdapter, title)
	if err != nil {
		return err
	}

	return renderPromoteResult(result, title)
}

// executePromoteHandler creates and executes the promote handler.
func executePromoteHandler(
	sessionStorage *storage.FileSessionStorage,
	lessonStorage *storage.FileLessonStorage,
	uiAdapter *lessonUIAdapter,
	title string,
) (*cli.PromoteIssueResult, error) {
	useCase := sessionuc.NewPromoteUseCase(sessionStorage, lessonStorage)
	handler := cli.NewPromoteIssueHandler(useCase, uiAdapter)

	args := cli.PromoteIssueArgs{
		SessionID: sessionStorage.SessionID(),
		RepoKey:   sessionStorage.RepoKey(),
		Title:     title,
	}

	if err := handler.Handle(args); err != nil {
		return nil, err
	}

	return uiAdapter.lastPromoteResult, nil
}

// renderPromoteResult renders the promote result.
func renderPromoteResult(result *cli.PromoteIssueResult, title string) error {
	if result != nil && result.Title != "" {
		printSuccess(fmt.Sprintf("Promoted issue %q to repo lessons", result.Title))
	} else {
		printSuccess(fmt.Sprintf("Promoted issue %q to repo lessons", title))
	}

	return nil
}

// runLessonAdd adds a lesson interactively using the handler.
func runLessonAdd() error {
	reader := bufio.NewReader(os.Stdin)

	lessonArgs, err := promptLessonDetails(reader)
	if err != nil {
		return err
	}

	lessonStorage, err := createLessonStorage()
	if err != nil {
		return err
	}

	uiAdapter := &lessonUIAdapter{}
	result, err := executeAddLessonHandler(lessonStorage, uiAdapter, lessonArgs)
	if err != nil {
		return err
	}

	return renderAddResult(result, lessonArgs.Title)
}

// executeAddLessonHandler creates and executes the add lesson handler.
func executeAddLessonHandler(
	lessonStorage *storage.FileLessonStorage,
	uiAdapter *lessonUIAdapter,
	args cli.AddLessonArgs,
) (*cli.AddLessonResult, error) {
	useCase := lessonuc.NewAddUseCase(lessonStorage)
	handler := cli.NewAddLessonHandler(useCase, uiAdapter)

	if err := handler.Handle(args); err != nil {
		return nil, err
	}

	return uiAdapter.lastAddResult, nil
}

// renderAddResult renders the add lesson result.
func renderAddResult(result *cli.AddLessonResult, title string) error {
	if result != nil && result.Title != "" {
		printSuccess(fmt.Sprintf("Added lesson %q to repo lessons", result.Title))
	} else {
		printSuccess(fmt.Sprintf("Added lesson %q to repo lessons", title))
	}

	return nil
}

// promptLessonDetails prompts for all lesson fields interactively.
func promptLessonDetails(reader *bufio.Reader) (cli.AddLessonArgs, error) {
	title, err := promptString(reader, "Title")
	if err != nil {
		return cli.AddLessonArgs{}, err
	}

	symptom, err := promptString(reader, "Symptom")
	if err != nil {
		return cli.AddLessonArgs{}, err
	}

	rootCause, err := promptString(reader, "Root Cause")
	if err != nil {
		return cli.AddLessonArgs{}, err
	}

	fix, err := promptStringList(reader, "Fix Steps (one per line, empty line to finish)")
	if err != nil {
		return cli.AddLessonArgs{}, err
	}

	files, err := promptStringList(reader, "Files (one per line, empty line to finish)")
	if err != nil {
		return cli.AddLessonArgs{}, err
	}

	return cli.AddLessonArgs{
		Title:     title,
		Symptom:   symptom,
		RootCause: rootCause,
		Fix:       fix,
		Files:     files,
	}, nil
}

// runLessonRemove removes a lesson by title using the handler.
func runLessonRemove(title string) error {
	lessonStorage, err := createLessonStorage()
	if err != nil {
		return err
	}

	uiAdapter := &lessonUIAdapter{}
	result, err := executeRemoveLessonHandler(lessonStorage, uiAdapter, title)
	if err != nil {
		return err
	}

	return renderRemoveResult(result, title)
}

// executeRemoveLessonHandler creates and executes the remove lesson handler.
func executeRemoveLessonHandler(
	lessonStorage *storage.FileLessonStorage,
	uiAdapter *lessonUIAdapter,
	title string,
) (*cli.RemoveLessonResult, error) {
	useCase := lessonuc.NewRemoveUseCase(lessonStorage)
	handler := cli.NewRemoveLessonHandler(useCase, uiAdapter)

	args := cli.RemoveLessonArgs{Title: title}
	if err := handler.Handle(args); err != nil {
		return nil, err
	}

	return uiAdapter.lastRemoveResult, nil
}

// renderRemoveResult renders the remove lesson result.
func renderRemoveResult(result *cli.RemoveLessonResult, title string) error {
	if result != nil && result.Removed {
		printSuccess(fmt.Sprintf("Removed lesson %q from repo lessons", result.Title))
	} else {
		printSuccess(fmt.Sprintf("Removed lesson %q from repo lessons", title))
	}

	return nil
}

// runLessonCheck validates and shows statistics using the handler.
func runLessonCheck() error {
	lessonStorage, err := createLessonStorage()
	if err != nil {
		return err
	}

	uiAdapter := &lessonUIAdapter{}
	result, err := executeStatsHandler(lessonStorage, uiAdapter)
	if err != nil {
		return err
	}

	return renderStatsResult(result)
}

// executeStatsHandler creates and executes the stats handler.
func executeStatsHandler(
	lessonStorage *storage.FileLessonStorage,
	uiAdapter *lessonUIAdapter,
) (*cli.StatsResult, error) {
	useCase := lessonuc.NewStatsUseCase(lessonStorage)
	handler := cli.NewStatsHandler(useCase, uiAdapter)

	if err := handler.Handle(cli.StatsArgs{}); err != nil {
		return nil, err
	}

	return uiAdapter.lastStatsResult, nil
}

// renderStatsResult renders the stats result.
func renderStatsResult(result *cli.StatsResult) error {
	if result == nil {
		return nil
	}

	table := ui.NewTable("Metric", "Value")
	table.AddRow("Lessons", fmt.Sprintf("%d / %d", result.LessonCount, result.MaxLessons))
	table.AddRow("File Size", fmt.Sprintf("%d / %d bytes", result.FileSizeBytes, result.MaxFileSizeBytes))
	table.AddRow("Remaining Slots", fmt.Sprintf("%d", result.RemainingSlots))
	table.AddRow("Remaining Bytes", fmt.Sprintf("%d", result.RemainingBytes))

	fmt.Println(table.Render())

	if result.RemainingSlots <= 5 {
		printWarning(fmt.Sprintf("Only %d lesson slots remaining", result.RemainingSlots))
	}

	if result.RemainingBytes < 1024 {
		printWarning(fmt.Sprintf("Only %d bytes remaining in lessons file", result.RemainingBytes))
	}

	return nil
}

// createLessonStorage creates a FileLessonStorage for the current directory.
func createLessonStorage() (*storage.FileLessonStorage, error) {
	repoRoot, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("getting current directory: %w", err)
	}

	return storage.NewFileLessonStorage(repoRoot), nil
}

// createSessionStorage creates a FileSessionStorage for the current directory.
func createSessionStorage() (*storage.FileSessionStorage, error) {
	worktreePath, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("getting current directory: %w", err)
	}

	currentSessionID := getSessionID()

	return storage.NewFileSessionStorage(worktreePath, currentSessionID), nil
}

// getSessionID returns a session ID for CLI operations.
// Uses KDO_SESSION_ID environment variable if set, otherwise uses "cli".
func getSessionID() string {
	if envSessionID := os.Getenv("KDO_SESSION_ID"); envSessionID != "" {
		return envSessionID
	}

	return "cli"
}

// lessonUIAdapter implements cli.LessonUIAdapter for the lesson commands.
type lessonUIAdapter struct {
	lastAddResult     *cli.AddLessonResult
	lastListResult    *cli.ListLessonsResult
	lastRemoveResult  *cli.RemoveLessonResult
	lastPromoteResult *cli.PromoteIssueResult
	lastStatsResult   *cli.StatsResult
	lastError         error
}

// RenderAddLessonSuccess stores the result for later processing.
func (a *lessonUIAdapter) RenderAddLessonSuccess(result cli.AddLessonResult) error {
	a.lastAddResult = &result
	return nil
}

// RenderListLessonsSuccess stores the result for later processing.
func (a *lessonUIAdapter) RenderListLessonsSuccess(result cli.ListLessonsResult) error {
	a.lastListResult = &result
	return nil
}

// RenderRemoveLessonSuccess stores the result for later processing.
func (a *lessonUIAdapter) RenderRemoveLessonSuccess(result cli.RemoveLessonResult) error {
	a.lastRemoveResult = &result
	return nil
}

// RenderRemoveIssueSuccess stores the result for later processing.
func (a *lessonUIAdapter) RenderRemoveIssueSuccess(_ cli.RemoveIssueResult) error {
	// Not used in lesson commands, but required by interface.
	return nil
}

// RenderPromoteIssueSuccess stores the result for later processing.
func (a *lessonUIAdapter) RenderPromoteIssueSuccess(result cli.PromoteIssueResult) error {
	a.lastPromoteResult = &result
	return nil
}

// RenderStatsSuccess stores the result for later processing.
func (a *lessonUIAdapter) RenderStatsSuccess(result cli.StatsResult) error {
	a.lastStatsResult = &result
	return nil
}

// RenderError stores the error for later processing.
func (a *lessonUIAdapter) RenderError(err error) error {
	a.lastError = err
	return err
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

// Ensure interface compliance at compile time.
var _ cli.LessonUIAdapter = (*lessonUIAdapter)(nil)
