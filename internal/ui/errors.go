package ui

import (
	"fmt"
	"strings"
)

// RenderError renders a styled error message with suggestions.
func RenderError(title, message string, suggestions []string) string {
	var b strings.Builder
	if title != "" {
		b.WriteString(StyleError.Render(fmt.Sprintf("%s %s", IconError, title)))
		b.WriteString("\n")
	}
	b.WriteString(message)
	if len(suggestions) > 0 {
		b.WriteString("\n\nSuggestions:\n")
		for _, suggestion := range suggestions {
			b.WriteString(fmt.Sprintf("  %s %s\n", IconBullet, suggestion))
		}
	}
	return ErrorBox.Render(b.String())
}

// RenderSuccess renders a styled success message.
func RenderSuccess(message string) string {
	content := StyleSuccess.Render(fmt.Sprintf("%s %s", IconSuccess, message))
	return SuccessBox.Render(content)
}

// RenderWarning renders a styled warning message.
func RenderWarning(message string) string {
	return StyleWarning.Render(fmt.Sprintf("%s %s", IconWarning, message))
}

// RenderInfo renders a styled informational message.
func RenderInfo(message string) string {
	return StyleInfo.Render(fmt.Sprintf("%s %s", IconInfo, message))
}

// DockerNotRunningError returns a standardized Docker error message.
func DockerNotRunningError() string {
	return RenderError(
		"Docker not running",
		"The Docker daemon is not available.",
		[]string{
			"Install Docker Desktop or Docker Engine",
			"Start Docker and retry the command",
		},
	)
}

// MissingAPIKeyError returns a standardized missing API key message.
func MissingAPIKeyError() string {
	return RenderError(
		"Missing OPENROUTER_API_KEY",
		"An OpenRouter API key is required to start KodeOps.",
		[]string{
			"Set OPENROUTER_API_KEY in your environment",
			"Or run: kdo start --api-key <key>",
		},
	)
}

// NoContainerRunningError returns a standardized no-container message.
func NoContainerRunningError() string {
	return RenderError(
		"No running container",
		"No KodeOps container is currently running.",
		[]string{
			"Start one with: kdo start",
		},
	)
}

// ImageNotFoundError returns a standardized image-not-found message.
func ImageNotFoundError(imageName string) string {
	return RenderError(
		"Image not found",
		fmt.Sprintf("The image %s was not found locally.", imageName),
		[]string{
			"Run: kdo install",
		},
	)
}
