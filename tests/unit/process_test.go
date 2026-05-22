package unit

import (
	"os/exec"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asyncteam/asyncteam/internal/config"
	"github.com/asyncteam/asyncteam/internal/session"
)

func TestStartProcessEcho(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping on windows")
	}

	var outputs []string
	onOutput := func(line string) {
		outputs = append(outputs, line)
	}
	onExit := func(err error) {}

	launcher := config.LauncherConfig{
		Binary:              "echo",
		Args:                []string{"hello", "{{.Prompt}}"},
		InteractionTemplate: "{{.Type}}: {{.Content}}\n",
	}

	proc, err := session.StartProcess("test", "/tmp", "world", launcher, onOutput, onExit)
	require.NoError(t, err)
	require.NotNil(t, proc)

	// Wait for process to finish
	time.Sleep(300 * time.Millisecond)
	assert.False(t, proc.IsRunning())
	assert.Contains(t, outputs, "hello world")
}

func TestFindProcessByPID(t *testing.T) {
	// Start a sleep process
	cmd := exec.Command("sleep", "5")
	require.NoError(t, cmd.Start())
	defer cmd.Process.Kill()

	found := session.FindProcessByPID(cmd.Process.Pid)
	assert.True(t, found)

	// Non-existent PID
	found = session.FindProcessByPID(99999)
	assert.False(t, found)
}
