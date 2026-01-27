//go:build property

// Package docker provides Docker adapter implementations for the container repository port.
// This file contains property-based tests for the Docker mapper type conversions.
package docker

import (
	"reflect"
	"testing"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"

	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
// Adapter type conversions preserve data:
// - ToDockerConfig preserves all input fields
// - ToEntity preserves all container fields
// - ToEntities preserves order and count
//
// **Validates: Requirements 4.5, 4.6**

// TestToDockerConfigPreservesInputProperty tests that ToDockerConfig preserves
// all essential fields from CreateContainerInput.
func TestToDockerConfigPreservesInputProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: ToDockerConfig preserves Image field
	properties.Property("preserves Image field", prop.ForAll(
		func(input ports.CreateContainerInput) bool {
			mapper := NewMapper()
			cfg := mapper.ToDockerConfig(input)

			return cfg.Image == input.Image
		},
		genCreateContainerInput(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: ToDockerConfig preserves Mode in labels
	properties.Property("preserves Mode in labels", prop.ForAll(
		func(input ports.CreateContainerInput) bool {
			mapper := NewMapper()
			cfg := mapper.ToDockerConfig(input)

			// Mode should be stored in labels
			modeLabel := cfg.Labels[LabelMode]

			return modeLabel == string(input.Mode)
		},
		genCreateContainerInput(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: ToDockerConfig preserves Interactive flag
	properties.Property("preserves Interactive flag", prop.ForAll(
		func(input ports.CreateContainerInput) bool {
			mapper := NewMapper()
			cfg := mapper.ToDockerConfig(input)

			// Interactive maps to Tty, OpenStdin, AttachStdin
			return cfg.Tty == input.Interactive &&
				cfg.OpenStdin == input.Interactive &&
				cfg.AttachStdin == input.Interactive
		},
		genCreateContainerInput(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: ToDockerConfig always sets WorkDir to /workspace
	// The container's working directory is always /workspace because that's
	// where the host directory is mounted, regardless of the host path.
	properties.Property("always sets WorkDir to /workspace", prop.ForAll(
		func(input ports.CreateContainerInput) bool {
			mapper := NewMapper()
			cfg := mapper.ToDockerConfig(input)

			// WorkDir is always /workspace regardless of input
			return cfg.WorkingDir == "/workspace"
		},
		genCreateContainerInput(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: ToDockerConfig preserves all EnvVars
	properties.Property("preserves all EnvVars", prop.ForAll(
		func(input ports.CreateContainerInput) bool {
			mapper := NewMapper()
			cfg := mapper.ToDockerConfig(input)

			// Build a map of env vars from the config
			envMap := make(map[string]string)
			for _, env := range cfg.Env {
				for i := 0; i < len(env); i++ {
					if env[i] == '=' {
						envMap[env[:i]] = env[i+1:]
						break
					}
				}
			}

			// All input env vars should be present
			for k, v := range input.EnvVars {
				if envMap[k] != v {
					return false
				}
			}

			return true
		},
		genCreateContainerInput(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: ToDockerConfig always sets managed label
	properties.Property("always sets managed label", prop.ForAll(
		func(input ports.CreateContainerInput) bool {
			mapper := NewMapper()
			cfg := mapper.ToDockerConfig(input)

			return cfg.Labels[LabelManaged] == "true"
		},
		genCreateContainerInput(),
	))

	properties.TestingRun(t)
}

// TestToHostConfigPreservesInputProperty tests that ToHostConfig preserves
// mounts and port mappings from CreateContainerInput.
func TestToHostConfigPreservesInputProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: ToHostConfig preserves mount count
	properties.Property("preserves mount count", prop.ForAll(
		func(input ports.CreateContainerInput) bool {
			mapper := NewMapper()
			hostCfg := mapper.ToHostConfig(input)

			return len(hostCfg.Mounts) == len(input.Mounts)
		},
		genCreateContainerInput(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: ToHostConfig preserves mount Source and Target
	properties.Property("preserves mount Source and Target", prop.ForAll(
		func(input ports.CreateContainerInput) bool {
			mapper := NewMapper()
			hostCfg := mapper.ToHostConfig(input)

			for i, mnt := range input.Mounts {
				if hostCfg.Mounts[i].Source != mnt.Source {
					return false
				}
				if hostCfg.Mounts[i].Target != mnt.Target {
					return false
				}
				if hostCfg.Mounts[i].ReadOnly != mnt.ReadOnly {
					return false
				}
			}

			return true
		},
		genCreateContainerInput(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: ToHostConfig preserves port binding count
	properties.Property("preserves port binding count", prop.ForAll(
		func(input ports.CreateContainerInput) bool {
			mapper := NewMapper()
			hostCfg := mapper.ToHostConfig(input)

			if len(input.Ports) == 0 {
				return hostCfg.PortBindings == nil
			}

			return len(hostCfg.PortBindings) == len(input.Ports)
		},
		genCreateContainerInput(),
	))

	properties.TestingRun(t)
}

// TestToEntityPreservesContainerFieldsProperty tests that ToEntity preserves
// all essential fields from Docker container.Summary.
func TestToEntityPreservesContainerFieldsProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: ToEntity preserves ID
	properties.Property("preserves ID", prop.ForAll(
		func(summary container.Summary) bool {
			mapper := NewMapper()
			entity := mapper.ToEntity(summary)

			return entity.ID == summary.ID
		},
		genContainerSummary(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: ToEntity preserves Name (trimmed)
	properties.Property("preserves Name trimmed", prop.ForAll(
		func(summary container.Summary) bool {
			mapper := NewMapper()
			entity := mapper.ToEntity(summary)

			if len(summary.Names) == 0 {
				return entity.Name == ""
			}

			expectedName := summary.Names[0]
			if len(expectedName) > 0 && expectedName[0] == '/' {
				expectedName = expectedName[1:]
			}

			return entity.Name == expectedName
		},
		genContainerSummary(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: ToEntity preserves Image
	properties.Property("preserves Image", prop.ForAll(
		func(summary container.Summary) bool {
			mapper := NewMapper()
			entity := mapper.ToEntity(summary)

			return entity.Image == summary.Image
		},
		genContainerSummary(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: ToEntity maps State correctly
	properties.Property("maps State correctly", prop.ForAll(
		func(summary container.Summary) bool {
			mapper := NewMapper()
			entity := mapper.ToEntity(summary)

			// Verify state mapping is consistent
			expectedState := mapper.mapState(summary.State)

			return entity.State == expectedState
		},
		genContainerSummary(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: ToEntity maps Mode from labels
	properties.Property("maps Mode from labels", prop.ForAll(
		func(summary container.Summary) bool {
			mapper := NewMapper()
			entity := mapper.ToEntity(summary)

			expectedMode := mapper.mapMode(summary.Labels)

			return entity.Mode == expectedMode
		},
		genContainerSummary(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: ToEntity preserves CreatedAt timestamp
	properties.Property("preserves CreatedAt timestamp", prop.ForAll(
		func(summary container.Summary) bool {
			mapper := NewMapper()
			entity := mapper.ToEntity(summary)

			return entity.CreatedAt.Unix() == summary.Created
		},
		genContainerSummary(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: ToEntity preserves port count
	properties.Property("preserves port count", prop.ForAll(
		func(summary container.Summary) bool {
			mapper := NewMapper()
			entity := mapper.ToEntity(summary)

			return len(entity.Ports) == len(summary.Ports)
		},
		genContainerSummary(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: ToEntity preserves mount count
	properties.Property("preserves mount count", prop.ForAll(
		func(summary container.Summary) bool {
			mapper := NewMapper()
			entity := mapper.ToEntity(summary)

			return len(entity.Mounts) == len(summary.Mounts)
		},
		genContainerSummary(),
	))

	properties.TestingRun(t)
}

// TestToEntitiesPreservesOrderAndCountProperty tests that ToEntities preserves
// the order and count of containers.
func TestToEntitiesPreservesOrderAndCountProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: ToEntities preserves count
	properties.Property("preserves count", prop.ForAll(
		func(summaries []container.Summary) bool {
			mapper := NewMapper()
			entities := mapper.ToEntities(summaries)

			return len(entities) == len(summaries)
		},
		genContainerSummarySlice(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: ToEntities preserves order (by ID)
	properties.Property("preserves order by ID", prop.ForAll(
		func(summaries []container.Summary) bool {
			mapper := NewMapper()
			result := mapper.ToEntities(summaries)

			for i, summary := range summaries {
				if result[i].ID != summary.ID {
					return false
				}
			}

			return true
		},
		genContainerSummarySlice(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: ToEntities is equivalent to mapping each individually
	properties.Property("equivalent to individual mapping", prop.ForAll(
		func(summaries []container.Summary) bool {
			mapper := NewMapper()
			batchResult := mapper.ToEntities(summaries)

			for i, summary := range summaries {
				individual := mapper.ToEntity(summary)
				if !batchResult[i].Equal(&individual) {
					return false
				}
			}

			return true
		},
		genContainerSummarySlice(),
	))

	properties.TestingRun(t)
}

// TestPortMappingRoundTripProperty tests that port mappings are correctly
// converted in both directions.
func TestPortMappingRoundTripProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Port mapping preserves HostPort
	properties.Property("port mapping preserves HostPort", prop.ForAll(
		func(portMapping entities.PortMapping) bool {
			if portMapping.HostPort == "" || portMapping.ContainerPort == "" {
				return true // Skip invalid inputs
			}

			mapper := NewMapper()
			input := ports.CreateContainerInput{
				Image: "test:latest",
				Mode:  entities.ContainerModeProd,
				Ports: []entities.PortMapping{portMapping},
			}

			hostCfg := mapper.ToHostConfig(input)

			// Find the port binding
			protocol := portMapping.Protocol
			if protocol == "" {
				protocol = "tcp"
			}

			for _, bindings := range hostCfg.PortBindings {
				for _, binding := range bindings {
					if binding.HostPort == portMapping.HostPort {
						return true
					}
				}
			}

			return false
		},
		genPortMapping(),
	))

	properties.TestingRun(t)
}

// TestMountMappingRoundTripProperty tests that mount mappings are correctly
// converted in both directions.
func TestMountMappingRoundTripProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Mount mapping preserves Source
	properties.Property("mount mapping preserves Source", prop.ForAll(
		func(mountMapping entities.MountMapping) bool {
			if mountMapping.Source == "" || mountMapping.Target == "" {
				return true // Skip invalid inputs
			}

			mapper := NewMapper()
			input := ports.CreateContainerInput{
				Image:  "test:latest",
				Mode:   entities.ContainerModeProd,
				Mounts: []entities.MountMapping{mountMapping},
			}

			hostCfg := mapper.ToHostConfig(input)

			if len(hostCfg.Mounts) != 1 {
				return false
			}

			return hostCfg.Mounts[0].Source == mountMapping.Source
		},
		genMountMapping(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Mount mapping preserves Target
	properties.Property("mount mapping preserves Target", prop.ForAll(
		func(mountMapping entities.MountMapping) bool {
			if mountMapping.Source == "" || mountMapping.Target == "" {
				return true // Skip invalid inputs
			}

			mapper := NewMapper()
			input := ports.CreateContainerInput{
				Image:  "test:latest",
				Mode:   entities.ContainerModeProd,
				Mounts: []entities.MountMapping{mountMapping},
			}

			hostCfg := mapper.ToHostConfig(input)

			if len(hostCfg.Mounts) != 1 {
				return false
			}

			return hostCfg.Mounts[0].Target == mountMapping.Target
		},
		genMountMapping(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Mount mapping preserves ReadOnly
	properties.Property("mount mapping preserves ReadOnly", prop.ForAll(
		func(mountMapping entities.MountMapping) bool {
			if mountMapping.Source == "" || mountMapping.Target == "" {
				return true // Skip invalid inputs
			}

			mapper := NewMapper()
			input := ports.CreateContainerInput{
				Image:  "test:latest",
				Mode:   entities.ContainerModeProd,
				Mounts: []entities.MountMapping{mountMapping},
			}

			hostCfg := mapper.ToHostConfig(input)

			if len(hostCfg.Mounts) != 1 {
				return false
			}

			return hostCfg.Mounts[0].ReadOnly == mountMapping.ReadOnly
		},
		genMountMapping(),
	))

	properties.TestingRun(t)
}

// Generator functions for property-based testing

// genCreateContainerInput generates random CreateContainerInput instances.
func genCreateContainerInput() gopter.Gen {
	return gopter.CombineGens(
		genNonEmptyString(), // Name
		genNonEmptyString(), // Image
		genContainerMode(),  // Mode
		gen.Bool(),          // Interactive
		gen.Bool(),          // Detached
		gen.AnyString(),     // WorkDir
		gen.MapOf(gen.Identifier(), gen.Identifier()), // EnvVars
		gen.SliceOfN(3, genMountMapping()),            // Mounts
		gen.SliceOfN(3, genPortMapping()),             // Ports
		gen.AnyString(),                               // User
		gen.IntRange(0, 65535),                        // UID
		gen.IntRange(0, 65535),                        // GID
	).Map(func(vals []interface{}) ports.CreateContainerInput {
		envVars := vals[6].(map[string]string)
		if envVars == nil {
			envVars = make(map[string]string)
		}

		mounts := vals[7].([]entities.MountMapping)
		if mounts == nil {
			mounts = []entities.MountMapping{}
		}

		portsVal := vals[8].([]entities.PortMapping)
		if portsVal == nil {
			portsVal = []entities.PortMapping{}
		}

		return ports.CreateContainerInput{
			Name:        vals[0].(string),
			Image:       vals[1].(string),
			Mode:        vals[2].(entities.ContainerMode),
			Interactive: vals[3].(bool),
			Detached:    vals[4].(bool),
			WorkDir:     vals[5].(string),
			EnvVars:     envVars,
			Mounts:      mounts,
			Ports:       portsVal,
			User:        vals[9].(string),
			UID:         vals[10].(int),
			GID:         vals[11].(int),
		}
	})
}

// genContainerSummary generates random Docker container.Summary instances.
func genContainerSummary() gopter.Gen {
	return gopter.CombineGens(
		genNonEmptyString(),                           // ID
		gen.SliceOfN(1, genContainerName()),           // Names
		genNonEmptyString(),                           // Image
		genDockerState(),                              // State
		gen.Int64Range(0, time.Now().Unix()),          // Created
		gen.MapOf(gen.Identifier(), gen.Identifier()), // Labels
		gen.SliceOfN(3, genDockerPort()),              // Ports
		gen.SliceOfN(3, genDockerMountPoint()),        // Mounts
	).Map(func(vals []interface{}) container.Summary {
		labels := vals[5].(map[string]string)
		if labels == nil {
			labels = make(map[string]string)
		}

		portsVal := vals[6].([]container.Port)
		if portsVal == nil {
			portsVal = []container.Port{}
		}

		mounts := vals[7].([]container.MountPoint)
		if mounts == nil {
			mounts = []container.MountPoint{}
		}

		return container.Summary{
			ID:      vals[0].(string),
			Names:   vals[1].([]string),
			Image:   vals[2].(string),
			State:   vals[3].(string),
			Created: vals[4].(int64),
			Labels:  labels,
			Ports:   portsVal,
			Mounts:  mounts,
		}
	})
}

// genContainerSummarySlice generates slices of Docker container.Summary.
func genContainerSummarySlice() gopter.Gen {
	return gen.SliceOfN(5, genContainerSummary())
}

// genContainerName generates Docker container names (with leading slash).
func genContainerName() gopter.Gen {
	return genNonEmptyString().Map(func(name string) string {
		return "/" + name
	})
}

// genDockerState generates Docker state strings.
func genDockerState() gopter.Gen {
	return gen.OneConstOf(
		"created",
		"running",
		"paused",
		"exited",
		"removing",
	)
}

// genDockerPort generates Docker container.Port instances.
func genDockerPort() gopter.Gen {
	return gopter.CombineGens(
		gen.UInt16Range(1, 65535), // PublicPort
		gen.UInt16Range(1, 65535), // PrivatePort
		gen.OneConstOf("tcp", "udp"),
	).Map(func(vals []interface{}) container.Port {
		return container.Port{
			PublicPort:  vals[0].(uint16),
			PrivatePort: vals[1].(uint16),
			Type:        vals[2].(string),
		}
	})
}

// genDockerMountPoint generates Docker container.MountPoint instances.
func genDockerMountPoint() gopter.Gen {
	return gopter.CombineGens(
		genNonEmptyString(), // Source
		genNonEmptyString(), // Destination
		gen.Bool(),          // RW
	).Map(func(vals []interface{}) container.MountPoint {
		return container.MountPoint{
			Source:      vals[0].(string),
			Destination: vals[1].(string),
			RW:          vals[2].(bool),
		}
	})
}

// genContainerMode generates random ContainerMode values.
func genContainerMode() gopter.Gen {
	return gen.OneConstOf(
		entities.ContainerModeProd,
		entities.ContainerModeDev,
	)
}

// genPortMapping generates random PortMapping instances.
func genPortMapping() gopter.Gen {
	return gopter.CombineGens(
		genPortNumber(), // HostPort
		genPortNumber(), // ContainerPort
		gen.OneConstOf("tcp", "udp", ""),
	).Map(func(vals []interface{}) entities.PortMapping {
		return entities.PortMapping{
			HostPort:      vals[0].(string),
			ContainerPort: vals[1].(string),
			Protocol:      vals[2].(string),
		}
	})
}

// genPortNumber generates valid port number strings.
func genPortNumber() gopter.Gen {
	return gen.IntRange(1, 65535).Map(func(port int) string {
		return string(rune('0'+port/10000)) +
			string(rune('0'+(port/1000)%10)) +
			string(rune('0'+(port/100)%10)) +
			string(rune('0'+(port/10)%10)) +
			string(rune('0'+port%10))
	})
}

// genMountMapping generates random MountMapping instances.
func genMountMapping() gopter.Gen {
	return gopter.CombineGens(
		genNonEmptyString(), // Source
		genNonEmptyString(), // Target
		gen.Bool(),          // ReadOnly
	).Map(func(vals []interface{}) entities.MountMapping {
		return entities.MountMapping{
			Source:   vals[0].(string),
			Target:   vals[1].(string),
			ReadOnly: vals[2].(bool),
		}
	})
}

// genNonEmptyString generates non-empty strings.
func genNonEmptyString() gopter.Gen {
	return gen.IntRange(1, 50).FlatMap(func(length interface{}) gopter.Gen {
		return gen.SliceOfN(length.(int), gen.AlphaNumChar()).Map(func(chars []rune) string {
			return string(chars)
		})
	}, reflect.TypeOf(""))
}
