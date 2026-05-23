package integration

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/require"

	"github.com/asyncteam/asyncteam/internal/agent"
	"github.com/asyncteam/asyncteam/internal/config"
	"github.com/asyncteam/asyncteam/internal/db"
	"github.com/asyncteam/asyncteam/internal/server"
	"github.com/asyncteam/asyncteam/internal/session"
	"github.com/asyncteam/asyncteam/internal/stream"
)

func setupInteractionServer(t *testing.T) (*httptest.Server, *sql.DB, string, func()) {
	t.Helper()

	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")
	cfgPath := filepath.Join(tmpDir, "config.yaml")
	scriptPath := filepath.Join(tmpDir, "dummy_launcher.sh")

	// Create a dummy launcher script that echoes stdin lines prefixed with [IN]
	script := `#!/bin/sh
echo "started"
while IFS= read -r line; do
  echo "[IN] $line"
done
`
	require.NoError(t, os.WriteFile(scriptPath, []byte(script), 0755))

	require.NoError(t, os.WriteFile(cfgPath, []byte(fmt.Sprintf(`
launchers:
  testlauncher:
    binary: %s
    args: []
    interaction_template: "{{.Type}}: {{.Content}}\n"
`, scriptPath)), 0644))

	cfg, err := config.Load(cfgPath)
	require.NoError(t, err)

	sqlDB, err := sql.Open("sqlite3", dbPath)
	require.NoError(t, err)
	require.NoError(t, db.Migrate(sqlDB))

	agentStore := agent.NewStore(sqlDB)
	launcherSvc := config.NewService(cfg)

	sessionStore := session.NewStore(sqlDB)
	interactionStore := session.NewInteractionStore(sqlDB)
	sseHub := stream.NewHub()
	agentSvc := agent.NewService(agentStore, cfg, sseHub)
	sessionSvc := session.NewService(sessionStore, interactionStore, agentSvc, cfg, sseHub)

	r := server.Router(agentSvc, launcherSvc, sessionSvc)
	ts := httptest.NewServer(r)

	cleanup := func() {
		ts.Close()
		sqlDB.Close()
	}

	return ts, sqlDB, tmpDir, cleanup
}

func TestInteractionLifecycle(t *testing.T) {
	ts, _, _, cleanup := setupInteractionServer(t)
	defer cleanup()

	client := ts.Client()
	base := ts.URL + "/api"

	// 1. Create agent
	body, _ := json.Marshal(map[string]string{
		"name":     "InteractAgent",
		"folder":   t.TempDir(),
		"prompt":   "test prompt",
		"launcher": "testlauncher",
	})
	resp, err := client.Post(base+"/agents", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	resp.Body.Close()

	// 2. Start agent
	resp, err = client.Post(base+"/agents/InteractAgent/start", "", nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	var startResp struct {
		SessionID int64 `json:"session_id"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&startResp))
	resp.Body.Close()
	require.Greater(t, startResp.SessionID, int64(0))

	// Give the process a moment to start
	time.Sleep(200 * time.Millisecond)

	// 3. Send approval
	apBody, _ := json.Marshal(map[string]string{"type": "approve"})
	resp, err = client.Post(base+fmt.Sprintf("/sessions/%d/interactions", startResp.SessionID), "application/json", bytes.NewReader(apBody))
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	resp.Body.Close()

	// 4. Send comment
	cmBody, _ := json.Marshal(map[string]string{"type": "comment", "content": "test comment"})
	resp, err = client.Post(base+fmt.Sprintf("/sessions/%d/interactions", startResp.SessionID), "application/json", bytes.NewReader(cmBody))
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	resp.Body.Close()

	// 5. List interactions
	resp, err = client.Get(base + fmt.Sprintf("/sessions/%d/interactions", startResp.SessionID))
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var listResp struct {
		Interactions []map[string]interface{} `json:"interactions"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&listResp))
	resp.Body.Close()
	require.Len(t, listResp.Interactions, 2)

	// 6. Stop agent
	resp, err = client.Post(base+"/agents/InteractAgent/stop", "", nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	resp.Body.Close()
}

func TestInteractionNotRunning(t *testing.T) {
	ts, _, _, cleanup := setupInteractionServer(t)
	defer cleanup()

	client := ts.Client()
	base := ts.URL + "/api"

	// Create agent without starting
	body, _ := json.Marshal(map[string]string{
		"name":     "IdleAgent",
		"folder":   t.TempDir(),
		"prompt":   "test",
		"launcher": "testlauncher",
	})
	resp, err := client.Post(base+"/agents", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	resp.Body.Close()

	// Try to send interaction to session 999 (doesn't exist)
	apBody, _ := json.Marshal(map[string]string{"type": "approve"})
	resp, err = client.Post(base+"/sessions/999/interactions", "application/json", bytes.NewReader(apBody))
	require.NoError(t, err)
	require.Equal(t, http.StatusNotFound, resp.StatusCode)
	resp.Body.Close()
}
