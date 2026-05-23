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

func TestEndToEndWorkflow(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")
	cfgPath := filepath.Join(tmpDir, "config.yaml")
	scriptPath := filepath.Join(tmpDir, "dummy_launcher.sh")

	script := `#!/bin/sh
sleep 0.2
echo "E2E started"
while IFS= read -r line; do
  echo "[E2E IN] $line"
done
`
	require.NoError(t, os.WriteFile(scriptPath, []byte(script), 0755))

	require.NoError(t, os.WriteFile(cfgPath, []byte(fmt.Sprintf(`
launchers:
  e2elauncher:
    binary: %s
    args: []
    interaction_template: "{{.Type}}: {{.Content}}\n"
`, scriptPath)), 0644))

	cfg, err := config.Load(cfgPath)
	require.NoError(t, err)

	sqlDB, err := sql.Open("sqlite3", dbPath)
	require.NoError(t, err)
	require.NoError(t, db.Migrate(sqlDB))
	defer sqlDB.Close()

	agentStore := agent.NewStore(sqlDB)
	launcherSvc := config.NewService(cfg)

	sessionStore := session.NewStore(sqlDB)
	interactionStore := session.NewInteractionStore(sqlDB)
	sseHub := stream.NewHub()
	agentSvc := agent.NewService(agentStore, cfg, sseHub)
	sessionSvc := session.NewService(sessionStore, interactionStore, agentSvc, cfg, sseHub)

	r := server.Router(agentSvc, launcherSvc, sessionSvc)
	ts := httptest.NewServer(r)
	defer ts.Close()

	client := ts.Client()
	base := ts.URL + "/api"

	// 1. Create agent
	body, _ := json.Marshal(map[string]string{
		"name":     "E2EAgent",
		"folder":   tmpDir,
		"prompt":   "e2e test prompt",
		"launcher": "e2elauncher",
	})
	resp, err := client.Post(base+"/agents", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	resp.Body.Close()

	// 2. List agents
	resp, err = client.Get(base + "/agents")
	require.NoError(t, err)
	var listAgents struct {
		Agents []agent.Agent `json:"agents"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&listAgents))
	resp.Body.Close()
	require.Len(t, listAgents.Agents, 1)

	// 3. Start agent
	resp, err = client.Post(base+"/agents/E2EAgent/start", "", nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	var startResp struct {
		SessionID int64     `json:"session_id"`
		Status    string    `json:"status"`
		StartedAt time.Time `json:"started_at"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&startResp))
	resp.Body.Close()
	require.Equal(t, "running", startResp.Status)

	// 4. Get session details
	resp, err = client.Get(base + fmt.Sprintf("/sessions/%d", startResp.SessionID))
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var sess session.RunSession
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&sess))
	resp.Body.Close()
	require.Equal(t, "running", sess.Status)

	// Give process time to emit
	time.Sleep(1 * time.Second)

	// 5. Verify output chunks
	resp, err = client.Get(base + fmt.Sprintf("/sessions/%d/chunks", startResp.SessionID))
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var chunksResp struct {
		Chunks []session.OutputChunk `json:"chunks"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&chunksResp))
	resp.Body.Close()
	require.NotEmpty(t, chunksResp.Chunks)
	require.Equal(t, "E2E started\n", chunksResp.Chunks[0].Content)

	// 6. Send interactions
	for _, itype := range []string{"approve", "reject"} {
		ib, _ := json.Marshal(map[string]string{"type": itype})
		resp, err = client.Post(base+fmt.Sprintf("/sessions/%d/interactions", startResp.SessionID), "application/json", bytes.NewReader(ib))
		require.NoError(t, err)
		require.Equal(t, http.StatusCreated, resp.StatusCode)
		resp.Body.Close()
	}
	cmBody, _ := json.Marshal(map[string]string{"type": "comment", "content": "e2e comment"})
	resp, err = client.Post(base+fmt.Sprintf("/sessions/%d/interactions", startResp.SessionID), "application/json", bytes.NewReader(cmBody))
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	resp.Body.Close()

	// 7. List interactions
	resp, err = client.Get(base + fmt.Sprintf("/sessions/%d/interactions", startResp.SessionID))
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var interResp struct {
		Interactions []session.Interaction `json:"interactions"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&interResp))
	resp.Body.Close()
	require.Len(t, interResp.Interactions, 3)

	// 8. Stop agent
	resp, err = client.Post(base+"/agents/E2EAgent/stop", "", nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var stopResp struct {
		SessionID int64      `json:"session_id"`
		Status    string     `json:"status"`
		EndedAt   *time.Time `json:"ended_at"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&stopResp))
	resp.Body.Close()
	require.Equal(t, "terminated", stopResp.Status)
	require.NotNil(t, stopResp.EndedAt)

	// 9. Verify session ended
	resp, err = client.Get(base + fmt.Sprintf("/sessions/%d", startResp.SessionID))
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var finalSess session.RunSession
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&finalSess))
	resp.Body.Close()
	require.Equal(t, "terminated", finalSess.Status)
}
