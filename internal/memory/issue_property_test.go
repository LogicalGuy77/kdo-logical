//go:build property

package memory

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: operational-memory, Property 1: Issue JSON Round-Trip**
// **Validates: Requirements 10.1, 10.3**
//
// Property: For any valid Issue object, serializing to JSON then deserializing
// SHALL produce an equivalent object with all fields preserved exactly.
func TestIssueJSONRoundTrip(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("JSON round-trip preserves Issue", prop.ForAll(
		func(issue Issue) bool {
			// Serialize to JSON
			data, err := json.Marshal(issue)
			if err != nil {
				t.Logf("Marshal error: %v", err)
				return false
			}

			// Deserialize from JSON
			var restored Issue
			if err := json.Unmarshal(data, &restored); err != nil {
				t.Logf("Unmarshal error: %v", err)
				return false
			}

			// Compare using Equal method
			return issue.Equal(restored)
		},
		genValidIssue(),
	))

	properties.TestingRun(t)
}

// genValidIssue generates valid Issue objects for property testing.
// Generates issues that satisfy all validation constraints.
func genValidIssue() gopter.Gen {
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
		return Issue{
			Title:     values[0].(string),
			Symptom:   values[1].(string),
			RootCause: values[2].(string),
			FixSteps:  values[3].([]string),
			Files:     values[4].([]string),
			Commands:  values[5].([]string),
			CreatedAt: values[6].(time.Time),
			UpdatedAt: values[7].(time.Time),
		}
	})
}

// genNonEmptyAlphaString generates non-empty alphanumeric strings within length bounds.
func genNonEmptyAlphaString(minLen, maxLen int) gopter.Gen {
	return gen.AlphaString().SuchThat(func(s string) bool {
		return len(s) >= minLen && len(s) <= maxLen
	})
}

// genFixSteps generates a valid slice of fix steps (1-6 items, each <= 200 chars).
func genFixSteps() gopter.Gen {
	return gen.SliceOfN(
		MaxFixSteps,
		gen.AlphaString().SuchThat(func(s string) bool {
			return len(s) <= MaxFixStepLength
		}),
	).SuchThat(func(steps []string) bool {
		return len(steps) >= 1 && len(steps) <= MaxFixSteps
	})
}

// genFiles generates a valid slice of file paths (0-10 items).
func genFiles() gopter.Gen {
	return gen.SliceOfN(
		MaxFiles,
		gen.AlphaString(),
	)
}

// genCommands generates a valid slice of commands (0-5 items, each <= 200 chars).
func genCommands() gopter.Gen {
	return gen.SliceOfN(
		MaxCommands,
		gen.AlphaString().SuchThat(func(s string) bool {
			return len(s) <= MaxCommandLength
		}),
	)
}

// genTime generates valid time.Time values for JSON serialization.
// Uses Unix timestamps to ensure consistent round-trip behavior.
func genTime() gopter.Gen {
	return gen.Int64Range(0, 2000000000).Map(func(unix int64) time.Time {
		return time.Unix(unix, 0).UTC()
	})
}

// TestIssueJSONRoundTripWithStruct uses gen.Struct for alternative generation approach.
func TestIssueJSONRoundTripWithStruct(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("JSON round-trip preserves Issue (struct gen)", prop.ForAll(
		func(issue Issue) bool {
			// Serialize to JSON
			data, err := json.Marshal(issue)
			if err != nil {
				return false
			}

			// Deserialize from JSON
			var restored Issue
			if err := json.Unmarshal(data, &restored); err != nil {
				return false
			}

			// Compare using Equal method
			return issue.Equal(restored)
		},
		genValidIssueStruct(),
	))

	properties.TestingRun(t)
}

// genValidIssueStruct generates valid Issue objects using gen.Struct.
func genValidIssueStruct() gopter.Gen {
	return gen.Struct(reflect.TypeOf(Issue{}), map[string]gopter.Gen{
		"Title": gen.AlphaString().SuchThat(func(s string) bool {
			return s != "" && len(s) <= MaxTitleLength
		}),
		"Symptom": gen.AlphaString().SuchThat(func(s string) bool {
			return s != "" && len(s) <= MaxSymptomLength
		}),
		"RootCause": gen.AlphaString().SuchThat(func(s string) bool {
			return s != "" && len(s) <= MaxRootCauseLength
		}),
		"FixSteps": gen.SliceOfN(MaxFixSteps, gen.AlphaString().SuchThat(func(s string) bool {
			return len(s) <= MaxFixStepLength
		})).SuchThat(func(steps []string) bool {
			return len(steps) >= 1
		}),
		"Files": gen.SliceOfN(MaxFiles, gen.AlphaString()),
		"Commands": gen.SliceOfN(MaxCommands, gen.AlphaString().SuchThat(func(s string) bool {
			return len(s) <= MaxCommandLength
		})),
		"CreatedAt": gen.Int64Range(0, 2000000000).Map(func(unix int64) time.Time {
			return time.Unix(unix, 0).UTC()
		}),
		"UpdatedAt": gen.Int64Range(0, 2000000000).Map(func(unix int64) time.Time {
			return time.Unix(unix, 0).UTC()
		}),
	})
}

