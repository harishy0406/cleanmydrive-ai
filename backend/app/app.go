package app

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"cleanmydrive-ai/backend/ai"
	"cleanmydrive-ai/backend/analyzer"
	"cleanmydrive-ai/backend/budgets"
	"cleanmydrive-ai/backend/cleanup"
	"cleanmydrive-ai/backend/config"
	"cleanmydrive-ai/backend/database"
	"cleanmydrive-ai/backend/discovery"
	"cleanmydrive-ai/backend/leaks"
	"cleanmydrive-ai/backend/logger"
	"cleanmydrive-ai/backend/memory"
	"cleanmydrive-ai/backend/optimizer"
	"cleanmydrive-ai/backend/platform"
	winplatform "cleanmydrive-ai/backend/platform/windows"
	"cleanmydrive-ai/backend/quarantine"
	"cleanmydrive-ai/backend/relocator"
	"cleanmydrive-ai/backend/safety"
	"cleanmydrive-ai/backend/scanner"
	"cleanmydrive-ai/backend/simulator"
	"cleanmydrive-ai/backend/snapshots"
	"cleanmydrive-ai/backend/twin"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

const AppVersion = "0.6.0-phase6"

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
	memory     *memory.Store
	snapshots  *snapshots.Store
	leaks      *leaks.Detector
	budgets    *budgets.Manager
	relocator  *relocator.Advisor
	optimizer  *optimizer.Inspector
	twin       *twin.Builder
	aiModels   *ai.ModelManager
	aiRuntime  *ai.RuntimeManager
	aiSvc      *ai.Service
	initErr    error
}

type readOnlyAIProvider struct {
	os       platform.OSAdapter
	analyzer *analyzer.Service
	memory   *memory.Store
}

func (p readOnlyAIProvider) ListDrives() ([]platform.DriveInfo, error) {
	if p.os == nil {
		return nil, nil
	}
	return p.os.ListDrives()
}

func (p readOnlyAIProvider) LatestDetection() *analyzer.DetectionReport {
	if p.analyzer == nil {
		return nil
	}
	return p.analyzer.GetLatestReport()
}

func (p readOnlyAIProvider) MemorySummary(windowDays int) (memory.Summary, error) {
	if p.memory == nil {
		return memory.Summary{}, nil
	}
	return p.memory.GetSummary(windowDays)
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
			if eventName == "scan:complete" && len(data) > 0 {
				if sum, ok := data[0].(*scanner.ScanSummary); ok && sum != nil {
					a.recordSnapshotFromScan(sum)
				}
			}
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
		maxBytes := int64(a.cfg.Get().QuarantineMaxGB) * 1024 * 1024 * 1024
		_, _ = qMgr.PurgeOverCapacity(maxBytes)
	}

	a.cleanup = cleanup.NewExecutor(a.osAdapter, a.db, a.cfg, a.safety, a.quarantine, a.log.Slog())
	_, _ = a.cleanup.RecoverInterrupted()

	a.memory = memory.NewStore(a.db)
	a.snapshots = snapshots.NewStore(a.db)
	a.leaks = leaks.NewDetector(a.osAdapter, a.db, a.snapshots)
	a.budgets = budgets.NewManager(a.db)
	a.relocator = relocator.NewAdvisor(a.osAdapter, a.db)
	a.optimizer = optimizer.NewInspector(a.osAdapter)
	a.twin = twin.NewBuilder(a.osAdapter, a.db)
	if modelsMgr, err := ai.NewModelManager(filepath.Join(dataDir, "Models")); err != nil {
		a.log.Slog().Error("failed to initialize AI model manager", "error", err)
	} else {
		a.aiModels = modelsMgr
		a.aiRuntime = ai.NewRuntimeManager(filepath.Join(dataDir, "runtime"), modelsMgr, a.log.Slog())
		a.aiSvc = ai.NewService(a.db, modelsMgr, a.aiRuntime, readOnlyAIProvider{
			os:       a.osAdapter,
			analyzer: a.analyzer,
			memory:   a.memory,
		}, a.log.Slog())
	}

	a.log.Slog().Info("CleanMyDrive AI started", "version", AppVersion, "data_dir", dataDir)
}

