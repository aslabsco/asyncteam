package session

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/asyncteam/asyncteam/internal/agent"
	"github.com/asyncteam/asyncteam/internal/config"
	"github.com/asyncteam/asyncteam/internal/stream"
)

// Service provides session lifecycle management.
type Service struct {
	store      *Store
	iStore     *InteractionStore
	agentSvc   *agent.Service
	cfg        *config.GlobalConfig
	hub        *stream.Hub
	mu         sync.RWMutex
	processes  map[int64]*Process // sessionID -> process
	seqCounter map[int64]int      // sessionID -> next sequence
	chunkChans map[int64]chan OutputChunk
}

// NewService creates a new session service.
func NewService(store *Store, iStore *InteractionStore, agentSvc *agent.Service, cfg *config.GlobalConfig, hub *stream.Hub) *Service {
	return &Service{
		store:      store,
		iStore:     iStore,
		agentSvc:   agentSvc,
		cfg:        cfg,
		hub:        hub,
		processes:  make(map[int64]*Process),
		seqCounter: make(map[int64]int),
		chunkChans: make(map[int64]chan OutputChunk),
	}
}

// StartAgent starts a new run session for the given agent.
func (s *Service) StartAgent(ctx context.Context, agentName string) (*RunSession, error) {
	a, err := s.agentSvc.GetByName(ctx, agentName)
	if err != nil {
		return nil, err
	}

	if a.Folder == "" || a.Prompt == "" {
		return nil, fmt.Errorf("agent must have folder and prompt configured")
	}

	if _, err := os.Stat(a.Folder); os.IsNotExist(err) {
		return nil, fmt.Errorf("folder does not exist: %s", a.Folder)
	}

	// Check for active session
	active, err := s.store.GetActiveSessionForAgent(ctx, a.ID)
	if err != nil {
		return nil, err
	}
	if active != nil {
		return nil, fmt.Errorf("agent already has an active session")
	}

	launcher, ok := s.cfg.GetLauncher(a.Launcher)
	if !ok {
		return nil, fmt.Errorf("launcher %q not found in config", a.Launcher)
	}

	// Verify binary exists
	if _, err := os.Stat(launcher.Binary); os.IsNotExist(err) {
		// Try $PATH lookup
		if _, lookErr := exec.LookPath(launcher.Binary); lookErr != nil {
			return nil, fmt.Errorf("launcher binary %q not found in PATH", launcher.Binary)
		}
	}

	// Create the process but don't start pumps yet
	proc, err := NewProcess(a.Name, a.Folder, a.Prompt, launcher)
	if err != nil {
		return nil, fmt.Errorf("failed to start process: %w", err)
	}

	// Create session record with PID
	session, err := s.store.CreateSession(ctx, a.ID, proc.PID())
	if err != nil {
		_ = proc.Stop()
		return nil, err
	}
	sessionID := session.ID

	// Start buffering worker
	ch := make(chan OutputChunk, 100)
	s.mu.Lock()
	s.chunkChans[sessionID] = ch
	s.mu.Unlock()
	go s.bufferWorker(sessionID, ch)

	// Wire callbacks and start pumps — no race window
	proc.Start(
		func(line string) { s.handleOutput(sessionID, line) },
		func(err error) { s.handleExit(sessionID, err) },
	)

	s.mu.Lock()
	s.processes[sessionID] = proc
	s.seqCounter[sessionID] = 0
	s.mu.Unlock()

	// Broadcast status
	s.hub.Broadcast(sessionID, stream.Event{
		Name: "status",
		Data: mustJSON(map[string]string{"status": "running"}),
	})

	s.broadcast("session_started", map[string]interface{}{
		"agent_name": a.Name,
		"session_id": sessionID,
		"status":     "running",
	})

	return session, nil
}

