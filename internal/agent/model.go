package agent

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

var nameRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

// Agent represents a configurable AI worker.
type Agent struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Folder    string    `json:"folder"`
	Prompt    string    `json:"prompt"`
	Launcher  string    `json:"launcher"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Validate checks the agent fields for correctness.
func (a *Agent) Validate() error {
	name := strings.TrimSpace(a.Name)
	if name == "" {
		return fmt.Errorf("name is required")
	}
	if len(name) > 100 {
		return fmt.Errorf("name must be at most 100 characters")
	}
	if !nameRegex.MatchString(name) {
		return fmt.Errorf("name must contain only alphanumeric characters, hyphens, and underscores")
	}
	if strings.TrimSpace(a.Folder) == "" {
		return fmt.Errorf("folder is required")
	}
	if strings.TrimSpace(a.Prompt) == "" {
		return fmt.Errorf("prompt is required")
	}
	if len(a.Prompt) > 10000 {
		return fmt.Errorf("prompt must be at most 10000 characters")
	}
	return nil
}

// ValidateLauncher checks that the launcher ID exists in the global config.
func (a *Agent) ValidateLauncher(validLaunchers map[string]struct{}) error {
	if _, ok := validLaunchers[a.Launcher]; !ok {
		return fmt.Errorf("launcher %q is not defined in config", a.Launcher)
	}
	return nil
}
