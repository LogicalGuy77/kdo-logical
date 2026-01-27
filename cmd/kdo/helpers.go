package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/actualyze-ai/kdo/internal/adapters/config"
	dockeradapter "github.com/actualyze-ai/kdo/internal/adapters/docker"
	internalErrors "github.com/actualyze-ai/kdo/internal/errors"
	"github.com/actualyze-ai/kdo/internal/opencode"
	"github.com/actualyze-ai/kdo/internal/ui"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

func dockerClient(ctx context.Context) (*dockeradapter.Client, error) {
	client, err := dockeradapter.NewCompatClient()
	if err != nil {
		return nil, err
	}
	if err := client.Ping(ctx); err != nil {
		_ = client.Close()
		return nil, internalErrors.ErrDockerNotRunning
	}
	return client, nil
}

func ensureDocker() (*dockeradapter.Client, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return dockerClient(ctx)
}

func printInfo(message string) {
	if quiet || viper.GetBool("quiet") {
		return
	}
	fmt.Println(message)
}

func printWarning(message string) {
	if quiet || viper.GetBool("quiet") {
		return
	}
	fmt.Println(ui.RenderWarning(message))
}

func printSuccess(message string) {
	if quiet || viper.GetBool("quiet") {
		return
	}
	fmt.Println(ui.RenderSuccess(message))
}

func resolveImageName(dev bool, versionOverride string) string {
	image := viper.GetString("image")
	tag := viper.GetString("image-tag")
	tagIsSet := viper.IsSet("image-tag")
	if versionOverride != "" {
		tag = versionOverride
	}
	if dev {
		image = "ghcr.io/actualyze-ai/kdo-dev"
	}
	if idx := strings.LastIndex(image, ":"); idx > strings.LastIndex(image, "/") {
		if versionOverride == "" && !tagIsSet {
			return image
		}
		image = image[:idx]
	}
	return fmt.Sprintf("%s:%s", image, tag)
}

func resolveContainerName(dev bool, nameOverride string) string {
	if nameOverride != "" {
		return nameOverride
	}
	configured := viper.GetString("container-name")
	defaultName := "kdo"
	if dev {
		defaultName = "kdo-dev"
	}
	if configured == "" || (dev && configured == "kdo") {
		return defaultName
	}
	return configured
}

func resolveWorkDir(workdirOverride string) (string, error) {
	if workdirOverride != "" {
		return filepath.Abs(workdirOverride)
	}
	if cfg := viper.GetString("workdir"); cfg != "" {
		return filepath.Abs(cfg)
	}
	return os.Getwd()
}

func resolveAPIKey(flagValue string) (key, source string) {
	if flagValue != "" {
		return flagValue, "flag"
	}
	if value, ok := os.LookupEnv("OPENROUTER_API_KEY"); ok && value != "" {
		return value, "env"
	}
	if value := viper.GetString("api-key"); value != "" {
		return value, "config"
	}
	return "", ""
}

func requireAPIKey(flagValue string) (key, source string, err error) {
	apiKey, source := resolveAPIKey(flagValue)
	if apiKey == "" {
		return "", "", internalErrors.ErrMissingAPIKey
	}
	return apiKey, source, nil
}

func envIfSet(key string) (string, bool) {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value, true
	}
	return "", false
}

func buildEnvVars(apiKey string) map[string]string {
	envVars := map[string]string{}
	if apiKey != "" {
		envVars["OPENROUTER_API_KEY"] = apiKey
	}
	if model, ok := envIfSet("OPENROUTER_MODEL"); ok {
		envVars["OPENROUTER_MODEL"] = model
	} else if cfgModel := viper.GetString("model"); cfgModel != "" {
		envVars["OPENROUTER_MODEL"] = cfgModel
	}
	if token, ok := envIfSet("GITHUB_TOKEN"); ok {
		envVars["GITHUB_TOKEN"] = token
	} else if cfgToken := viper.GetString("github-token"); cfgToken != "" {
		envVars["GITHUB_TOKEN"] = cfgToken
	}
	if tavily, ok := envIfSet("TAVILY_API_KEY"); ok {
		envVars["TAVILY_API_KEY"] = tavily
	} else if cfgTavily := viper.GetString("tavily-api-key"); cfgTavily != "" {
		envVars["TAVILY_API_KEY"] = cfgTavily
	}
	return envVars
}

func selectContainerByName(containers []dockeradapter.ContainerInfo, name string) (*dockeradapter.ContainerInfo, bool) {
	for i := range containers {
		if containers[i].Name == name {
			return &containers[i], true
		}
	}
	return nil, false
}

func promptSelectContainer(reader *bufio.Reader, containers []dockeradapter.ContainerInfo) (*dockeradapter.ContainerInfo, error) {
	for i := range containers {
		fmt.Printf("%d) %s (%s)\n", i+1, containers[i].Name, containers[i].State)
	}
	fmt.Print("Select container to stop (1-", len(containers), ", 0 to cancel): ")
	input, err := reader.ReadString('\n')
	if err != nil {
		return nil, err
	}
	input = strings.TrimSpace(input)
	if input == "0" || input == "" {
		return nil, internalErrors.NewUsageError("no container selected")
	}
	var choice int
	if _, err := fmt.Sscanf(input, "%d", &choice); err != nil || choice < 1 || choice > len(containers) {
		return nil, internalErrors.NewUsageError("invalid selection")
	}
	return &containers[choice-1], nil
}

