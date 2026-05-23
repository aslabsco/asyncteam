package unit

import (
	"os/exec"
	"runtime"
	"sync"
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

	var mu sync.Mutex
	var outputs []string
	onOutput := func(line string) {
		mu.Lock()
		defer mu.Unlock()
		outputs = append(outputs, line)
	}
	onExit := func(err error) {}

	launcher := config.LauncherConfig{
		Binary:              "echo",
		Args:                []string{"-n", "hello", "{{.Prompt}}"},
		InteractionTemplate: "{{.Type}}: {{.Content}}\n",
	}

	proc, err := session.NewProcess("test", "/tmp", "world", launcher)
	require.NoError(t, err)
	require.NotNil(t, proc)

	proc.Start(onOutput, onExit)

	// Wait for process to finish
	time.Sleep(300 * time.Millisecond)
	assert.False(t, proc.IsRunning())

	// Echo outputs "hello world" (echo adds a space between args and a trailing newline)
	mu.Lock()
	combined := ""
	for _, o := range outputs {
		combined += o
	}
	mu.Unlock()
	assert.Contains(t, combined, "hello world")
}

func TestProcessLargeOutput(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping on windows")
	}

	var mu sync.Mutex
	var outputs []string
	onOutput := func(chunk string) {
		mu.Lock()
		defer mu.Unlock()
		outputs = append(outputs, chunk)
	}

	// Generate a very long single-line output (>100KB without newlines) using python
	launcher := config.LauncherConfig{
		Binary:              "python3",
		Args:                []string{"-c", "print('x' * 200000, end='')"},
		InteractionTemplate: "{{.Type}}: {{.Content}}\n",
	}

	proc, err := session.NewProcess("test", "/tmp", "world", launcher)
	require.NoError(t, err)

	proc.Start(onOutput, nil)
	time.Sleep(500 * time.Millisecond)

	// Verify we captured the long output (may be split across chunks)
	mu.Lock()
	combined := ""
	for _, o := range outputs {
		combined += o
	}
	mu.Unlock()
	assert.Equal(t, 200000, len(combined), "long output should not be truncated")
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
