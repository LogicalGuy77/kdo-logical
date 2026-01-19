//go:build property

package memory

import (
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: operational-memory, Property 12: Malformed Input Handling**
// **Validates: Requirements 9.1, 9.2, 9.3**
//
// Property: For any malformed input (JSON or Markdown), the system SHALL handle
// it gracefully without panics and return appropriate typed errors.

// TestMalformedJSONHandling tests that malformed JSON is handled gracefully.
// **Validates: Requirement 9.2**
func TestMalformedJSONHandling(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("Malformed JSON does not panic and returns error", prop.ForAll(
		verifyMalformedJSONReturnsError,
		genMalformedJSON(),
	))

	properties.TestingRun(t)
}

// verifyMalformedJSONReturnsError checks that malformed JSON returns an error.
func verifyMalformedJSONReturnsError(malformedJSON string) bool {
	var data SessionData
	err := json.Unmarshal([]byte(malformedJSON), &data)

	return err != nil
}

// TestMalformedJSONInSessionStore tests session store handles malformed JSON.
// **Validates: Requirement 9.2**
func TestMalformedJSONInSessionStore(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 50

	properties := gopter.NewProperties(parameters)

	properties.Property("Session store handles malformed JSON gracefully", prop.ForAll(
		createMalformedJSONVerifier(t),
		genMalformedJSON(),
	))

	properties.TestingRun(t)
}

// createMalformedJSONVerifier creates a verifier for malformed JSON in session store.
func createMalformedJSONVerifier(t *testing.T) func(string) bool {
	return func(malformedJSON string) bool {
		return verifySessionStoreHandlesMalformedJSON(t, malformedJSON)
	}
}

// verifySessionStoreHandlesMalformedJSON verifies session store error handling.
func verifySessionStoreHandlesMalformedJSON(t *testing.T, malformedJSON string) bool {
	tmpDir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", tmpDir)

	store := NewFileSessionStore("/test/repo/malformed", "test-session-malformed")

	if err := writeMalformedFile(store.Path(), malformedJSON); err != nil {
		t.Logf("Failed to write malformed file: %v", err)
		return false
	}

	_, err := store.List()

	return verifyParseError(t, err)
}

// verifyParseError checks that an error is an ErrParse.
func verifyParseError(t *testing.T, err error) bool {
	if err == nil {
		t.Logf("Expected error, got nil")
		return false
	}

	var parseErr *ErrParse
	if !errors.As(err, &parseErr) {
		t.Logf("Expected ErrParse, got %T: %v", err, err)
		return false
	}

	return true
}

// TestMalformedMarkdownHandling tests malformed Markdown is handled gracefully.
// **Validates: Requirement 9.1**
func TestMalformedMarkdownHandling(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("Malformed Markdown does not panic and returns error", prop.ForAll(
		verifyMalformedMarkdownReturnsError,
		genMalformedMarkdown(),
	))

	properties.TestingRun(t)
}

// verifyMalformedMarkdownReturnsError checks that malformed Markdown returns an error.
func verifyMalformedMarkdownReturnsError(malformedMD string) bool {
	_, err := FromMarkdown(malformedMD)

	return err != nil
}

// TestMalformedMarkdownInLessonStore tests lesson store handles malformed Markdown.
// **Validates: Requirement 9.1**
func TestMalformedMarkdownInLessonStore(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 50

	properties := gopter.NewProperties(parameters)

	properties.Property("Lesson store handles malformed Markdown gracefully", prop.ForAll(
		createMalformedMarkdownVerifier(t),
		genMalformedMarkdownWithTitle(),
	))

	properties.TestingRun(t)
}

// createMalformedMarkdownVerifier creates a verifier for malformed Markdown.
func createMalformedMarkdownVerifier(t *testing.T) func(string) bool {
	return func(malformedMD string) bool {
		return verifyLessonStoreHandlesMalformedMarkdown(t, malformedMD)
	}
}

// verifyLessonStoreHandlesMalformedMarkdown verifies lesson store error handling.
func verifyLessonStoreHandlesMalformedMarkdown(t *testing.T, malformedMD string) bool {
	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	if err := writeMalformedFile(store.Path(), malformedMD); err != nil {
		t.Logf("Failed to write malformed file: %v", err)
		return false
	}

	_, err := store.List()

	return verifyParseError(t, err)
}

// TestIssueValidationReturnsTypedError tests Issue validation returns ErrValidation.
// **Validates: Requirement 9.3**
func TestIssueValidationReturnsTypedError(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	addIssueValidationProperty(t, properties, "title", genIssueWithEmptyTitle())
	addIssueValidationProperty(t, properties, "symptom", genIssueWithEmptySymptom())
	addIssueValidationProperty(t, properties, "rootCause", genIssueWithEmptyRootCause())
	addIssueValidationProperty(t, properties, "fixSteps", genIssueWithEmptyFixSteps())

	properties.TestingRun(t)
}

// addIssueValidationProperty adds a property for Issue validation.
func addIssueValidationProperty(t *testing.T, props *gopter.Properties, field string, generator gopter.Gen) {
	props.Property("Issue validation returns ErrValidation for empty "+field, prop.ForAll(
		createIssueValidationVerifier(t, field),
		generator,
	))
}

// createIssueValidationVerifier creates a verifier for Issue validation.
func createIssueValidationVerifier(t *testing.T, expectedField string) func(Issue) bool {
	return func(issue Issue) bool {
		return verifyValidationError(t, issue.Validate(), expectedField)
	}
}

// TestLessonValidationReturnsTypedError tests Lesson validation returns ErrValidation.
// **Validates: Requirement 9.3**
func TestLessonValidationReturnsTypedError(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	addLessonValidationProperty(t, properties, "title", genLessonWithEmptyTitle())
	addLessonValidationProperty(t, properties, "symptom", genLessonWithEmptySymptom())
	addLessonValidationProperty(t, properties, "rootCause", genLessonWithEmptyRootCause())
	addLessonValidationProperty(t, properties, "fix", genLessonWithEmptyFix())

	properties.TestingRun(t)
}

// addLessonValidationProperty adds a property for Lesson validation.
func addLessonValidationProperty(t *testing.T, props *gopter.Properties, field string, generator gopter.Gen) {
	props.Property("Lesson validation returns ErrValidation for empty "+field, prop.ForAll(
		createLessonValidationVerifier(t, field),
		generator,
	))
}

// createLessonValidationVerifier creates a verifier for Lesson validation.
func createLessonValidationVerifier(t *testing.T, expectedField string) func(Lesson) bool {
	return func(lesson Lesson) bool {
		return verifyValidationError(t, lesson.Validate(), expectedField)
	}
}

// verifyValidationError checks that an error is an ErrValidation with expected field.
func verifyValidationError(t *testing.T, err error, expectedField string) bool {
	if err == nil {
		t.Logf("Expected validation error for %s", expectedField)
		return false
	}

	var validationErr *ErrValidation
	if !errors.As(err, &validationErr) {
		t.Logf("Expected ErrValidation, got %T: %v", err, err)
		return false
	}

	if validationErr.Field != expectedField {
		t.Logf("Expected field %q, got %q", expectedField, validationErr.Field)
		return false
	}

	return true
}

// TestRandomStringNoPanic tests random strings don't cause panics.
// **Validates: Requirements 9.1, 9.2**
func TestRandomStringNoPanic(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 200

	properties := gopter.NewProperties(parameters)

	properties.Property("Random strings don't panic JSON parsing", prop.ForAll(
		verifyJSONParsingNoPanic,
		gen.AnyString(),
	))

	properties.Property("Random strings don't panic Markdown parsing", prop.ForAll(
		verifyMarkdownParsingNoPanic,
		gen.AnyString(),
	))

	properties.Property("Random strings don't panic ParseLessonsFile", prop.ForAll(
		verifyLessonsFileParsingNoPanic,
		gen.AnyString(),
	))

	properties.TestingRun(t)
}

// verifyJSONParsingNoPanic verifies JSON parsing doesn't panic.
func verifyJSONParsingNoPanic(randomStr string) bool {
	var data SessionData
	_ = json.Unmarshal([]byte(randomStr), &data)

	return true
}

// verifyMarkdownParsingNoPanic verifies Markdown parsing doesn't panic.
func verifyMarkdownParsingNoPanic(randomStr string) bool {
	_, _ = FromMarkdown(randomStr)

	return true
}

// verifyLessonsFileParsingNoPanic verifies lessons file parsing doesn't panic.
func verifyLessonsFileParsingNoPanic(randomStr string) bool {
	_, _ = ParseLessonsFile(randomStr)

	return true
}

// --- Generator Functions ---

// genMalformedJSON generates malformed JSON strings that should fail parsing.
func genMalformedJSON() gopter.Gen {
	return gen.OneGenOf(
		genTruncatedJSON(),
		genInvalidJSONSyntax(),
		genWrongTypeJSON(),
		genCompletelyInvalidJSON(),
		genRandomJSONGarbage(),
	)
}

// genTruncatedJSON generates truncated JSON strings.
func genTruncatedJSON() gopter.Gen {
	return gen.OneConstOf(
		`{"sessionID": "test"`,
		`{"issues": [`,
		`{"sessionID": "test", "issues": [{"title": "incomplete"`,
	)
}

// genInvalidJSONSyntax generates JSON with invalid syntax.
func genInvalidJSONSyntax() gopter.Gen {
	return gen.OneConstOf(
		`{sessionID: "test"}`,
		`{"sessionID": test}`,
		`{"sessionID": "test",}`,
		`{"sessionID": "test" "repoKey": "x"}`,
	)
}

// genWrongTypeJSON generates JSON with wrong types.
func genWrongTypeJSON() gopter.Gen {
	return gen.OneConstOf(
		`{"sessionID": 123}`,
		`{"issues": "not an array"}`,
		`{"createdAt": "not a timestamp"}`,
	)
}

// genCompletelyInvalidJSON generates completely invalid JSON.
func genCompletelyInvalidJSON() gopter.Gen {
	return gen.OneConstOf(
		`not json at all`,
		`<xml>not json</xml>`,
		`{incomplete`,
	)
}

// genRandomJSONGarbage generates random strings with JSON-like characters.
func genRandomJSONGarbage() gopter.Gen {
	jsonChars := `{}[]":,0123456789abcdefghijklmnopqrstuvwxyz `

	return gen.IntRange(10, 100).FlatMap(
		func(length interface{}) gopter.Gen {
			targetLen := length.(int)
			return gen.SliceOfN(targetLen, gen.IntRange(0, len(jsonChars)-1)).Map(
				func(indices []int) string {
					return buildStringFromIndices(indices, jsonChars)
				},
			)
		},
		reflect.TypeOf(""),
	)
}

// buildStringFromIndices builds a string from character indices.
func buildStringFromIndices(indices []int, chars string) string {
	result := make([]byte, len(indices))
	for i, idx := range indices {
		result[i] = chars[idx]
	}

	return string(result)
}

// genMalformedMarkdown generates malformed Markdown that should fail parsing.
func genMalformedMarkdown() gopter.Gen {
	return gen.OneGenOf(
		genMissingSectionsMarkdown(),
		genMissingTitleMarkdown(),
		genEmptyMarkdown(),
		genMalformedFixMarkdown(),
		genRandomMarkdownGarbage(),
	)
}

// genMissingSectionsMarkdown generates Markdown missing required sections.
func genMissingSectionsMarkdown() gopter.Gen {
	return gen.OneConstOf(
		`## Title Only`,
		"## Title\n**Symptom**: Has symptom only",
		"## Title\n**Symptom**: Has symptom\n**Root Cause**: Has root cause",
	)
}

// genMissingTitleMarkdown generates Markdown missing the title.
func genMissingTitleMarkdown() gopter.Gen {
	return gen.Const("**Symptom**: No title\n**Root Cause**: Some cause\n**Fix**:\n1. Step one")
}

// genEmptyMarkdown generates empty or whitespace-only Markdown.
func genEmptyMarkdown() gopter.Gen {
	return gen.OneConstOf(``, `   `, "\n")
}

// genMalformedFixMarkdown generates Markdown with malformed fix section.
func genMalformedFixMarkdown() gopter.Gen {
	return gen.Const("## Title\n**Symptom**: Symptom\n**Root Cause**: Cause\n**Fix**:")
}

// genMalformedMarkdownWithTitle generates malformed Markdown with a title.
func genMalformedMarkdownWithTitle() gopter.Gen {
	return gen.OneConstOf(
		"## Valid Title\n**Symptom**: Has symptom only",
		"## Valid Title\n**Symptom**: Has symptom\n**Root Cause**: Has root cause",
		"## Valid Title\n**Symptom**: Has symptom\n**Root Cause**: Has root cause\n**Fix**:",
		"## Valid Title\n**Root Cause**: Missing symptom\n**Fix**:\n1. Step one",
		"## Valid Title\n**Symptom**: Missing root cause\n**Fix**:\n1. Step one",
	)
}

// genRandomMarkdownGarbage generates random strings with Markdown-like characters.
func genRandomMarkdownGarbage() gopter.Gen {
	mdChars := `#*:_-[]()` + "abcdefghijklmnopqrstuvwxyz0123456789 \n"

	return gen.IntRange(10, 100).FlatMap(
		func(length interface{}) gopter.Gen {
			targetLen := length.(int)
			return gen.SliceOfN(targetLen, gen.IntRange(0, len(mdChars)-1)).Map(
				func(indices []int) string {
					return buildStringFromIndices(indices, mdChars)
				},
			)
		},
		reflect.TypeOf(""),
	)
}

// genIssueWithEmptyTitle generates Issues with empty title.
func genIssueWithEmptyTitle() gopter.Gen {
	return genIssueWithEmptyField("title")
}

// genIssueWithEmptySymptom generates Issues with empty symptom.
func genIssueWithEmptySymptom() gopter.Gen {
	return genIssueWithEmptyField("symptom")
}

// genIssueWithEmptyRootCause generates Issues with empty rootCause.
func genIssueWithEmptyRootCause() gopter.Gen {
	return genIssueWithEmptyField("rootCause")
}

// genIssueWithEmptyFixSteps generates Issues with empty fixSteps.
func genIssueWithEmptyFixSteps() gopter.Gen {
	return genIssueWithEmptyField("fixSteps")
}

// genIssueWithEmptyField generates an Issue with a specific empty field.
func genIssueWithEmptyField(fieldName string) gopter.Gen {
	return gopter.CombineGens(
		genNonEmptyAlphaString(1, MaxTitleLength),
		genNonEmptyAlphaString(1, MaxSymptomLength),
		genNonEmptyAlphaString(1, MaxRootCauseLength),
		genFixSteps(),
		genFiles(),
		genCommands(),
		genTime(),
		genTime(),
	).Map(func(values []interface{}) Issue {
		return buildIssueWithEmptyField(values, fieldName)
	})
}

// buildIssueWithEmptyField builds an Issue with one empty field.
func buildIssueWithEmptyField(values []interface{}, emptyField string) Issue {
	issue := Issue{
		Title:     values[0].(string),
		Symptom:   values[1].(string),
		RootCause: values[2].(string),
		FixSteps:  values[3].([]string),
		Files:     values[4].([]string),
		Commands:  values[5].([]string),
		CreatedAt: values[6].(time.Time),
		UpdatedAt: values[7].(time.Time),
	}

	switch emptyField {
	case "title":
		issue.Title = ""
	case "symptom":
		issue.Symptom = ""
	case "rootCause":
		issue.RootCause = ""
	case "fixSteps":
		issue.FixSteps = []string{}
	}

	return issue
}

// genLessonWithEmptyTitle generates Lessons with empty title.
func genLessonWithEmptyTitle() gopter.Gen {
	return genLessonWithField("title")
}

// genLessonWithEmptySymptom generates Lessons with empty symptom.
func genLessonWithEmptySymptom() gopter.Gen {
	return genLessonWithField("symptom")
}

// genLessonWithEmptyRootCause generates Lessons with empty rootCause.
func genLessonWithEmptyRootCause() gopter.Gen {
	return genLessonWithField("rootCause")
}

// genLessonWithEmptyFix generates Lessons with empty fix.
func genLessonWithEmptyFix() gopter.Gen {
	return genLessonWithField("fix")
}

// genLessonWithField generates a Lesson with a specific empty field.
func genLessonWithField(emptyField string) gopter.Gen {
	return gopter.CombineGens(
		genNonEmptyAlphaString(1, MaxTitleLength),
		genNonEmptyAlphaString(1, MaxSymptomLength),
		genNonEmptyAlphaString(1, MaxRootCauseLength),
		genLessonFix(),
		genFiles(),
	).Map(func(values []interface{}) Lesson {
		return buildLessonWithEmptyField(values, emptyField)
	})
}

// buildLessonWithEmptyField builds a Lesson with one empty field.
func buildLessonWithEmptyField(values []interface{}, emptyField string) Lesson {
	lesson := Lesson{
		Title:     values[0].(string),
		Symptom:   values[1].(string),
		RootCause: values[2].(string),
		Fix:       values[3].([]string),
		Files:     values[4].([]string),
	}

	switch emptyField {
	case "title":
		lesson.Title = ""
	case "symptom":
		lesson.Symptom = ""
	case "rootCause":
		lesson.RootCause = ""
	case "fix":
		lesson.Fix = []string{}
	}

	return lesson
}

// genLessonFix generates a valid slice of fix steps for lessons.
func genLessonFix() gopter.Gen {
	return gen.SliceOfN(
		MaxFixSteps,
		gen.AlphaString().SuchThat(func(s string) bool {
			return len(s) <= MaxFixStepLength
		}),
	).SuchThat(func(steps []string) bool {
		return len(steps) >= 1 && len(steps) <= MaxFixSteps
	})
}

// writeMalformedFile writes content to a file, creating directories as needed.
func writeMalformedFile(path, content string) error {
	dir := path[:strings.LastIndex(path, "/")]
	if err := createDir(dir); err != nil {
		return err
	}

	return atomicWrite(path, []byte(content), 0o600)
}

// createDir creates a directory if it doesn't exist.
func createDir(dir string) error {
	return os.MkdirAll(dir, 0o700)
}
