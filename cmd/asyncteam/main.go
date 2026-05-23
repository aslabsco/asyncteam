package main

import (
	"context"
	"database/sql"
	"flag"
	"log/slog"
	"net/http"
	"os"

	_ "github.com/mattn/go-sqlite3"

	"github.com/asyncteam/asyncteam/internal/agent"
	"github.com/asyncteam/asyncteam/internal/config"
	"github.com/asyncteam/asyncteam/internal/db"
	"github.com/asyncteam/asyncteam/internal/server"
	"github.com/asyncteam/asyncteam/internal/session"
	"github.com/asyncteam/asyncteam/internal/stream"
)

func main() {
	var (
		dbPath  = flag.String("db", "./asyncteam.db", "SQLite database file path")
		addr    = flag.String("addr", ":8080", "HTTP server bind address")
		cfgPath = flag.String("config", "./config.yaml", "Global launcher config file path")
	)
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// Load and validate global config
	cfg, err := config.Load(*cfgPath)
	if err != nil {
		slog.Error("config load failed", "error", err)
		os.Exit(1)
	}
	slog.Info("config loaded", "launchers", len(cfg.Launchers))

	// Open SQLite database
	sqlDB, err := sql.Open("sqlite3", *dbPath)
	if err != nil {
		slog.Error("database open failed", "error", err)
		os.Exit(1)
	}
	defer sqlDB.Close()

	// Run migrations
	if err := db.Migrate(sqlDB); err != nil {
		slog.Error("database migration failed", "error", err)
		os.Exit(1)
	}
	slog.Info("database migrated")

	// Initialize services
	agentStore := agent.NewStore(sqlDB)
	sseHub := stream.NewHub()
	agentSvc := agent.NewService(agentStore, cfg, sseHub)
	launcherSvc := config.NewService(cfg)

	sessionStore := session.NewStore(sqlDB)
	interactionStore := session.NewInteractionStore(sqlDB)
	sessionSvc := session.NewService(sessionStore, interactionStore, agentSvc, cfg, sseHub)

	// Cleanup orphaned processes from previous crashes
	if err := sessionSvc.CleanupOrphans(context.Background()); err != nil {
		slog.Error("orphan cleanup failed", "error", err)
	}

	r := server.Router(agentSvc, launcherSvc, sessionSvc)
	slog.Info("server starting", "addr", *addr)
	if err := http.ListenAndServe(*addr, r); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}
