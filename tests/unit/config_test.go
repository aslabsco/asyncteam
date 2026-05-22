package unit

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asyncteam/asyncteam/internal/config"
)

func TestLoadValidConfig(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "config.yaml")
	content := `
launchers:
  kimi:
    binary: kimi
    args: ["--prompt", "{{.Prompt}}"]
    interaction_template: "{{.Type}}: {{.Content}}\n"
`
	require.NoError(t, os.WriteFile(path, []byte(content), 0644))

	cfg, err := config.Load(path)
	require.NoError(t, err)
	assert.Len(t, cfg.Launchers, 1)

	lc, ok := cfg.GetLauncher("kimi")
	assert.True(t, ok)
	assert.Equal(t, "kimi", lc.Binary)
}

func TestLoadMissingFile(t *testing.T) {
	_, err := config.Load("/nonexistent/config.yaml")
	assert.Error(t, err)
}

func TestLoadInvalidYaml(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte("not: [ valid yaml: {{broken"), 0644))

	_, err := config.Load(path)
	assert.Error(t, err)
}

func TestValidateEmptyLaunchers(t *testing.T) {
	cfg := &config.GlobalConfig{Launchers: map[string]config.LauncherConfig{}}
	err := cfg.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no launchers")
}

func TestValidateMissingBinary(t *testing.T) {
	cfg := &config.GlobalConfig{
		Launchers: map[string]config.LauncherConfig{
			"bad": {Binary: "", InteractionTemplate: "ok"},
		},
	}
	err := cfg.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "binary")
}

func TestValidateMissingTemplate(t *testing.T) {
	cfg := &config.GlobalConfig{
		Launchers: map[string]config.LauncherConfig{
			"bad": {Binary: "bin", InteractionTemplate: ""},
		},
	}
	err := cfg.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "interaction_template")
}