// **Feature: operational-memory, Property 3: Issue Field Validation**
// **Validates: Requirements 1.3, 1.4, 1.5, 1.6, 1.7, 1.8**
//
// Property: For any Issue with fields exceeding limits (title > 200 chars,
// symptom > 500 chars, rootCause > 300 chars, fixSteps > 6 items or item > 200 chars,
// files > 10 items, commands > 5 items or item > 200 chars), Issue.Validate()
// SHALL return a validation error.
func TestIssueFieldValidation(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("Issues with title > 200 chars return validation error", prop.ForAll(
		func(issue Issue) bool {
			err := issue.Validate()
			return err != nil
		},
		genIssueWithTitleTooLong(),
	))

	properties.Property("Issues with symptom > 500 chars return validation error", prop.ForAll(
		func(issue Issue) bool {
			err := issue.Validate()
			return err != nil
		},
		genIssueWithSymptomTooLong(),
	))

	properties.Property("Issues with rootCause > 300 chars return validation error", prop.ForAll(
		func(issue Issue) bool {
			err := issue.Validate()
			return err != nil
		},
		genIssueWithRootCauseTooLong(),
	))

	properties.Property("Issues with > 6 fixSteps return validation error", prop.ForAll(
		func(issue Issue) bool {
			err := issue.Validate()
			return err != nil
		},
		genIssueWithTooManyFixSteps(),
	))

	properties.Property("Issues with fixStep item > 200 chars return validation error", prop.ForAll(
		func(issue Issue) bool {
			err := issue.Validate()
			return err != nil
		},
		genIssueWithFixStepTooLong(),
	))

	properties.Property("Issues with > 10 files return validation error", prop.ForAll(
		func(issue Issue) bool {
			err := issue.Validate()
			return err != nil
		},
		genIssueWithTooManyFiles(),
	))

	properties.Property("Issues with > 5 commands return validation error", prop.ForAll(
		func(issue Issue) bool {
			err := issue.Validate()
			return err != nil
		},
		genIssueWithTooManyCommands(),
	))

	properties.Property("Issues with command item > 200 chars return validation error", prop.ForAll(
		func(issue Issue) bool {
			err := issue.Validate()
			return err != nil
		},
		genIssueWithCommandTooLong(),
	))

	properties.TestingRun(t)
}

// genIssueWithTitleTooLong generates Issues with title > 200 characters.
// Validates: Requirement 1.3
func genIssueWithTitleTooLong() gopter.Gen {
	return gopter.CombineGens(
		genStringExceedingLength(MaxTitleLength),
		genNonEmptyAlphaString(1, MaxSymptomLength),
		genNonEmptyAlphaString(1, MaxRootCauseLength),
		genFixSteps(),
		genFiles(),
		genCommands(),
		genTime(),
		genTime(),
	).Map(func(values []interface{}) Issue {
		return Issue{
			Title:     values[0].(string),
			Symptom:   values[1].(string),
			RootCause: values[2].(string),
			FixSteps:  values[3].([]string),
			Files:     values[4].([]string),
			Commands:  values[5].([]string),
			CreatedAt: values[6].(time.Time),
			UpdatedAt: values[7].(time.Time),
		}
	})
}

// genIssueWithSymptomTooLong generates Issues with symptom > 500 characters.
// Validates: Requirement 1.4
func genIssueWithSymptomTooLong() gopter.Gen {
	return gopter.CombineGens(
		genNonEmptyAlphaString(1, MaxTitleLength),
		genStringExceedingLength(MaxSymptomLength),
		genNonEmptyAlphaString(1, MaxRootCauseLength),
		genFixSteps(),
		genFiles(),
		genCommands(),
		genTime(),
		genTime(),
	).Map(func(values []interface{}) Issue {
		return Issue{
			Title:     values[0].(string),
			Symptom:   values[1].(string),
			RootCause: values[2].(string),
			FixSteps:  values[3].([]string),
			Files:     values[4].([]string),
			Commands:  values[5].([]string),
			CreatedAt: values[6].(time.Time),
			UpdatedAt: values[7].(time.Time),
		}
	})
}

