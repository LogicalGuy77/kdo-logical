package docker

import "regexp"

var containerNameRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)

// IsValidContainerName validates a container name against Docker naming rules.
func IsValidContainerName(name string) bool {
	return containerNameRe.MatchString(name)
}