// StopAgent stops the active run session for an agent.
func (s *Service) StopAgent(ctx context.Context, agentName string) (*RunSession, error) {
	a, err := s.agentSvc.GetByName(ctx, agentName)
	if err != nil {
		return nil, err
	}

	active, err := s.store.GetActiveSessionForAgent(ctx, a.ID)
	if err != nil {
		return nil, err
	}
	if active == nil {
		return nil, fmt.Errorf("no active session for agent %q", agentName)
	}

	s.mu.Lock()
	proc, ok := s.processes[active.ID]
	s.mu.Unlock()

	if ok && proc.IsRunning() {
		_ = proc.Stop()
	}

	if err := s.store.FinishSession(ctx, active.ID, "terminated"); err != nil {
		return nil, err
	}

	s.mu.Lock()
	delete(s.processes, active.ID)
	delete(s.seqCounter, active.ID)
	ch, chOk := s.chunkChans[active.ID]
	delete(s.chunkChans, active.ID)
	s.mu.Unlock()

	if chOk {
		close(ch)
	}

	active.Status = "terminated"
	now := time.Now().UTC()
	active.EndedAt = &now
	fs := "terminated"
	active.FinalStatus = &fs

	s.hub.Broadcast(active.ID, stream.Event{
		Name: "status",
		Data: mustJSON(map[string]string{"status": "terminated"}),
	})

	s.broadcast("session_stopped", map[string]interface{}{
		"agent_name": agentName,
		"session_id": active.ID,
		"status":     "terminated",
	})

	return active, nil
}

// GetSession retrieves a session by ID.
func (s *Service) GetSession(ctx context.Context, id int64) (*RunSession, error) {
	return s.store.GetSession(ctx, id)
}

// GetChunks returns output chunks for a session.
func (s *Service) GetChunks(ctx context.Context, sessionID int64, after int) ([]OutputChunk, error) {
	return s.store.GetChunks(ctx, sessionID, after)
}

// Hub returns the SSE hub.
func (s *Service) Hub() *stream.Hub {
	return s.hub
}

