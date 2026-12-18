package app

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"runtime"

	"cleanmydrive-ai/backend/analyzer"
	"cleanmydrive-ai/backend/cleanup"
	"cleanmydrive-ai/backend/config"
	"cleanmydrive-ai/backend/database"
	"cleanmydrive-ai/backend/discovery"
	"cleanmydrive-ai/backend/logger"
	"cleanmydrive-ai/backend/platform"
	winplatform "cleanmydrive-ai/backend/platform/windows"
	"cleanmydrive-ai/backend/quarantine"
	"cleanmydrive-ai/backend/safety"
	"cleanmydrive-ai/backend/scanner"
	"cleanmydrive-ai/backend/simulator"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

const AppVersion = "0.4.0-phase4"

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
	scanner    *scanner.Service
	analyzer   *analyzer.Service
	safety     *safety.Engine
	simulator  *simulator.Simulator
	quarantine *quarantine.Manager
	cleanup    *cleanup.Executor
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
	a.scanner = scanner.NewService(
		a.osAdapter,
		a.db,
		a.cfg,
		a.log.Slog(),
		func(eventName string, data ...any) {
			if a.ctx != nil {
				wailsruntime.EventsEmit(a.ctx, eventName, data...)
			}
		},
	)

	if _, err := a.discovery.RefreshDrives(); err != nil {
		a.log.Slog().Warn("initial drive refresh failed", "error", err)
	}

	analyzerSvc, err := analyzer.NewService(a.osAdapter, a.db, a.log.Slog())
	if err != nil {
		a.log.Slog().Error("failed to initialize analyzer", "error", err)
	} else {
		a.analyzer = analyzerSvc
	}

	a.safety = safety.NewEngine(a.osAdapter, a.cfg)
	a.simulator = simulator.NewSimulator(a.osAdapter, a.safety)

	qDir := filepath.Join(dataDir, "Quarantine")
	qMgr, err := quarantine.NewManager(qDir, a.cfg.Get().QuarantineRetentionDays)
	if err != nil {
		a.log.Slog().Error("failed to initialize quarantine manager", "error", err)
	} else {
		a.quarantine = qMgr
		_, _ = qMgr.PurgeExpired()
	}

	a.cleanup = cleanup.NewExecutor(a.osAdapter, a.db, a.cfg, a.safety, a.quarantine, a.log.Slog())

	a.log.Slog().Info("CleanMyDrive AI started", "version", AppVersion, "data_dir", dataDir)
}

