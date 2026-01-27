//go:build property

// Package cli provides CLI adapter implementations for command handlers.
// This file contains property-based tests for CLI handlers.
package cli

import (
	"testing"

	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/container"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// Feature: clean-12factor-refactor, Property 6: CLI Argument Translation
// For any valid CLI argument combination, the handler SHALL produce a valid
// use case input structure with all required fields populated from the arguments.
//
// **Validates: Requirements 5.1**

// Feature: clean-12factor-refactor, Property 7: CLI Result Translation
// For any use case output, the handler SHALL produce CLI output that includes
// all relevant information from the result without exposing internal details.
//
// **Validates: Requirements 5.2**

// Feature: clean-12factor-refactor, Property 8: CLI Error Translation
// For any domain error type (ValidationError, NotFoundError, CapacityError),
// the handler SHALL produce a user-friendly error message that describes the
// problem without exposing stack traces or internal details.
//
// **Validates: Requirements 5.5**

// =============================================================================
// Property 6: CLI Argument Translation Tests
// =============================================================================

// TestStartArgsTranslationProperty tests that StartArgs are correctly translated
// to StartInput for the use case.
func TestStartArgsTranslationProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	handler := &StartHandler{}

	// Feature: clean-12factor-refactor, Property 6: CLI Argument Translation
	// Property: StartArgs name field is preserved in StartInput
	// **Validates: Requirements 5.1** - CLI handlers translate CLI arguments to use case input
	properties.Property("start args name is preserved in input", prop.ForAll(
		func(args StartArgs) bool {
			input := handler.mapArgsToInput(args)
			return input.Name == args.Name
		},
		genStartArgs(),
	))

	// Feature: clean-12factor-refactor, Property 6: CLI Argument Translation
	// Property: StartArgs image field is preserved in StartInput
	// **Validates: Requirements 5.1** - CLI handlers translate CLI arguments to use case input
	properties.Property("start args image is preserved in input", prop.ForAll(
		func(args StartArgs) bool {
			input := handler.mapArgsToInput(args)
			return input.Image == args.Image
		},
		genStartArgs(),
	))

	// Feature: clean-12factor-refactor, Property 6: CLI Argument Translation
	// Property: StartArgs mode field is preserved in StartInput
	// **Validates: Requirements 5.1** - CLI handlers translate CLI arguments to use case input
	properties.Property("start args mode is preserved in input", prop.ForAll(
		func(args StartArgs) bool {
			input := handler.mapArgsToInput(args)
			return input.Mode == args.Mode
		},
		genStartArgs(),
	))

	// Feature: clean-12factor-refactor, Property 6: CLI Argument Translation
	// Property: StartArgs detached field is preserved in StartInput
	// **Validates: Requirements 5.1** - CLI handlers translate CLI arguments to use case input
	properties.Property("start args detached is preserved in input", prop.ForAll(
		func(args StartArgs) bool {
			input := handler.mapArgsToInput(args)
			return input.Detached == args.Detached
		},
		genStartArgs(),
	))

	// Feature: clean-12factor-refactor, Property 6: CLI Argument Translation
	// Property: StartArgs UID/GID fields are preserved in StartInput
	// **Validates: Requirements 5.1** - CLI handlers translate CLI arguments to use case input
	properties.Property("start args uid/gid are preserved in input", prop.ForAll(
		func(args StartArgs) bool {
			input := handler.mapArgsToInput(args)
			return input.UID == args.UID && input.GID == args.GID
		},
		genStartArgs(),
	))

	properties.TestingRun(t)
}

// TestStopArgsTranslationProperty tests that StopArgs are correctly translated
// to StopInput for the use case.
func TestStopArgsTranslationProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	handler := &StopHandler{}

	// Feature: clean-12factor-refactor, Property 6: CLI Argument Translation
	// Property: StopArgs ID field is preserved in StopInput
	// **Validates: Requirements 5.1** - CLI handlers translate CLI arguments to use case input
	properties.Property("stop args id is preserved in input", prop.ForAll(
		func(args StopArgs) bool {
			input := handler.mapArgsToInput(args)
			return input.ID == args.ID
		},
		genStopArgs(),
	))

	// Feature: clean-12factor-refactor, Property 6: CLI Argument Translation
	// Property: StopArgs timeout field is preserved in StopInput
	// **Validates: Requirements 5.1** - CLI handlers translate CLI arguments to use case input
	properties.Property("stop args timeout is preserved in input", prop.ForAll(
		func(args StopArgs) bool {
			input := handler.mapArgsToInput(args)
			return input.Timeout == args.Timeout
		},
		genStopArgs(),
	))

	// Feature: clean-12factor-refactor, Property 6: CLI Argument Translation
	// Property: StopArgs force field is preserved in StopInput
	// **Validates: Requirements 5.1** - CLI handlers translate CLI arguments to use case input
	properties.Property("stop args force is preserved in input", prop.ForAll(
		func(args StopArgs) bool {
			input := handler.mapArgsToInput(args)
			return input.Force == args.Force
		},
		genStopArgs(),
	))

	properties.TestingRun(t)
}