// Shutdown cancels any active scan, stops llama-server, and releases database and logger resources.
func (a *App) Shutdown(_ context.Context) {
	if a.aiSvc != nil {
		a.aiSvc.Shutdown()
	}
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
		Phase:      "Phase 6: Space Leaks, Budgets, Relocation & Digital Twin",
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

// ScenarioParams lets the UI specify a full What-If simulation scenario.
type ScenarioParams struct {
	ScenarioLabel    string                       `json:"scenario_label"`
	MinEvidenceScore int                          `json:"min_evidence_score"`
	MatchIDs         []string                     `json:"match_ids"`
	ProjectIDs       []string                     `json:"project_ids"`
	Relocations      []simulator.RelocationAction `json:"relocations"`
}

// SimulateScenario runs a multi-action What-If simulation across rules, projects, and relocations.
func (a *App) SimulateScenario(params ScenarioParams) (simulator.SimulationResult, error) {
	if a.initErr != nil {
		return simulator.SimulationResult{}, a.initErr
	}
	if a.analyzer == nil || a.simulator == nil {
		return simulator.SimulationResult{}, fmt.Errorf("simulator not initialized")
	}
	req := simulator.SimulationRequest{
		ScenarioLabel:    params.ScenarioLabel,
		MinEvidenceScore: params.MinEvidenceScore,
		RuleMatches:      a.analyzer.GetMatchesByIDs(params.MatchIDs),
		Projects:         a.analyzer.GetProjectsByIDs(params.ProjectIDs),
		Relocations:      params.Relocations,
	}
	return a.simulator.SimulateScenario(req)
}

// GetEvidenceForMatch computes a live deterministic EvidenceReport for a single recommendation.
func (a *App) GetEvidenceForMatch(matchID string) (safety.EvidenceReport, error) {
	if a.initErr != nil {
		return safety.EvidenceReport{}, a.initErr
	}
	if a.analyzer == nil {
		return safety.EvidenceReport{}, fmt.Errorf("analyzer not initialized")
	}
	matches := a.analyzer.GetMatchesByIDs([]string{matchID})
	if len(matches) == 0 {
		return safety.EvidenceReport{}, fmt.Errorf("match %q not found", matchID)
	}
	locked := safety.HasActiveFileLock(matches[0].Path)
	return safety.ComputeEvidenceScore(matches[0], locked), nil
}

// GetCleanupHistoryFiltered returns filtered cleanup audit records.
func (a *App) GetCleanupHistoryFiltered(limit int, statusFilter string, search string) ([]cleanup.HistoryRecord, error) {
	if a.initErr != nil {
		return nil, a.initErr
	}
	if a.cleanup == nil {
		return nil, fmt.Errorf("cleanup executor not initialized")
	}
	return a.cleanup.GetHistoryFiltered(limit, statusFilter, search)
}

// GetQuarantineVault returns the active quarantine manifests and quota summary.
func (a *App) GetQuarantineVault() (quarantine.VaultSummary, error) {
	if a.initErr != nil {
		return quarantine.VaultSummary{}, a.initErr
	}
	if a.quarantine == nil {
		return quarantine.VaultSummary{}, fmt.Errorf("quarantine manager not initialized")
	}
	maxGB := 10
	if a.cfg != nil {
		maxGB = a.cfg.Get().QuarantineMaxGB
	}
	return a.quarantine.GetVaultSummary(maxGB)
}

// DeleteQuarantineItem permanently removes a quarantined item and clears its restore link.
func (a *App) DeleteQuarantineItem(cleanupID string) error {
	if a.initErr != nil {
		return a.initErr
	}
	if a.cleanup == nil {
		return fmt.Errorf("cleanup executor not initialized")
	}
	return a.cleanup.DeleteQuarantined(cleanupID)
}

// PurgeQuarantineExpired deletes all expired quarantine entries immediately.
func (a *App) PurgeQuarantineExpired() (int, error) {
	if a.initErr != nil {
		return 0, a.initErr
	}
	if a.quarantine == nil {
		return 0, fmt.Errorf("quarantine manager not initialized")
	}
	return a.quarantine.PurgeExpired()
}

// RecordCleanupRejection records dismissed/cancelled suggestions in Personal Storage Memory.
func (a *App) RecordCleanupRejection(matchIDs []string, reason string) error {
	if a.initErr != nil {
		return a.initErr
	}
	if a.analyzer == nil || a.cleanup == nil {
		return fmt.Errorf("cleanup service not initialized")
	}
	return a.cleanup.RecordUserRejection(a.analyzer.GetMatchesByIDs(matchIDs), reason)
}

// BuildProjectCleanupPreview validates regenerable project artifacts for dry-run preview.
func (a *App) BuildProjectCleanupPreview(projectIDs []string) (cleanup.CleanupPreview, error) {
	if a.initErr != nil {
		return cleanup.CleanupPreview{}, a.initErr
	}
	if a.analyzer == nil || a.cleanup == nil {
		return cleanup.CleanupPreview{}, fmt.Errorf("cleanup executor not initialized")
	}
	return a.cleanup.BuildProjectPreview(a.analyzer.GetProjectsByIDs(projectIDs)), nil
}

// ExecuteProjectCleanup safely quarantines validated regenerable project artifacts.
func (a *App) ExecuteProjectCleanup(projectIDs []string) (cleanup.ExecutionReport, error) {
	if a.initErr != nil {
		return cleanup.ExecutionReport{}, a.initErr
	}
	if a.analyzer == nil || a.cleanup == nil {
		return cleanup.ExecutionReport{}, fmt.Errorf("cleanup executor not initialized")
	}
	return a.cleanup.ExecuteProjectArtifacts(a.analyzer.GetProjectsByIDs(projectIDs))
}

// GetAIStatus reports the local llama-server sidecar status and installed model count.
func (a *App) GetAIStatus() ai.RuntimeStatus {
	if a.aiRuntime == nil {
		return ai.RuntimeStatus{State: "unavailable", Message: "AI runtime not initialized."}
	}
	return a.aiRuntime.Status()
}

// GetAIModelCatalog lists curated local GGUF models with installation status.
func (a *App) GetAIModelCatalog() []ai.ModelSpec {
	if a.aiModels == nil {
		return nil
	}
	return a.aiModels.ListCatalog()
}

// DeleteAIModel removes a downloaded GGUF model from disk.
func (a *App) DeleteAIModel(modelID string) error {
	if a.aiModels == nil {
		return fmt.Errorf("AI model manager not initialized")
	}
	return a.aiModels.DeleteModel(modelID)
}

// AskMyStorage answers storage questions grounded strictly in metadata and Personal Storage Memory.
func (a *App) AskMyStorage(conversationID string, question string) (ai.AssistantReply, error) {
	if a.initErr != nil {
		return ai.AssistantReply{}, a.initErr
	}
	if a.aiSvc == nil {
		return ai.AssistantReply{}, fmt.Errorf("AI assistant service not initialized")
	}
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return a.aiSvc.Ask(ctx, conversationID, question)
}

// InvestigateFolder returns a structured analysis for an unidentified folder using metadata only.
func (a *App) InvestigateFolder(
	folderPath string,
	sizeBytes int64,
	fileCount int64,
	extensions map[string]int64,
) ai.UnknownFolderInvestigation {
	if a.aiSvc == nil {
		return ai.UnknownFolderInvestigation{
			Path:            folderPath,
			ProbablePurpose: "AI service not initialized.",
			Confidence:      "insufficient_information",
			SafetyNote:      "Do not delete unidentified folders automatically.",
			Mode:            "deterministic_offline",
		}
	}
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return a.aiSvc.InvestigateUnknownFolder(ctx, folderPath, sizeBytes, fileCount, extensions)
}

// ListAIConversations returns persisted Ask My Storage threads.
func (a *App) ListAIConversations() ([]ai.Conversation, error) {
	if a.aiSvc == nil {
		return nil, nil
	}
	return a.aiSvc.ListConversations()
}

// GetAIConversationMessages returns messages for a persisted conversation.
func (a *App) GetAIConversationMessages(conversationID string) ([]ai.Message, error) {
	if a.aiSvc == nil {
		return nil, nil
	}
	return a.aiSvc.GetMessages(conversationID)
}

// ClearAIConversations deletes all stored Ask My Storage threads and messages.
func (a *App) ClearAIConversations() error {
	if a.aiSvc == nil {
		return nil
	}
	return a.aiSvc.ClearConversations()
}

// GetStorageMemory returns Personal Storage Memory insights for the trailing windowDays.
func (a *App) GetStorageMemory(windowDays int) (memory.Summary, error) {
	if a.memory == nil {
		return memory.Summary{}, nil
	}
	return a.memory.GetSummary(windowDays)
}

// ResetStorageMemory clears all Personal Storage Memory records (privacy control).
func (a *App) ResetStorageMemory() error {
	if a.memory == nil {
		return nil
	}
	return a.memory.ResetMemory()
}

func (a *App) recordSnapshotFromScan(sum *scanner.ScanSummary) {
	if a.snapshots == nil || a.osAdapter == nil {
		return
	}
	drives, err := a.osAdapter.ListDrives()
	if err != nil || len(drives) == 0 {
		return
	}
	targetDrive := drives[0]
	for _, d := range drives {
		if d.IsSystemDrive {
			targetDrive = d
		}
		if strings.EqualFold(filepath.VolumeName(sum.Session.DrivePath), filepath.VolumeName(d.DrivePath)) {
			targetDrive = d
			break
		}
	}
	var nodes []snapshots.SnapshotNode
	for _, f := range sum.TopFolders {
		nodes = append(nodes, snapshots.SnapshotNode{
			Path:      f.Path,
			SizeBytes: f.SizeBytes,
			Category:  f.Category,
		})
	}
	_, _ = a.snapshots.CreateSnapshot(
		targetDrive.DriveID,
		sum.Session.ScanID,
		int64(targetDrive.UsedBytes),
		int64(targetDrive.AvailableBytes),
		sum.Session.InaccessibleCount > 0 || sum.Session.Status != scanner.SessionCompleted,
		nodes,
		time.Now().UTC(),
	)
}

// GetStorageSnapshots returns historical snapshots for driveID (or all drives).
func (a *App) GetStorageSnapshots(driveID string, limit int) ([]snapshots.Snapshot, error) {
	if a.snapshots == nil {
		return nil, fmt.Errorf("snapshot store not initialized")
	}
	return a.snapshots.ListSnapshots(driveID, limit)
}

// CompareStorageSnapshots compares latest snapshot against previous/24h/7d/30d window.
func (a *App) CompareStorageSnapshots(driveID string, window string) (snapshots.Comparison, error) {
	if a.snapshots == nil {
		return snapshots.Comparison{}, fmt.Errorf("snapshot store not initialized")
	}
	return a.snapshots.Compare(driveID, window)
}

// AnalyzeSpaceLeaks runs the Space Leak Detective for a drive and windowDays.
func (a *App) AnalyzeSpaceLeaks(driveID string, windowDays int) ([]leaks.SpaceLeak, error) {
	if a.leaks == nil {
		return nil, fmt.Errorf("space leak detector not initialized")
	}
	found, err := a.leaks.Analyze(driveID, windowDays)
	if err != nil || len(found) > 0 {
		return found, err
	}
	return a.leaks.ListSaved(20)
}

// GetStorageBudgets evaluates configured category budgets against latest detection usage.
func (a *App) GetStorageBudgets() ([]budgets.Budget, error) {
	if a.budgets == nil {
		return nil, fmt.Errorf("budget manager not initialized")
	}
	usage := map[string]int64{}
	if a.analyzer != nil {
		if rep := a.analyzer.GetLatestReport(); rep != nil {
			for _, m := range rep.RuleMatches {
				usage[string(m.Category)] += m.SizeBytes
			}
			usage["ai_ml"] += rep.AIModels.TotalBytes
			usage["developer"] += rep.TotalProjectBytes
		}
	}
	return a.budgets.List(usage)
}

// UpdateStorageBudget updates a category's soft budget limit, alert threshold, and enabled toggle.
func (a *App) UpdateStorageBudget(category string, limitGB int, thresholdPct int, enabled bool) error {
	if a.budgets == nil {
		return fmt.Errorf("budget manager not initialized")
	}
	return a.budgets.Update(category, limitGB, thresholdPct, enabled)
}

// ForecastDriveExhaustion runs gated OLS exhaustion forecasting for a drive.
func (a *App) ForecastDriveExhaustion(driveID string) (budgets.ExhaustionForecast, error) {
	if a.snapshots == nil || a.osAdapter == nil {
		return budgets.ExhaustionForecast{}, fmt.Errorf("forecast dependencies not initialized")
	}
	drives, err := a.osAdapter.ListDrives()
	if err != nil {
		return budgets.ExhaustionForecast{}, err
	}
	var totalCap uint64
	for _, d := range drives {
		if d.DriveID == driveID || driveID == "" && d.IsSystemDrive {
			driveID = d.DriveID
			totalCap = d.TotalCapacity
			break
		}
	}
	snaps, err := a.snapshots.ListSnapshots(driveID, 60)
	if err != nil {
		return budgets.ExhaustionForecast{}, err
	}
	return budgets.ForecastExhaustion(driveID, totalCap, snaps), nil
}

// GetRelocationRecommendations detects constrained drives and suggests app-native relocations.
func (a *App) GetRelocationRecommendations() ([]relocator.Recommendation, error) {
	if a.relocator == nil {
		return nil, fmt.Errorf("relocator not initialized")
	}
	return a.relocator.Recommend()
}

// GetOptimizationWorkflows discovers guided Docker, WSL2, Hibernation, and cache-cap workflows.
func (a *App) GetOptimizationWorkflows() ([]optimizer.Workflow, error) {
	if a.optimizer == nil {
		return nil, fmt.Errorf("optimizer not initialized")
	}
	return a.optimizer.DiscoverWorkflows()
}

// GetStorageDigitalTwin builds and returns the live Storage Digital Twin graph.
func (a *App) GetStorageDigitalTwin() (twin.TwinGraph, error) {
	if a.twin == nil {
		return twin.TwinGraph{}, fmt.Errorf("digital twin builder not initialized")
	}
	var rep *analyzer.DetectionReport
	if a.analyzer != nil {
		rep = a.analyzer.GetLatestReport()
	}
	return a.twin.Build(rep)
}