// genIssueWithRootCauseTooLong generates Issues with rootCause > 300 characters.
// Validates: Requirement 1.5
func genIssueWithRootCauseTooLong() gopter.Gen {
	return gopter.CombineGens(
		genNonEmptyAlphaString(1, MaxTitleLength),
		genNonEmptyAlphaString(1, MaxSymptomLength),
		genStringExceedingLength(MaxRootCauseLength),
		genFixSteps(),
		genFiles(),
		genCommands(),
		genTime(),
		genTime(),
	).Map(func(values []interface{}) Issue {
		return Issue{
			Title:     values[0].(string),
			Symptom:   values[1].(string),
			RootCause: values[2].(string),
			FixSteps:  values[3].([]string),
			Files:     values[4].([]string),
			Commands:  values[5].([]string),
			CreatedAt: values[6].(time.Time),
			UpdatedAt: values[7].(time.Time),
		}
	})
}

// genIssueWithTooManyFixSteps generates Issues with > 6 fixSteps.
// Validates: Requirement 1.6 (count constraint)
func genIssueWithTooManyFixSteps() gopter.Gen {
	return gopter.CombineGens(
		genNonEmptyAlphaString(1, MaxTitleLength),
		genNonEmptyAlphaString(1, MaxSymptomLength),
		genNonEmptyAlphaString(1, MaxRootCauseLength),
		genSliceExceedingCount(MaxFixSteps, MaxFixStepLength),
		genFiles(),
		genCommands(),
		genTime(),
		genTime(),
	).Map(func(values []interface{}) Issue {
		return Issue{
			Title:     values[0].(string),
			Symptom:   values[1].(string),
			RootCause: values[2].(string),
			FixSteps:  values[3].([]string),
			Files:     values[4].([]string),
			Commands:  values[5].([]string),
			CreatedAt: values[6].(time.Time),
			UpdatedAt: values[7].(time.Time),
		}
	})
}

// genIssueWithFixStepTooLong generates Issues with a fixStep item > 200 characters.
// Validates: Requirement 1.6 (item length constraint)
func genIssueWithFixStepTooLong() gopter.Gen {
	return gopter.CombineGens(
		genNonEmptyAlphaString(1, MaxTitleLength),
		genNonEmptyAlphaString(1, MaxSymptomLength),
		genNonEmptyAlphaString(1, MaxRootCauseLength),
		genSliceWithItemExceedingLength(1, MaxFixSteps, MaxFixStepLength),
		genFiles(),
		genCommands(),
		genTime(),
		genTime(),
	).Map(func(values []interface{}) Issue {
		return Issue{
			Title:     values[0].(string),
			Symptom:   values[1].(string),
			RootCause: values[2].(string),
			FixSteps:  values[3].([]string),
			Files:     values[4].([]string),
			Commands:  values[5].([]string),
			CreatedAt: values[6].(time.Time),
			UpdatedAt: values[7].(time.Time),
		}
	})
}

// genIssueWithTooManyFiles generates Issues with > 10 files.
// Validates: Requirement 1.7
func genIssueWithTooManyFiles() gopter.Gen {
	return gopter.CombineGens(
		genNonEmptyAlphaString(1, MaxTitleLength),
		genNonEmptyAlphaString(1, MaxSymptomLength),
		genNonEmptyAlphaString(1, MaxRootCauseLength),
		genFixSteps(),
		genSliceExceedingCountNoLengthLimit(MaxFiles),
		genCommands(),
		genTime(),
		genTime(),
	).Map(func(values []interface{}) Issue {
		return Issue{
			Title:     values[0].(string),
			Symptom:   values[1].(string),
			RootCause: values[2].(string),
			FixSteps:  values[3].([]string),
			Files:     values[4].([]string),
			Commands:  values[5].([]string),
			CreatedAt: values[6].(time.Time),
			UpdatedAt: values[7].(time.Time),
		}
	})
}

