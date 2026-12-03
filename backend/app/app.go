package app

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"runtime"

	"cleanmydrive-ai/backend/config"
	"cleanmydrive-ai/backend/database"
	"cleanmydrive-ai/backend/discovery"
	"cleanmydrive-ai/backend/logger"
	"cleanmydrive-ai/backend/platform"
	winplatform "cleanmydrive-ai/backend/platform/windows"
)

const AppVersion = "0.1.0-phase1"

// AppInfo exposes diagnostics and runtime metadata to the frontend.
type AppInfo struct {
	Name       string `json:"name"`
	Version    string `json:"version"`
	Phase      string `json:"phase"`
	OS         string `json:"os"`
	Arch       string `json:"arch"`
	AppDataDir string `json:"app_data_dir"`
	ConfigPath string `json:"config_path"`
	DBPath     string `json:"db_path"`
	LogPath    string `json:"log_path"`
	DBHealthy  bool   `json:"db_healthy"`
}

// App is the Wails-bound application service facade.
type App struct {
	ctx        context.Context
	appDataDir string
	log        *logger.Logger
	cfg        *config.Manager
	db         *database.DB
	osAdapter  platform.OSAdapter
	discovery  *discovery.Service
	initErr    error
}

// NewApp constructs an unstarted App instance.
func NewApp() *App {
	return &App{}
}

// Startup initializes local storage, logging, SQLite, and platform adapters.
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx

	dataDir, err := logger.ResolveAppDataDir()
	if err != nil {
		a.initErr = fmt.Errorf("resolve app data dir: %w", err)
		return
	}
	a.appDataDir = dataDir

	logDir := filepath.Join(dataDir, "logs")
	appLogger, err := logger.New(logDir, slog.LevelInfo)
	if err != nil {
		a.initErr = fmt.Errorf("init logger: %w", err)
		return
	}
	a.log = appLogger

	cfgMgr, err := config.NewManager(dataDir)
	if err != nil {
		a.initErr = fmt.Errorf("init config: %w", err)
		a.log.Slog().Error("failed to initialize config", "error", err)
		return
	}
	a.cfg = cfgMgr

	dbPath := filepath.Join(dataDir, "cleanmydrive.db")
	db, err := database.Open(dbPath)
	if err != nil {
		a.initErr = fmt.Errorf("init database: %w", err)
		a.log.Slog().Error("failed to initialize database", "error", err)
		return
	}
	a.db = db

	a.osAdapter = winplatform.NewAdapter()
	a.discovery = discovery.NewService(a.osAdapter, a.db, a.log.Slog())

	if _, err := a.discovery.RefreshDrives(); err != nil {
		a.log.Slog().Warn("initial drive refresh failed", "error", err)
	}

	a.log.Slog().Info("CleanMyDrive AI started", "version", AppVersion, "data_dir", dataDir)
}

// Shutdown releases database and logger resources cleanly.
func (a *App) Shutdown(_ context.Context) {
	if a.log != nil {
		a.log.Slog().Info("CleanMyDrive AI shutting down")
	}
	if a.db != nil {
		_ = a.db.Close()
	}
	if a.log != nil {
		_ = a.log.Close()
	}
}

// GetAppInfo returns runtime status, paths, and SQLite health.
func (a *App) GetAppInfo() AppInfo {
	info := AppInfo{
		Name:       "CleanMyDrive AI",
		Version:    AppVersion,
		Phase:      "Phase 1: Foundation & Drive Discovery",
		OS:         runtime.GOOS,
		Arch:       runtime.GOARCH,
		AppDataDir: a.appDataDir,
	}
	if a.cfg != nil {
		info.ConfigPath = a.cfg.ConfigPath()
	}
	if a.db != nil {
		info.DBPath = a.db.Path()
		info.DBHealthy = a.db.Ping() == nil
	}
	if a.log != nil {
		info.LogPath = a.log.LogPath()
	}
	return info
}

// GetStorageOverview queries connected Windows drives and returns capacity metrics.
func (a *App) GetStorageOverview() (discovery.StorageOverview, error) {
	if a.initErr != nil {
		return discovery.StorageOverview{}, a.initErr
	}
	if a.discovery == nil {
		return discovery.StorageOverview{}, fmt.Errorf("discovery service not initialized")
	}
	return a.discovery.RefreshDrives()
}

// GetUserDirectories returns dynamically discovered user and system directory paths.
func (a *App) GetUserDirectories() (platform.UserDirectories, error) {
	if a.initErr != nil {
		return platform.UserDirectories{}, a.initErr
	}
	if a.discovery == nil {
		return platform.UserDirectories{}, fmt.Errorf("discovery service not initialized")
	}
	return a.discovery.GetUserDirectories()
}

// GetConfig returns the current persisted configuration.
func (a *App) GetConfig() (config.Config, error) {
	if a.initErr != nil {
		return config.Config{}, a.initErr
	}
	if a.cfg == nil {
		return config.DefaultConfig(), fmt.Errorf("config manager not initialized")
	}
	return a.cfg.Get(), nil
}

// UpdateConfig validates and persists updated settings.
func (a *App) UpdateConfig(cfg config.Config) (config.Config, error) {
	if a.initErr != nil {
		return config.Config{}, a.initErr
	}
	if a.cfg == nil {
		return config.Config{}, fmt.Errorf("config manager not initialized")
	}
	updated, err := a.cfg.Update(cfg)
	if err != nil {
		if a.log != nil {
			a.log.Slog().Warn("config update rejected", "error", err)
		}
		return config.Config{}, err
	}
	if a.log != nil {
		a.log.Slog().Info("config updated", "theme", updated.Theme, "ai_enabled", updated.AIEnabled)
	}
	return updated, nil
}

// ResetConfig restores default settings and persists them.
func (a *App) ResetConfig() (config.Config, error) {
	return a.UpdateConfig(config.DefaultConfig())
}