// TestStatusArgsTranslationProperty tests that StatusArgs are correctly translated
// to ListInput for the use case.
func TestStatusArgsTranslationProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	handler := &StatusHandler{}

	// Feature: clean-12factor-refactor, Property 6: CLI Argument Translation
	// Property: StatusArgs all field is preserved in ListInput
	// **Validates: Requirements 5.1** - CLI handlers translate CLI arguments to use case input
	properties.Property("status args all is preserved in input", prop.ForAll(
		func(args StatusArgs) bool {
			input := handler.mapArgsToInput(args)
			return input.All == args.All
		},
		genStatusArgs(),
	))

	properties.TestingRun(t)
}

// =============================================================================
// Property 7: CLI Result Translation Tests
// =============================================================================

// TestStartResultTranslationProperty tests that StartOutput is correctly translated
// to StartResult for CLI output.
func TestStartResultTranslationProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	handler := &StartHandler{}

	// Feature: clean-12factor-refactor, Property 7: CLI Result Translation
	// Property: StartOutput container ID is preserved in StartResult
	// **Validates: Requirements 5.2** - CLI handlers translate use case output to CLI output
	properties.Property("start output container id is preserved in result", prop.ForAll(
		func(output *container.StartOutput) bool {
			result := handler.mapOutputToResult(output)
			return result.ContainerID == output.ContainerID
		},
		genStartOutput(),
	))

	// Feature: clean-12factor-refactor, Property 7: CLI Result Translation
	// Property: StartOutput isNew flag is preserved in StartResult
	// **Validates: Requirements 5.2** - CLI handlers translate use case output to CLI output
	properties.Property("start output isNew is preserved in result", prop.ForAll(
		func(output *container.StartOutput) bool {
			result := handler.mapOutputToResult(output)
			return result.IsNew == output.IsNew
		},
		genStartOutput(),
	))

	// Feature: clean-12factor-refactor, Property 7: CLI Result Translation
	// Property: StartOutput container name is extracted to StartResult
	// **Validates: Requirements 5.2** - CLI handlers translate use case output to CLI output
	properties.Property("start output container name is extracted to result", prop.ForAll(
		func(output *container.StartOutput) bool {
			result := handler.mapOutputToResult(output)
			if output.Container == nil {
				return result.ContainerName == ""
			}
			return result.ContainerName == output.Container.Name
		},
		genStartOutput(),
	))

	// Feature: clean-12factor-refactor, Property 7: CLI Result Translation
	// Property: StartOutput running state is correctly derived in StartResult
	// **Validates: Requirements 5.2** - CLI handlers translate use case output to CLI output
	properties.Property("start output running state is correctly derived", prop.ForAll(
		func(output *container.StartOutput) bool {
			result := handler.mapOutputToResult(output)
			if output.Container == nil {
				return !result.IsRunning
			}
			return result.IsRunning == output.Container.IsRunning()
		},
		genStartOutput(),
	))

	properties.TestingRun(t)
}

// TestStopResultTranslationProperty tests that StopOutput is correctly translated
// to StopResult for CLI output.
func TestStopResultTranslationProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	handler := &StopHandler{}

	// Feature: clean-12factor-refactor, Property 7: CLI Result Translation
	// Property: StopOutput stopped flag is preserved in StopResult
	// **Validates: Requirements 5.2** - CLI handlers translate use case output to CLI output
	properties.Property("stop output stopped is preserved in result", prop.ForAll(
		func(output *container.StopOutput) bool {
			result := handler.mapOutputToResult(output)
			return result.Stopped == output.Stopped
		},
		genStopOutput(),
	))

	// Feature: clean-12factor-refactor, Property 7: CLI Result Translation
	// Property: StopOutput container ID is extracted to StopResult
	// **Validates: Requirements 5.2** - CLI handlers translate use case output to CLI output
	properties.Property("stop output container id is extracted to result", prop.ForAll(
		func(output *container.StopOutput) bool {
			result := handler.mapOutputToResult(output)
			if output.Container == nil {
				return result.ContainerID == ""
			}
			return result.ContainerID == output.Container.ID
		},
		genStopOutput(),
	))

	// Feature: clean-12factor-refactor, Property 7: CLI Result Translation
	// Property: StopOutput container name is extracted to StopResult
	// **Validates: Requirements 5.2** - CLI handlers translate use case output to CLI output
	properties.Property("stop output container name is extracted to result", prop.ForAll(
		func(output *container.StopOutput) bool {
			result := handler.mapOutputToResult(output)
			if output.Container == nil {
				return result.ContainerName == ""
			}
			return result.ContainerName == output.Container.Name
		},
		genStopOutput(),
	))

	properties.TestingRun(t)
}

