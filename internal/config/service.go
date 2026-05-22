package config

import "sort"

// LauncherInfo is the public representation of a launcher.
type LauncherInfo struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Default bool   `json:"default"`
}

// Service exposes launcher configuration.
type Service struct {
	cfg *GlobalConfig
}

// NewService creates a new config service.
func NewService(cfg *GlobalConfig) *Service {
	return &Service{cfg: cfg}
}

// ListLaunchers returns all configured launchers as public info.
func (s *Service) ListLaunchers() []LauncherInfo {
	var result []LauncherInfo
	first := true
	// Sort keys for stable output
	keys := make([]string, 0, len(s.cfg.Launchers))
	for k := range s.cfg.Launchers {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, id := range keys {
		result = append(result, LauncherInfo{
			ID:      id,
			Name:    capitalize(id),
			Default: first,
		})
		first = false
	}
	return result
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	// Simple capitalization for display names
	if s[0] >= 'a' && s[0] <= 'z' {
		return string(s[0]-'a'+'A') + s[1:]
	}
	return s
}
