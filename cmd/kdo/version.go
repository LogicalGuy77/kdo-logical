package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/actualyze-ai/kdo/internal/version"
	"github.com/spf13/cobra"
)

// Default GitHub API URL for version checking.
const defaultGitHubAPIURL = "https://api.github.com/repos/actualyze-ai/kdo/releases/latest"

var (
	versionShort bool
	versionJSON  bool
	versionCheck bool
)

var versionCheckFn = checkLatestVersion

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show version information",
	Long: `Display kdo CLI version information.

Examples:
  kdo version
  kdo version --short
  kdo version --json
  kdo version --check`,
	RunE: func(cmd *cobra.Command, args []string) error {
		info := version.Get()

		if versionShort {
			fmt.Println(info.Short())
			return nil
		}

		if versionJSON {
			data, err := json.MarshalIndent(info, "", "  ")
			if err != nil {
				return err
			}
			fmt.Println(string(data))
			return nil
		}

		fmt.Println(info.String())

		if client, err := ensureDocker(); err == nil {
			defer func() {
				_ = client.Close()
			}()
			ctx := context.Background()
			containers, err := client.ListKDOContainers(ctx, false)
			if err == nil && len(containers) > 0 {
				fmt.Printf("  Container image: %s\n", containers[0].Image)
			}
		}

		if versionCheck {
			latest, err := versionCheckFn()
			if err != nil {
				return err
			}
			if latest != "" && latest != info.Version {
				printInfo(fmt.Sprintf("Update available: %s -> %s", info.Version, latest))
			} else {
				printInfo("You are running the latest version.")
			}
		}

		return nil
	},
}

func init() {
	versionCmd.Flags().BoolVar(&versionShort, "short", false, "show only the version number")
	versionCmd.Flags().BoolVar(&versionJSON, "json", false, "output version info as JSON")
	versionCmd.Flags().BoolVar(&versionCheck, "check", false, "check for updates")
}

// getGitHubAPIURL returns the GitHub API URL from environment or default.
// This follows 12-Factor principle IV: Backing Services as attached resources.
func getGitHubAPIURL() string {
	if url := os.Getenv("KDO_GITHUB_API_URL"); url != "" {
		return url
	}
	return defaultGitHubAPIURL
}

func checkLatestVersion() (string, error) {
	apiURL := getGitHubAPIURL()

	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequest(http.MethodGet, apiURL, http.NoBody)
	if err != nil {
		return "", fmt.Errorf("creating version check request: %w", err)
	}
	req.Header.Set("User-Agent", "kdo")

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("checking latest version: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("version check failed: %s", resp.Status)
	}

	var payload struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return "", fmt.Errorf("decoding version response: %w", err)
	}

	return payload.TagName, nil
}