// TestStatusResultTranslationProperty tests that ListOutput is correctly translated
// to StatusResult for CLI output.
func TestStatusResultTranslationProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	handler := &StatusHandler{}

	// Feature: clean-12factor-refactor, Property 7: CLI Result Translation
	// Property: ListOutput container count is preserved in StatusResult
	// **Validates: Requirements 5.2** - CLI handlers translate use case output to CLI output
	properties.Property("list output container count is preserved in result", prop.ForAll(
		func(output *container.ListOutput) bool {
			result := handler.mapOutputToResult(output)
			return len(result.Containers) == len(output.Containers)
		},
		genListOutput(),
	))

	// Feature: clean-12factor-refactor, Property 7: CLI Result Translation
	// Property: ListOutput container IDs are preserved in StatusResult
	// **Validates: Requirements 5.2** - CLI handlers translate use case output to CLI output
	properties.Property("list output container ids are preserved in result", prop.ForAll(
		func(output *container.ListOutput) bool {
			result := handler.mapOutputToResult(output)
			for i, c := range output.Containers {
				if result.Containers[i].ID != c.ID {
					return false
				}
			}
			return true
		},
		genListOutput(),
	))

	// Feature: clean-12factor-refactor, Property 7: CLI Result Translation
	// Property: ListOutput container names are preserved in StatusResult
	// **Validates: Requirements 5.2** - CLI handlers translate use case output to CLI output
	properties.Property("list output container names are preserved in result", prop.ForAll(
		func(output *container.ListOutput) bool {
			result := handler.mapOutputToResult(output)
			for i, c := range output.Containers {
				if result.Containers[i].Name != c.Name {
					return false
				}
			}
			return true
		},
		genListOutput(),
	))

	// Feature: clean-12factor-refactor, Property 7: CLI Result Translation
	// Property: ListOutput container running states are correctly derived
	// **Validates: Requirements 5.2** - CLI handlers translate use case output to CLI output
	properties.Property("list output running states are correctly derived", prop.ForAll(
		func(output *container.ListOutput) bool {
			result := handler.mapOutputToResult(output)
			for i, c := range output.Containers {
				if result.Containers[i].IsRunning != c.IsRunning() {
					return false
				}
			}
			return true
		},
		genListOutput(),
	))

	properties.TestingRun(t)
}

// =============================================================================
// Property 8: CLI Error Translation Tests
// =============================================================================