// SendInteraction sends an interaction to a running session.
func (s *Service) SendInteraction(ctx context.Context, sessionID int64, interactionType, content string) (*Interaction, error) {
	slog.Info("sending interaction", "session", sessionID, "type", interactionType, "content", content)
	session, err := s.store.GetSession(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if session.Status != "running" {
		return nil, fmt.Errorf("session is not running")
	}

	s.mu.RLock()
	proc, ok := s.processes[sessionID]
	s.mu.RUnlock()
	if !ok || !proc.IsRunning() {
		return nil, fmt.Errorf("no active process for session")
	}

	// Get agent to resolve launcher
	agentObj, err := s.agentSvc.GetByName(ctx, session.AgentName)
	if err != nil {
		return nil, fmt.Errorf("agent not found: %w", err)
	}
	launcher, ok := s.cfg.GetLauncher(agentObj.Launcher)
	if !ok {
		return nil, fmt.Errorf("launcher %q not found", agentObj.Launcher)
	}

	if err := proc.WriteInteraction(launcher, interactionType, content); err != nil {
		return nil, fmt.Errorf("failed to write interaction: %w", err)
	}

	var dbContent string
	if interactionType == "comment" {
		dbContent = content
	}
	return s.iStore.Create(ctx, sessionID, interactionType, dbContent)
}

// ListInteractions returns interactions for a session.
func (s *Service) ListInteractions(ctx context.Context, sessionID int64) ([]Interaction, error) {
	return s.iStore.ListBySession(ctx, sessionID)
}

// GetActiveSessionForAgent returns the running session for an agent, if any.
func (s *Service) GetActiveSessionForAgent(ctx context.Context, agentID int64) (*RunSession, error) {
	return s.store.GetActiveSessionForAgent(ctx, agentID)
}

// CleanupOrphans terminates orphaned processes and marks sessions as failed.
func (s *Service) CleanupOrphans(ctx context.Context) error {
	sessions, err := s.store.ListRunningSessions(ctx)
	if err != nil {
		return err
	}
	for _, rs := range sessions {
		if rs.PID > 0 && FindProcessByPID(rs.PID) {
			slog.Info("terminating orphaned process", "session", rs.ID, "pid", rs.PID)
			if p, err := os.FindProcess(rs.PID); err == nil {
				_ = p.Kill()
			}
		}
		if err := s.store.FinishSession(ctx, rs.ID, "failed"); err != nil {
			slog.Error("failed to mark orphaned session as failed", "session", rs.ID, "error", err)
		}
	}
	return nil
}

func (s *Service) handleOutput(sessionID int64, line string) {
	s.mu.Lock()
	seq := s.seqCounter[sessionID]
	s.seqCounter[sessionID] = seq + 1
	ch := s.chunkChans[sessionID]
	s.mu.Unlock()

	if ch != nil {
		ch <- OutputChunk{
			RunSessionID: sessionID,
			Sequence:     seq,
			Content:      line,
			CreatedAt:    time.Now().UTC(),
		}
	}
}

func (s *Service) bufferWorker(sessionID int64, ch chan OutputChunk) {
	var buffer []OutputChunk
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()

	flush := func() {
		if len(buffer) == 0 {
			return
		}
		if err := s.store.InsertOutputChunks(context.Background(), buffer); err != nil {
			slog.Error("failed to insert output chunks", "session", sessionID, "error", err)
		}

		evts := make([]stream.Event, 0, len(buffer))
		for _, c := range buffer {
			data, _ := json.Marshal(map[string]interface{}{
				"sequence":   c.Sequence,
				"content":    c.Content,
				"created_at": c.CreatedAt.Format("2006-01-02T15:04:05Z"),
			})
			evts = append(evts, stream.Event{Name: "chunk", Data: data})
		}
		s.hub.BroadcastMany(sessionID, evts)
		buffer = buffer[:0]
	}

	for {
		select {
		case chunk, ok := <-ch:
			if !ok {
				flush()
				return
			}
			buffer = append(buffer, chunk)
			if len(buffer) >= 10 {
				flush()
			}
		case <-ticker.C:
			flush()
		}
	}
}

func (s *Service) handleExit(sessionID int64, err error) {
	ctx := context.Background()

	// Check current session status — don't overwrite if already marked (e.g., terminated by user)
	session, dbErr := s.store.GetSession(ctx, sessionID)
	if dbErr != nil {
		slog.Error("failed to get session for exit handler", "session", sessionID, "error", dbErr)
	}

	// Close the buffering channel
	s.mu.Lock()
	ch, ok := s.chunkChans[sessionID]
	delete(s.chunkChans, sessionID)
	s.mu.Unlock()
	if ok {
		close(ch)
	}

	if session != nil && session.Status != "running" {
		// Session already finished by an explicit action (e.g., StopAgent)
		// Just clean up in-memory state
		s.mu.Lock()
		delete(s.processes, sessionID)
		delete(s.seqCounter, sessionID)
		s.mu.Unlock()
		return
	}

	status := "completed"
	if err != nil {
		status = "failed"
	}

	if dbErr := s.store.FinishSession(ctx, sessionID, status); dbErr != nil {
		slog.Error("failed to finish session", "session", sessionID, "error", dbErr)
	}

	s.mu.Lock()
	delete(s.processes, sessionID)
	delete(s.seqCounter, sessionID)
	s.mu.Unlock()

	s.hub.Broadcast(sessionID, stream.Event{
		Name: "status",
		Data: mustJSON(map[string]string{"status": status}),
	})

	if session != nil {
		s.broadcast("session_exited", map[string]interface{}{
			"agent_name": session.AgentName,
			"session_id": sessionID,
			"status":     status,
		})
	}
}

func (s *Service) broadcast(name string, data interface{}) {
	if s.hub == nil {
		return
	}
	b, _ := json.Marshal(data)
	s.hub.Broadcast(stream.SystemID, stream.Event{
		Name: name,
		Data: b,
	})
}

func mustJSON(v interface{}) []byte {
	b, _ := json.Marshal(v)
	return b
}