// genIssueWithTooManyCommands generates Issues with > 5 commands.
// Validates: Requirement 1.8 (count constraint)
func genIssueWithTooManyCommands() gopter.Gen {
	return gopter.CombineGens(
		genNonEmptyAlphaString(1, MaxTitleLength),
		genNonEmptyAlphaString(1, MaxSymptomLength),
		genNonEmptyAlphaString(1, MaxRootCauseLength),
		genFixSteps(),
		genFiles(),
		genSliceExceedingCount(MaxCommands, MaxCommandLength),
		genTime(),
		genTime(),
	).Map(func(values []interface{}) Issue {
		return Issue{
			Title:     values[0].(string),
			Symptom:   values[1].(string),
			RootCause: values[2].(string),
			FixSteps:  values[3].([]string),
			Files:     values[4].([]string),
			Commands:  values[5].([]string),
			CreatedAt: values[6].(time.Time),
			UpdatedAt: values[7].(time.Time),
		}
	})
}

// genIssueWithCommandTooLong generates Issues with a command item > 200 characters.
// Validates: Requirement 1.8 (item length constraint)
func genIssueWithCommandTooLong() gopter.Gen {
	return gopter.CombineGens(
		genNonEmptyAlphaString(1, MaxTitleLength),
		genNonEmptyAlphaString(1, MaxSymptomLength),
		genNonEmptyAlphaString(1, MaxRootCauseLength),
		genFixSteps(),
		genFiles(),
		genSliceWithItemExceedingLength(1, MaxCommands, MaxCommandLength),
		genTime(),
		genTime(),
	).Map(func(values []interface{}) Issue {
		return Issue{
			Title:     values[0].(string),
			Symptom:   values[1].(string),
			RootCause: values[2].(string),
			FixSteps:  values[3].([]string),
			Files:     values[4].([]string),
			Commands:  values[5].([]string),
			CreatedAt: values[6].(time.Time),
			UpdatedAt: values[7].(time.Time),
		}
	})
}

// genStringExceedingLength generates strings that exceed the specified maximum length.
// The generated strings will be between maxLen+1 and maxLen+100 characters.
func genStringExceedingLength(maxLen int) gopter.Gen {
	return gen.IntRange(maxLen+1, maxLen+100).FlatMap(func(length interface{}) gopter.Gen {
		targetLen := length.(int)
		return gen.AlphaString().Map(func(s string) string {
			// Ensure we have a string of exactly the target length
			for len(s) < targetLen {
				s = s + "a"
			}
			return s[:targetLen]
		})
	}, reflect.TypeOf(""))
}

// genSliceExceedingCount generates slices with more items than the maximum allowed.
// Each item is within the specified item length limit.
func genSliceExceedingCount(maxCount, maxItemLen int) gopter.Gen {
	return gen.IntRange(maxCount+1, maxCount+5).FlatMap(func(count interface{}) gopter.Gen {
		targetCount := count.(int)
		return gen.SliceOfN(
			targetCount,
			gen.AlphaString().SuchThat(func(s string) bool {
				return len(s) > 0 && len(s) <= maxItemLen
			}),
		).SuchThat(func(items []string) bool {
			return len(items) == targetCount
		})
	}, reflect.TypeOf([]string{}))
}

// genSliceExceedingCountNoLengthLimit generates slices with more items than allowed.
// Items have no length constraint (used for files).
func genSliceExceedingCountNoLengthLimit(maxCount int) gopter.Gen {
	return gen.IntRange(maxCount+1, maxCount+5).FlatMap(func(count interface{}) gopter.Gen {
		targetCount := count.(int)
		return gen.SliceOfN(
			targetCount,
			gen.AlphaString().SuchThat(func(s string) bool {
				return len(s) > 0
			}),
		).SuchThat(func(items []string) bool {
			return len(items) == targetCount
		})
	}, reflect.TypeOf([]string{}))
}

// genSliceWithItemExceedingLength generates slices where at least one item exceeds the length limit.
// The slice count is within bounds, but one item is too long.
func genSliceWithItemExceedingLength(minCount, maxCount, maxItemLen int) gopter.Gen {
	return gopter.CombineGens(
		gen.IntRange(minCount, maxCount),
		genStringExceedingLength(maxItemLen),
	).FlatMap(func(values interface{}) gopter.Gen {
		vals := values.([]interface{})
		count := vals[0].(int)
		longItem := vals[1].(string)

		// Generate count-1 valid items, then add the long item
		if count <= 1 {
			return gen.Const([]string{longItem})
		}

		return gen.SliceOfN(
			count-1,
			gen.AlphaString().SuchThat(func(s string) bool {
				return len(s) > 0 && len(s) <= maxItemLen
			}),
		).Map(func(items []string) []string {
			// Insert the long item at a random position
			result := make([]string, 0, count)
			result = append(result, items...)
			result = append(result, longItem)
			return result
		})
	}, reflect.TypeOf([]string{}))
}
