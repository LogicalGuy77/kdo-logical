package main

import (
	"encoding/json"
	"fmt"

	"github.com/actualyze-ai/kdo/internal/opencode"
	"github.com/actualyze-ai/kdo/internal/version"
	"github.com/spf13/cobra"
)

var (
	versionNativeShort bool
	versionNativeJSON  bool
)

var versionNativeCmd = &cobra.Command{
	Use:   "version",
	Short: "Show version information",
	Long: `Display kdo CLI and OpenCode version information.

Examples:
  kdo version
  kdo version --short
  kdo version --json`,
	RunE: runVersionNative,
}

func init() {
	versionNativeCmd.Flags().BoolVar(&versionNativeShort, "short", false, "show only version numbers")
	versionNativeCmd.Flags().BoolVar(&versionNativeJSON, "json", false, "output as JSON")
}

// NativeVersionInfo holds version information.
type NativeVersionInfo struct {
	KDO      KDOVersion      `json:"kdo"`
	OpenCode OpenCodeVersion `json:"opencode"`
}

// KDOVersion holds kdo version details.
type KDOVersion struct {
	Version   string `json:"version"`
	Commit    string `json:"commit,omitempty"`
	BuildDate string `json:"buildDate,omitempty"`
}

// OpenCodeVersion holds OpenCode version details.
type OpenCodeVersion struct {
	Installed bool   `json:"installed"`
	Version   string `json:"version,omitempty"`
	Path      string `json:"path,omitempty"`
}

func runVersionNative(_ *cobra.Command, _ []string) error {
	info := gatherNativeVersionInfo()

	if versionNativeShort {
		return outputNativeVersionShort(info)
	}

	if versionNativeJSON {
		return outputNativeVersionJSON(info)
	}

	outputNativeVersionFull(info)
	return nil
}

// gatherNativeVersionInfo collects version information.
func gatherNativeVersionInfo() *NativeVersionInfo {
	kdoInfo := version.Get()

	info := &NativeVersionInfo{
		KDO: KDOVersion{
			Version:   kdoInfo.Version,
			Commit:    kdoInfo.Commit,
			BuildDate: kdoInfo.BuildDate,
		},
	}

	gatherOpenCodeVersion(info)
	return info
}

// gatherOpenCodeVersion collects OpenCode version information.
func gatherOpenCodeVersion(info *NativeVersionInfo) {
	bm, err := opencode.NewBinaryManager()
	if err != nil {
		return
	}

	binaryPath, err := bm.GetBinaryPath()
	if err != nil {
		return
	}

	info.OpenCode.Path = binaryPath
	info.OpenCode.Installed = opencode.IsBinaryInstalled(info.OpenCode.Path)

	if info.OpenCode.Installed {
		ocVersion, err := bm.GetInstalledVersion()
		if err == nil && ocVersion != "" {
			info.OpenCode.Version = ocVersion
		} else {
			info.OpenCode.Version = "unknown"
		}
	}
}

// outputNativeVersionShort outputs just version numbers.
func outputNativeVersionShort(info *NativeVersionInfo) error {
	fmt.Printf("kdo: %s\n", info.KDO.Version)
	if info.OpenCode.Installed {
		fmt.Printf("opencode: %s\n", info.OpenCode.Version)
	} else {
		fmt.Println("opencode: not installed")
	}
	return nil
}

// outputNativeVersionJSON outputs version info as JSON.
func outputNativeVersionJSON(info *NativeVersionInfo) error {
	data, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling version info: %w", err)
	}
	fmt.Println(string(data))
	return nil
}

// outputNativeVersionFull outputs full version information.
func outputNativeVersionFull(info *NativeVersionInfo) {
	fmt.Printf("kdo version %s\n", info.KDO.Version)
	if info.KDO.Commit != "" {
		fmt.Printf("  commit: %s\n", info.KDO.Commit)
	}
	if info.KDO.BuildDate != "" {
		fmt.Printf("  built: %s\n", info.KDO.BuildDate)
	}

	fmt.Println()

	if info.OpenCode.Installed {
		fmt.Printf("opencode version %s\n", info.OpenCode.Version)
		fmt.Printf("  path: %s\n", info.OpenCode.Path)
	} else {
		fmt.Println("opencode: not installed")
		fmt.Println("  install from: https://github.com/sst/opencode")
	}
}
