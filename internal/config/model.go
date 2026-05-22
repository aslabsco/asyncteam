package config

import (
	"fmt"
	"strings"
)

// LauncherConfig defines a single AI launcher.
type LauncherConfig struct {
	Binary              string   `yaml:"binary"`
	Args                []string `yaml:"args"`
	InteractionTemplate string   `yaml:"interaction_template"`
}

// GlobalConfig is the top-level configuration structure.
type GlobalConfig struct {
	Launchers map[string]LauncherConfig `yaml:"launchers"`
}

// Validate performs strict validation of the configuration.
func (g *GlobalConfig) Validate() error {
	if len(g.Launchers) == 0 {
		return fmt.Errorf("no launchers defined in config")
	}
	for id, lc := range g.Launchers {
		if strings.TrimSpace(lc.Binary) == "" {
			return fmt.Errorf("launcher %q: binary must not be empty", id)
		}
		if strings.TrimSpace(lc.InteractionTemplate) == "" {
			return fmt.Errorf("launcher %q: interaction_template must not be empty", id)
		}
	}
	return nil
}

// GetLauncher returns a launcher config by ID.
func (g *GlobalConfig) GetLauncher(id string) (LauncherConfig, bool) {
	lc, ok := g.Launchers[id]
	return lc, ok
}
