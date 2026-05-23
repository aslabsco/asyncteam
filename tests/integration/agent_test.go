package integration

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/require"

	"github.com/asyncteam/asyncteam/internal/agent"
	"github.com/asyncteam/asyncteam/internal/config"
	"github.com/asyncteam/asyncteam/internal/db"
	"github.com/asyncteam/asyncteam/internal/server"
)

func setupTestServer(t *testing.T) (*httptest.Server, *sql.DB, func()) {
	t.Helper()

	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")
	cfgPath := filepath.Join(tmpDir, "config.yaml")

	require.NoError(t, os.WriteFile(cfgPath, []byte(`
launchers:
  kimi:
    binary: kimi
    args: ["--prompt", "{{.Prompt}}"]
    interaction_template: "{{.Type}}: {{.Content}}\n"
`), 0644))

	cfg, err := config.Load(cfgPath)
	require.NoError(t, err)

	sqlDB, err := sql.Open("sqlite3", dbPath)
	require.NoError(t, err)
	require.NoError(t, db.Migrate(sqlDB))

	agentStore := agent.NewStore(sqlDB)
	agentSvc := agent.NewService(agentStore, cfg, nil)
	launcherSvc := config.NewService(cfg)

	r := server.Router(agentSvc, launcherSvc, nil)
	ts := httptest.NewServer(r)

	cleanup := func() {
		ts.Close()
		sqlDB.Close()
	}

	return ts, sqlDB, cleanup
}

func TestAgentCRUD(t *testing.T) {
	ts, _, cleanup := setupTestServer(t)
	defer cleanup()

	ctx := context.Background()
	client := ts.Client()
	base := ts.URL + "/api"

	// 1. Create agent
	body, _ := json.Marshal(map[string]string{
		"name":     "TestAgent",
		"folder":   "/tmp/test",
		"prompt":   "Test prompt",
		"launcher": "kimi",
	})
	resp, err := client.Post(base+"/agents", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	resp.Body.Close()

	// 2. List agents
	resp, err = client.Get(base + "/agents")
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var listResp struct {
		Agents []agent.Agent `json:"agents"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&listResp))
	resp.Body.Close()
	require.Len(t, listResp.Agents, 1)
	require.Equal(t, "TestAgent", listResp.Agents[0].Name)

	// 3. Get agent
	resp, err = client.Get(base + "/agents/TestAgent")
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var a agent.Agent
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&a))
	resp.Body.Close()
	require.Equal(t, "TestAgent", a.Name)

	// 4. Update agent
	upBody, _ := json.Marshal(map[string]string{
		"prompt":   "Updated prompt",
		"launcher": "kimi",
	})
	req, _ := http.NewRequestWithContext(ctx, http.MethodPut, base+"/agents/TestAgent", bytes.NewReader(upBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err = client.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	resp.Body.Close()

	// 5. Delete agent
	req, _ = http.NewRequestWithContext(ctx, http.MethodDelete, base+"/agents/TestAgent", nil)
	resp, err = client.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, resp.StatusCode)
	resp.Body.Close()

	// 6. Verify deletion
	resp, err = client.Get(base + "/agents/TestAgent")
	require.NoError(t, err)
	require.Equal(t, http.StatusNotFound, resp.StatusCode)
	resp.Body.Close()
}

func TestLauncherList(t *testing.T) {
	ts, _, cleanup := setupTestServer(t)
	defer cleanup()

	client := ts.Client()
	resp, err := client.Get(ts.URL + "/api/launchers")
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var lr struct {
		Launchers []config.LauncherInfo `json:"launchers"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&lr))
	resp.Body.Close()
	require.Len(t, lr.Launchers, 1)
	require.Equal(t, "kimi", lr.Launchers[0].ID)
}
