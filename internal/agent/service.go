package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/asyncteam/asyncteam/internal/config"
	"github.com/asyncteam/asyncteam/internal/stream"
)

// Service provides business logic for agent management.
type Service struct {
	store     *Store
	cfg       *config.GlobalConfig
	hub       *stream.Hub
	launchers map[string]struct{}
}

// NewService creates a new agent service.
func NewService(store *Store, cfg *config.GlobalConfig, hub *stream.Hub) *Service {
	launchers := make(map[string]struct{}, len(cfg.Launchers))
	for id := range cfg.Launchers {
		launchers[id] = struct{}{}
	}
	return &Service{store: store, cfg: cfg, hub: hub, launchers: launchers}
}

// Create creates a new agent after validation.
func (s *Service) Create(ctx context.Context, a *Agent) (*Agent, error) {
	if err := a.Validate(); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}
	if a.Launcher == "" {
		a.Launcher = "kimi"
	}
	if err := a.ValidateLauncher(s.launchers); err != nil {
		return nil, err
	}
	if err := s.store.Create(ctx, a); err != nil {
		return nil, err
	}
	s.broadcast("agent_created", a)
	return a, nil
}

// GetByName retrieves an agent by name.
func (s *Service) GetByName(ctx context.Context, name string) (*Agent, error) {
	return s.store.GetByName(ctx, name)
}

// List returns all agents.
func (s *Service) List(ctx context.Context) ([]Agent, error) {
	return s.store.List(ctx)
}

// Update updates an existing agent.
func (s *Service) Update(ctx context.Context, name string, updates *Agent) (*Agent, error) {
	existing, err := s.store.GetByName(ctx, name)
	if err != nil {
		return nil, err
	}

	if updates.Folder != "" {
		existing.Folder = strings.TrimSpace(updates.Folder)
	}
	if updates.Prompt != "" {
		existing.Prompt = strings.TrimSpace(updates.Prompt)
	}
	if updates.Launcher != "" {
		existing.Launcher = strings.TrimSpace(updates.Launcher)
	}

	if err := existing.Validate(); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}
	if err := existing.ValidateLauncher(s.launchers); err != nil {
		return nil, err
	}

	if err := s.store.Update(ctx, name, existing); err != nil {
		return nil, err
	}
	s.broadcast("agent_updated", existing)
	return existing, nil
}

// Delete removes an agent if it has no active sessions.
func (s *Service) Delete(ctx context.Context, name string) error {
	a, err := s.store.GetByName(ctx, name)
	if err != nil {
		return err
	}
	active, err := s.store.HasActiveSession(ctx, a.ID)
	if err != nil {
		return err
	}
	if active {
		return fmt.Errorf("agent %q has an active run session", name)
	}
	if err := s.store.Delete(ctx, name); err != nil {
		return err
	}
	s.broadcast("agent_deleted", map[string]string{"name": name})
	return nil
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
