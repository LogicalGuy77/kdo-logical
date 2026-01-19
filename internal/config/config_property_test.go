//go:build property

package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
	"github.com/spf13/viper"
)

func TestConfigPrecedenceProperty(t *testing.T) {
	properties := gopter.NewProperties(nil)
	nonEmptyAlpha := gen.AlphaString().SuchThat(func(s string) bool {
		return s != ""
	})

	properties.Property("flag overrides env and file", prop.ForAll(
		func(flagVal, envVal, fileVal, defaultVal string) bool {
			v := viper.New()
			key := "test-key"
			v.SetDefault(key, defaultVal)

			tmp := t.TempDir()
			path := filepath.Join(tmp, "config.yaml")
			_ = os.WriteFile(path, []byte("test-key: "+fileVal+"\n"), 0600)
			v.SetConfigFile(path)
			_ = v.ReadInConfig()

			v.SetEnvPrefix("KDO")
			v.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))
			_ = os.Setenv("KDO_TEST_KEY", envVal)
			defer os.Unsetenv("KDO_TEST_KEY")
			v.AutomaticEnv()

			v.Set(key, flagVal)
			return v.GetString(key) == flagVal
		},
		gen.AlphaString(),
		nonEmptyAlpha,
		nonEmptyAlpha,
		gen.AlphaString(),
	))

	properties.Property("env overrides file when no flag", prop.ForAll(
		func(envVal, fileVal, defaultVal string) bool {
			v := viper.New()
			key := "test-key"
			v.SetDefault(key, defaultVal)

			tmp := t.TempDir()
			path := filepath.Join(tmp, "config.yaml")
			_ = os.WriteFile(path, []byte("test-key: "+fileVal+"\n"), 0600)
			v.SetConfigFile(path)
			_ = v.ReadInConfig()

			v.SetEnvPrefix("KDO")
			v.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))
			_ = os.Setenv("KDO_TEST_KEY", envVal)
			defer os.Unsetenv("KDO_TEST_KEY")
			v.AutomaticEnv()

			return v.GetString(key) == envVal
		},
		nonEmptyAlpha,
		nonEmptyAlpha,
		gen.AlphaString(),
	))

	properties.Property("file overrides default when no env or flag", prop.ForAll(
		func(fileVal, defaultVal string) bool {
			v := viper.New()
			key := "test-key"
			v.SetDefault(key, defaultVal)

			tmp := t.TempDir()
			path := filepath.Join(tmp, "config.yaml")
			_ = os.WriteFile(path, []byte("test-key: "+fileVal+"\n"), 0600)
			v.SetConfigFile(path)
			_ = v.ReadInConfig()

			return v.GetString(key) == fileVal
		},
		nonEmptyAlpha,
		gen.AlphaString(),
	))

	properties.TestingRun(t)
}