// Shutdown cancels any active scan and releases database and logger resources cleanly.
func (a *App) Shutdown(_ context.Context) {
	if a.scanner != nil {
		_ = a.scanner.CancelScan()
	}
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
		Phase:      "Phase 4: Safety Engine, Simulator & Cleanup",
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

// StartScan starts an asynchronous filesystem scan and returns its scan_id.
func (a *App) StartScan(mode string, targetPath string) (string, error) {
	if a.initErr != nil {
		return "", a.initErr
	}
	if a.scanner == nil {
		return "", fmt.Errorf("scanner service not initialized")
	}
	return a.scanner.StartScan(scanner.ScanMode(mode), targetPath)
}

// CancelScan cancels the currently running scan if one is active.
func (a *App) CancelScan() error {
	if a.scanner == nil {
		return nil
	}
	return a.scanner.CancelScan()
}

// GetLatestScan returns the most recent completed or cancelled scan summary.
func (a *App) GetLatestScan(drivePath string) (*scanner.ScanSummary, error) {
	if a.initErr != nil {
		return nil, a.initErr
	}
	if a.scanner == nil {
		return nil, fmt.Errorf("scanner service not initialized")
	}
	return a.scanner.GetLatestSummary(drivePath)
}

// GetScanChildren returns child directories for drill-down browsing in Storage Analyzer.
func (a *App) GetScanChildren(
	scanID string,
	parentPath string,
	search string,
	minSizeBytes int64,
	statusFilter string,
) ([]scanner.DirNode, error) {
	if a.initErr != nil {
		return nil, a.initErr
	}
	if a.scanner == nil {
		return nil, fmt.Errorf("scanner service not initialized")
	}
	return a.scanner.GetChildren(scanID, parentPath, search, minSizeBytes, statusFilter)
}

// GetScanHistory returns recent scan sessions.
func (a *App) GetScanHistory(limit int) ([]scanner.ScanSession, error) {
	if a.initErr != nil {
		return nil, a.initErr
	}
	if a.scanner == nil {
		return nil, fmt.Errorf("scanner service not initialized")
	}
	return a.scanner.GetSessions(limit)
}

// RunDetection executes rule matching, App Footprint Detective, AI Model Manager, and Project Lifecycle detection.
func (a *App) RunDetection(scanID string) (*analyzer.DetectionReport, error) {
	if a.initErr != nil {
		return nil, a.initErr
	}
	if a.analyzer == nil {
		return nil, fmt.Errorf("analyzer service not initialized")
	}
	return a.analyzer.RunDetection(scanID)
}

// GetLatestDetection returns the most recent detection report if already run.
func (a *App) GetLatestDetection() (*analyzer.DetectionReport, error) {
	if a.initErr != nil {
		return nil, a.initErr
	}
	if a.analyzer == nil {
		return nil, fmt.Errorf("analyzer service not initialized")
	}
	return a.analyzer.GetLatestReport(), nil
}

// GetRuleCatalog returns all loaded detection rules and their enabled states.
func (a *App) GetRuleCatalog() ([]analyzer.RuleSummary, error) {
	if a.initErr != nil {
		return nil, a.initErr
	}
	if a.analyzer == nil {
		return nil, fmt.Errorf("analyzer service not initialized")
	}
	return a.analyzer.GetRuleCatalog(), nil
}

// SetRuleEnabled enables or disables an individual detection rule.
func (a *App) SetRuleEnabled(ruleID string, enabled bool) error {
	if a.initErr != nil {
		return a.initErr
	}
	if a.analyzer == nil {
		return fmt.Errorf("analyzer service not initialized")
	}
	return a.analyzer.SetRuleEnabled(ruleID, enabled)
}

// SimulateCleanup runs the deterministic What-If Storage Simulator for selected match IDs.
func (a *App) SimulateCleanup(matchIDs []string) (simulator.SimulationResult, error) {
	if a.initErr != nil {
		return simulator.SimulationResult{}, a.initErr
	}
	if a.analyzer == nil || a.simulator == nil {
		return simulator.SimulationResult{}, fmt.Errorf("simulator not initialized")
	}
	candidates := a.analyzer.GetMatchesByIDs(matchIDs)
	return a.simulator.Simulate(candidates)
}

// BuildCleanupPreview generates a mandatory Dry-Run Preview with Safety filtering and Evidence Scores.
func (a *App) BuildCleanupPreview(matchIDs []string) (cleanup.CleanupPreview, error) {
	if a.initErr != nil {
		return cleanup.CleanupPreview{}, a.initErr
	}
	if a.analyzer == nil || a.cleanup == nil {
		return cleanup.CleanupPreview{}, fmt.Errorf("cleanup executor not initialized")
	}
	candidates := a.analyzer.GetMatchesByIDs(matchIDs)
	return a.cleanup.BuildPreview(candidates)
}

// ExecuteCleanup performs approved Recycle Bin / Quarantine cleanup and logs audit records.
func (a *App) ExecuteCleanup(matchIDs []string) (cleanup.ExecutionReport, error) {
	if a.initErr != nil {
		return cleanup.ExecutionReport{}, a.initErr
	}
	if a.analyzer == nil || a.cleanup == nil {
		return cleanup.ExecutionReport{}, fmt.Errorf("cleanup executor not initialized")
	}
	candidates := a.analyzer.GetMatchesByIDs(matchIDs)
	return a.cleanup.Execute(candidates)
}

// GetCleanupHistory returns recent cleanup audit log entries.
func (a *App) GetCleanupHistory(limit int) ([]cleanup.HistoryRecord, error) {
	if a.initErr != nil {
		return nil, a.initErr
	}
	if a.cleanup == nil {
		return nil, fmt.Errorf("cleanup executor not initialized")
	}
	return a.cleanup.GetHistory(limit)
}

// RestoreQuarantineItem restores a quarantined item back to its original path.
func (a *App) RestoreQuarantineItem(cleanupID string) error {
	if a.initErr != nil {
		return a.initErr
	}
	if a.cleanup == nil {
		return fmt.Errorf("cleanup executor not initialized")
	}
	return a.cleanup.RestoreQuarantined(cleanupID)
}
