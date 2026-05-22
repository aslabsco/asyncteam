package session

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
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
	mu       sync.Mutex
	done     chan struct{}
	onOutput func(string)
	onExit   func(error)
}

// StartProcess spawns a new AI process for the given agent configuration.
func StartProcess(agentName, folder, prompt string, launcher config.LauncherConfig, onOutput func(string), onExit func(error)) (*Process, error) {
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
	// Also capture stderr and merge into stdout stream
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start process: %w", err)
	}

	p := &Process{
		cmd:      cmd,
		stdin:    stdin,
		stdout:   stdout,
		done:     make(chan struct{}),
		onOutput: onOutput,
		onExit:   onExit,
	}

	// Pump stdout
	go p.pump(stdout, false)
	go p.pump(stderr, true)

	// Wait for exit
	go func() {
		err := cmd.Wait()
		close(p.done)
		if onExit != nil {
			onExit(err)
		}
	}()

	return p, nil
}

func (p *Process) pump(r io.Reader, isStderr bool) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		if isStderr {
			line = "[stderr] " + line
		}
		if p.onOutput != nil {
			p.onOutput(line)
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
	_, err = p.stdin.Write([]byte(buf.String()))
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

// FindProcessByPID checks if a process with the given PID exists.
func FindProcessByPID(pid int) bool {
	p, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	err = p.Signal(syscall.Signal(0))
	return err == nil
}
