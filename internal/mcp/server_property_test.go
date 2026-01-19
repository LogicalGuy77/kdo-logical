//go:build property

package mcp

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: mcp-server-integration, Property 1: Server Version Announcement**
// **Validates: Requirements 1.2**
//
// Property: For any server configuration with a version string, when the server
// responds to an initialize request, the response SHALL contain a serverInfo
// object with name equal to the configured name and version equal to the
// configured version.
func TestServerVersionAnnouncementProperty(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Generator for valid server names (alphanumeric with hyphens)
	serverNameGen := gen.RegexMatch("[a-z][a-z0-9-]{2,20}")

	// Generator for semantic versions
	versionGen := genSemanticVersion()

	properties.Property("server info contains configured name and version", prop.ForAll(
		func(name, version string) bool {
			cfg := ServerConfig{
				Name:    name,
				Version: version,
			}

			srv := NewServer(cfg)

			gotName, gotVersion := srv.GetServerInfo()

			return gotName == name && gotVersion == version
		},
		serverNameGen,
		versionGen,
	))

	properties.Property("server config is preserved after creation", prop.ForAll(
		func(name, version string, verbose bool) bool {
			cfg := ServerConfig{
				Name:    name,
				Version: version,
				Verbose: verbose,
			}

			srv := NewServer(cfg)

			return srv.config.Name == name &&
				srv.config.Version == version &&
				srv.config.Verbose == verbose
		},
		serverNameGen,
		versionGen,
		gen.Bool(),
	))

	properties.Property("server creates valid MCP server instance", prop.ForAll(
		func(name, version string) bool {
			cfg := ServerConfig{
				Name:    name,
				Version: version,
			}

			srv := NewServer(cfg)

			return srv != nil &&
				srv.mcpServer != nil &&
				srv.executor != nil
		},
		serverNameGen,
		versionGen,
	))

	properties.TestingRun(t)
}

// genSemanticVersion generates valid semantic version strings.
func genSemanticVersion() gopter.Gen {
	return gen.Struct(reflect.TypeOf(semver{}), map[string]gopter.Gen{
		"Major":      gen.IntRange(0, 99),
		"Minor":      gen.IntRange(0, 99),
		"Patch":      gen.IntRange(0, 99),
		"Prerelease": gen.OneConstOf("", "-alpha", "-beta", "-rc.1", "-dev"),
	}).Map(func(v semver) string {
		if v.Prerelease != "" {
			return fmt.Sprintf("%d.%d.%d%s", v.Major, v.Minor, v.Patch, v.Prerelease)
		}

		return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
	})
}

type semver struct {
	Major      int
	Minor      int
	Patch      int
	Prerelease string
}
