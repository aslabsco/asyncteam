package session

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"text/template"
	"time"

	"github.com/asyncteam/asyncteam/internal/config"
)

// Process manages a single AI subprocess.
type Process struct {
	cmd      *exec.Cmd
	stdin    io.WriteCloser
	stdout   io.ReadCloser
	stderr   io.ReadCloser
	mu       sync.Mutex
	done     chan struct{}
	onOutput func(string)
	onExit   func(error)
}

// NewProcess creates the subprocess, sets up pipes, and starts the OS process.
// Pump goroutines are NOT started yet — call Start() after wiring callbacks.
func NewProcess(agentName, folder, prompt string, launcher config.LauncherConfig) (*Process, error) {
	// Build argument list by templating each arg
	type tmplData struct {
		Prompt string
		Folder string
	}
	data := tmplData{Prompt: prompt, Folder: folder}

	args := make([]string, 0, len(launcher.Args))
	for _, a := range launcher.Args {
		tmpl, err := template.New("arg").Parse(a)
		if err != nil {
			return nil, fmt.Errorf("invalid arg template %q: %w", a, err)
		}
		var buf bytes.Buffer
		if err := tmpl.Execute(&buf, data); err != nil {
			return nil, fmt.Errorf("failed to execute arg template %q: %w", a, err)
		}
		args = append(args, buf.String())
	}

	cmd := exec.Command(launcher.Binary, args...)
	cmd.Dir = folder

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stdin pipe: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start process: %w", err)
	}

	return &Process{
		cmd:    cmd,
		stdin:  stdin,
		stdout: stdout,
		stderr: stderr,
		done:   make(chan struct{}),
	}, nil
}

// Start begins pumping stdout/stderr and waiting for process exit.
// Callbacks must be set before calling Start.
func (p *Process) Start(onOutput func(string), onExit func(error)) {
	p.onOutput = onOutput
	p.onExit = onExit

	go p.pump(p.stdout, false)
	go p.pump(p.stderr, true)

	go func() {
		err := p.cmd.Wait()
		close(p.done)
		if onExit != nil {
			onExit(err)
		}
	}()
}

func (p *Process) pump(r io.Reader, isStderr bool) {
	reader := bufio.NewReaderSize(r, 4096)
	buf := make([]byte, 4096)
	for {
		n, err := reader.Read(buf)
		if n > 0 {
			chunk := string(buf[:n])
			if isStderr {
				chunk = "[stderr] " + chunk
			}
			if p.onOutput != nil {
				p.onOutput(chunk)
			}
		}
		if err != nil {
			if err != io.EOF && !isPipeClosed(err) {
				slog.Error("pump read error", "isStderr", isStderr, "error", err)
			}
			break
		}
	}
}

// WriteInteraction formats an interaction using the launcher template and writes to stdin.
func (p *Process) WriteInteraction(launcher config.LauncherConfig, interactionType, content string) error {
	tmpl, err := template.New("interaction").Parse(launcher.InteractionTemplate)
	if err != nil {
		return fmt.Errorf("invalid interaction template: %w", err)
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, map[string]string{
		"Type":    interactionType,
		"Content": content,
	}); err != nil {
		return fmt.Errorf("failed to execute interaction template: %w", err)
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	raw := buf.String()
	slog.Info("writing to stdin", "type", interactionType, "raw", raw)
	_, err = p.stdin.Write([]byte(raw))
	if err != nil {
		slog.Error("failed to write to stdin", "type", interactionType, "error", err)
	}
	return err
}

// Stop terminates the process gracefully (SIGTERM) then forcefully (SIGKILL).
func (p *Process) Stop() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.cmd.Process == nil {
		return nil
	}

	// Send SIGTERM first
	_ = p.cmd.Process.Signal(syscall.SIGTERM)

	// Give it a moment, then SIGKILL if still running
	go func() {
		time.Sleep(5 * time.Second)
		select {
		case <-p.done:
			return
		default:
			_ = p.cmd.Process.Kill()
		}
	}()

	return nil
}

// PID returns the OS process ID.
func (p *Process) PID() int {
	if p.cmd.Process != nil {
		return p.cmd.Process.Pid
	}
	return 0
}

// IsRunning checks if the process is still active.
func (p *Process) IsRunning() bool {
	select {
	case <-p.done:
		return false
	default:
		return true
	}
}

func isPipeClosed(err error) bool {
	if err == nil {
		return false
	}
	// Common errors when a pipe is closed after process exit
	return err.Error() == "read |0: file already closed" ||
		err.Error() == "file already closed"
}

// FindProcessByPID checks if a process with the given PID exists.
func FindProcessByPID(pid int) bool {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	err = proc.Signal(syscall.Signal(0))
	return err == nil
}