func confirmPrompt(reader *bufio.Reader, prompt string) (bool, error) {
	fmt.Printf("%s [y/N]: ", prompt)
	input, err := reader.ReadString('\n')
	if err != nil {
		return false, err
	}
	input = strings.TrimSpace(strings.ToLower(input))
	return input == "y" || input == "yes", nil
}

func maskSensitiveValue(value string) string {
	if value == "" {
		return ""
	}
	if len(value) <= 4 {
		return "****"
	}
	return strings.Repeat("*", len(value)-4) + value[len(value)-4:]
}

// executeOpenCodeCommand is a helper that executes an OpenCode command with proper
// environment variable handling. It returns any error encountered.
func executeOpenCodeCommand(group, name string, args []string) error {
	apiKey, _, err := requireAPIKey("")
	if err != nil {
		return err
	}

	mapping, ok := opencode.GetMapping(group, name)
	if !ok {
		return fmt.Errorf("command mapping not found for %s %s", group, name)
	}

	return runOpenCodeCommand(mapping.SlashCmd, args, apiKey)
}

// runOpenCodeCommand executes an OpenCode slash command in a container.
func runOpenCodeCommand(slashCmd string, args []string, apiKey string) error {
	client, err := ensureDocker()
	if err != nil {
		return err
	}
	defer func() { _ = client.Close() }()

	executor := opencode.NewExecutor(client, os.Stdout)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	opts := opencode.ExecuteOptions{
		Command:   slashCmd,
		Args:      args,
		Quiet:     quiet,
		Continue:  continueSession,
		SessionID: sessionID,
		NoStop:    noStop,
		Container: containerName,
		EnvVars:   buildEnvVars(apiKey),
	}

	if err := executor.Execute(ctx, opts); err != nil {
		return fmt.Errorf("executing command: %w", err)
	}

	printSessionID(executor.GetSessionID())
	return nil
}

// printSessionID prints the session ID if available.
func printSessionID(id string) {
	if id != "" {
		printInfo(fmt.Sprintf("Session ID: %s", id))
	}
}

func configSource(key string, flagChanged bool, fileValues map[string]interface{}) string {
	if flagChanged {
		return "flag"
	}
	envKey := "KDO_" + strings.ToUpper(strings.ReplaceAll(key, "-", "_"))
	if val, ok := os.LookupEnv(envKey); ok && val != "" {
		return "env"
	}
	if _, ok := fileValues[key]; ok {
		return "file"
	}
	return "default"
}

func loadConfigFileValues() map[string]interface{} {
	values := make(map[string]interface{})
	configPath := viper.ConfigFileUsed()
	if configPath == "" {
		configPath = config.Path()
	}
	data, err := os.ReadFile(configPath)
	if err != nil {
		return values
	}
	_ = yaml.Unmarshal(data, &values)
	return values
}

// UserInfo holds information about the current user.
type UserInfo struct {
	Username string
	UID      int
	GID      int
}

// detectCurrentUser returns information about the current user.
func detectCurrentUser() (*UserInfo, error) {
	currentUser, err := user.Current()
	if err != nil {
		return nil, fmt.Errorf("getting current user: %w", err)
	}

	uid, err := strconv.Atoi(currentUser.Uid)
	if err != nil {
		return nil, fmt.Errorf("parsing uid: %w", err)
	}

	gid, err := strconv.Atoi(currentUser.Gid)
	if err != nil {
		return nil, fmt.Errorf("parsing gid: %w", err)
	}

	return &UserInfo{
		Username: currentUser.Username,
		UID:      uid,
		GID:      gid,
	}, nil
}

// validateUserIDs checks that UID and GID are not root (0).
func validateUserIDs(uid, gid int) error {
	if uid == 0 {
		return fmt.Errorf("running as root (UID 0) is not allowed for security reasons")
	}
	if gid == 0 {
		return fmt.Errorf("running with root group (GID 0) is not allowed for security reasons")
	}
	return nil
}

// resolveExplicitUserConfig handles explicit UID/GID flag overrides.
func resolveExplicitUserConfig(userFlag string, uidFlag, gidFlag int) (*UserInfo, error) {
	if err := validateUserIDs(uidFlag, gidFlag); err != nil {
		return nil, err
	}

	info := &UserInfo{Username: userFlag, UID: uidFlag, GID: gidFlag}

	if uidFlag < 0 || gidFlag < 0 {
		detected, err := detectCurrentUser()
		if err != nil {
			return nil, err
		}
		if uidFlag < 0 {
			info.UID = detected.UID
		}
		if gidFlag < 0 {
			info.GID = detected.GID
		}
		if info.Username == "" {
			info.Username = detected.Username
		}
	}
	return info, nil
}

// resolveUserConfig returns user configuration based on flags and auto-detection.
func resolveUserConfig(userFlag string, uidFlag, gidFlag int) (*UserInfo, error) {
	if uidFlag >= 0 || gidFlag >= 0 {
		return resolveExplicitUserConfig(userFlag, uidFlag, gidFlag)
	}

	detected, err := detectCurrentUser()
	if err != nil {
		return nil, err
	}

	if detected.UID == 0 {
		return nil, fmt.Errorf("running as root (UID 0) is not allowed; please run kdo as a non-root user")
	}

	return detected, nil
}