// TestErrorTranslationProperty tests that domain errors are correctly translated
// to user-friendly messages.
func TestErrorTranslationProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	translator := NewErrorTranslator()

	// Feature: clean-12factor-refactor, Property 8: CLI Error Translation
	// Property: ValidationError produces non-empty user-friendly message
	// **Validates: Requirements 5.5** - CLI handlers translate domain errors to user-friendly messages
	properties.Property("validation error produces non-empty message", prop.ForAll(
		func(field, message string) bool {
			err := &entities.ValidationError{Field: field, Message: message}
			result := translator.Translate(err)
			return result != "" && len(result) > 0
		},
		genFieldName(),
		genNonEmptyString(),
	))

	// Feature: clean-12factor-refactor, Property 8: CLI Error Translation
	// Property: ValidationError message starts with "Error:"
	// **Validates: Requirements 5.5** - CLI handlers translate domain errors to user-friendly messages
	properties.Property("validation error message starts with Error prefix", prop.ForAll(
		func(field, message string) bool {
			err := &entities.ValidationError{Field: field, Message: message}
			result := translator.Translate(err)
			return len(result) >= 6 && result[:6] == "Error:"
		},
		genFieldName(),
		genNonEmptyString(),
	))

	// Feature: clean-12factor-refactor, Property 8: CLI Error Translation
	// Property: NotFoundError produces non-empty user-friendly message
	// **Validates: Requirements 5.5** - CLI handlers translate domain errors to user-friendly messages
	properties.Property("not found error produces non-empty message", prop.ForAll(
		func(title string) bool {
			err := &entities.NotFoundError{Title: title}
			result := translator.Translate(err)
			return result != "" && len(result) > 0
		},
		gen.AnyString(),
	))

	// Feature: clean-12factor-refactor, Property 8: CLI Error Translation
	// Property: NotFoundError message contains the title
	// **Validates: Requirements 5.5** - CLI handlers translate domain errors to user-friendly messages
	properties.Property("not found error message contains title", prop.ForAll(
		func(title string) bool {
			err := &entities.NotFoundError{Title: title}
			result := translator.Translate(err)
			return containsSubstring(result, title)
		},
		genNonEmptyString(),
	))

	// Feature: clean-12factor-refactor, Property 8: CLI Error Translation
	// Property: CapacityError produces non-empty user-friendly message
	// **Validates: Requirements 5.5** - CLI handlers translate domain errors to user-friendly messages
	properties.Property("capacity error produces non-empty message", prop.ForAll(
		func(store string, current, maximum int) bool {
			err := &entities.CapacityError{Store: store, Current: current, Maximum: maximum}
			result := translator.Translate(err)
			return result != "" && len(result) > 0
		},
		genStoreName(),
		gen.IntRange(0, 100),
		gen.IntRange(1, 100),
	))

	// Feature: clean-12factor-refactor, Property 8: CLI Error Translation
	// Property: CapacityError message starts with "Error:"
	// **Validates: Requirements 5.5** - CLI handlers translate domain errors to user-friendly messages
	properties.Property("capacity error message starts with Error prefix", prop.ForAll(
		func(store string, current, maximum int) bool {
			err := &entities.CapacityError{Store: store, Current: current, Maximum: maximum}
			result := translator.Translate(err)
			return len(result) >= 6 && result[:6] == "Error:"
		},
		genStoreName(),
		gen.IntRange(0, 100),
		gen.IntRange(1, 100),
	))

	properties.TestingRun(t)
}

// TestErrorTranslationNoStackTracesProperty tests that error messages don't expose
// internal implementation details like stack traces.
func TestErrorTranslationNoStackTracesProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	translator := NewErrorTranslator()

	// Feature: clean-12factor-refactor, Property 8: CLI Error Translation
	// Property: Error messages don't contain stack trace indicators
	// **Validates: Requirements 5.5** - CLI handlers translate domain errors to user-friendly messages
	properties.Property("error messages don't contain stack traces", prop.ForAll(
		func(field, message string) bool {
			err := &entities.ValidationError{Field: field, Message: message}
			result := translator.Translate(err)
			// Check for common stack trace indicators
			stackIndicators := []string{
				"goroutine",
				".go:",
				"panic:",
				"runtime.",
				"0x",
			}
			for _, indicator := range stackIndicators {
				if containsSubstring(result, indicator) {
					return false
				}
			}
			return true
		},
		genFieldName(),
		genNonEmptyString(),
	))

	// Feature: clean-12factor-refactor, Property 8: CLI Error Translation
	// Property: Error messages don't expose internal package paths
	// **Validates: Requirements 5.5** - CLI handlers translate domain errors to user-friendly messages
	properties.Property("error messages don't expose internal paths", prop.ForAll(
		func(title string) bool {
			err := &entities.NotFoundError{Title: title}
			result := translator.Translate(err)
			// Check for internal path indicators
			pathIndicators := []string{
				"internal/",
				"github.com/",
				"/adapters/",
				"/usecases/",
				"/entities/",
			}
			for _, indicator := range pathIndicators {
				if containsSubstring(result, indicator) {
					return false
				}
			}
			return true
		},
		gen.AnyString(),
	))

	properties.TestingRun(t)
}

// TestNilErrorTranslationProperty tests that nil errors are handled correctly.
func TestNilErrorTranslationProperty(t *testing.T) {
	t.Parallel()

	translator := NewErrorTranslator()

	// Feature: clean-12factor-refactor, Property 8: CLI Error Translation
	// Property: Nil error produces empty string
	// **Validates: Requirements 5.5** - CLI handlers translate domain errors to user-friendly messages
	result := translator.Translate(nil)
	if result != "" {
		t.Errorf("expected empty string for nil error, got %q", result)
	}
}

// =============================================================================
// Generator Functions
// =============================================================================

// genStartArgs generates random StartArgs for property testing.
func genStartArgs() gopter.Gen {
	return gopter.CombineGens(
		gen.AnyString(), // Name
		gen.AnyString(), // Image
		gen.OneConstOf(entities.ContainerModeProd, entities.ContainerModeDev), // Mode
		gen.Bool(),             // Detached
		gen.AnyString(),        // WorkDir
		gen.AnyString(),        // User
		gen.IntRange(0, 65535), // UID
		gen.IntRange(0, 65535), // GID
	).Map(func(values []interface{}) StartArgs {
		return StartArgs{
			Name:     values[0].(string),
			Image:    values[1].(string),
			Mode:     values[2].(entities.ContainerMode),
			Detached: values[3].(bool),
			WorkDir:  values[4].(string),
			User:     values[5].(string),
			UID:      values[6].(int),
			GID:      values[7].(int),
			EnvVars:  make(map[string]string),
			Mounts:   []entities.MountMapping{},
			Ports:    []entities.PortMapping{},
		}
	})
}

// genStopArgs generates random StopArgs for property testing.
func genStopArgs() gopter.Gen {
	return gopter.CombineGens(
		gen.AnyString(),      // ID
		gen.IntRange(0, 300), // Timeout
		gen.Bool(),           // Force
	).Map(func(values []interface{}) StopArgs {
		return StopArgs{
			ID:      values[0].(string),
			Timeout: values[1].(int),
			Force:   values[2].(bool),
		}
	})
}

// genStatusArgs generates random StatusArgs for property testing.
func genStatusArgs() gopter.Gen {
	return gen.Bool().Map(func(all bool) StatusArgs {
		return StatusArgs{All: all}
	})
}

// genContainerState generates random container states.
func genContainerState() gopter.Gen {
	return gen.OneConstOf(
		entities.ContainerStateCreated,
		entities.ContainerStateRunning,
		entities.ContainerStatePaused,
		entities.ContainerStateStopped,
		entities.ContainerStateExited,
		entities.ContainerStateRemoving,
	)
}

// genContainerMode generates random container modes.
func genContainerMode() gopter.Gen {
	return gen.OneConstOf(
		entities.ContainerModeProd,
		entities.ContainerModeDev,
	)
}

// genContainer generates random Container entities for property testing.
func genContainer() gopter.Gen {
	return gopter.CombineGens(
		gen.AnyString(),     // ID
		gen.AnyString(),     // Name
		gen.AnyString(),     // Image
		genContainerState(), // State
		genContainerMode(),  // Mode
	).Map(func(values []interface{}) entities.Container {
		return entities.Container{
			ID:    values[0].(string),
			Name:  values[1].(string),
			Image: values[2].(string),
			State: values[3].(entities.ContainerState),
			Mode:  values[4].(entities.ContainerMode),
		}
	})
}

// genStartOutput generates random StartOutput for property testing.
func genStartOutput() gopter.Gen {
	return gopter.CombineGens(
		gen.AnyString(), // ContainerID
		gen.Bool(),      // IsNew
		gen.Bool(),      // hasContainer (whether Container is nil or not)
		genContainer(),  // Container
	).Map(func(values []interface{}) *container.StartOutput {
		output := &container.StartOutput{
			ContainerID: values[0].(string),
			IsNew:       values[1].(bool),
		}
		if values[2].(bool) {
			c := values[3].(entities.Container)
			output.Container = &c
		}
		return output
	})
}

// genStopOutput generates random StopOutput for property testing.
func genStopOutput() gopter.Gen {
	return gopter.CombineGens(
		gen.Bool(),     // Stopped
		gen.Bool(),     // hasContainer (whether Container is nil or not)
		genContainer(), // Container
	).Map(func(values []interface{}) *container.StopOutput {
		output := &container.StopOutput{
			Stopped: values[0].(bool),
		}
		if values[1].(bool) {
			c := values[2].(entities.Container)
			output.Container = &c
		}
		return output
	})
}

// genListOutput generates random ListOutput for property testing.
func genListOutput() gopter.Gen {
	return gen.SliceOfN(5, genContainer()).Map(func(containers []entities.Container) *container.ListOutput {
		return &container.ListOutput{
			Containers: containers,
		}
	})
}

// genFieldName generates valid field names for ValidationError testing.
func genFieldName() gopter.Gen {
	return gen.OneConstOf(
		"title",
		"symptom",
		"rootCause",
		"fix",
		"files",
		"commands",
		"name",
		"image",
		"id",
	)
}

// genStoreName generates valid store names for CapacityError testing.
func genStoreName() gopter.Gen {
	return gen.OneConstOf(
		"session",
		"lessons",
		"cache",
		"memory",
	)
}

// genNonEmptyString generates non-empty strings for testing.
func genNonEmptyString() gopter.Gen {
	return gen.AnyString().SuchThat(func(s string) bool {
		return s != ""
	})
}

// containsSubstring checks if a string contains a substring.
func containsSubstring(s, substr string) bool {
	if len(substr) == 0 {
		return true
	}
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
