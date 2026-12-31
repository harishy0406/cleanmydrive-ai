import {
  AnalyzeSpaceLeaks,
  AskMyStorage,
  BuildCleanupPreview,
  BuildProjectCleanupPreview,
  CancelScan,
  ClearAIConversations,
  CompareStorageSnapshots,
  DeleteAIModel,
  DeleteQuarantineItem,
  ExecuteCleanup,
  ExecuteProjectCleanup,
  ForecastDriveExhaustion,
  GetAIConversationMessages,
  GetAIModelCatalog,
  GetAIStatus,
  GetAppInfo,
  GetCleanupHistory,
  GetCleanupHistoryFiltered,
  GetConfig,
  GetEvidenceForMatch,
  GetLatestDetection,
  GetLatestScan,
  GetOptimizationWorkflows,
  GetQuarantineVault,
  GetRelocationRecommendations,
  GetRuleCatalog,
  GetScanChildren,
  GetScanHistory,
  GetStorageBudgets,
  GetStorageDigitalTwin,
  GetStorageMemory,
  GetStorageOverview,
  GetStorageSnapshots,
  GetUserDirectories,
  InvestigateFolder,
  ListAIConversations,
  PurgeQuarantineExpired,
  RecordCleanupRejection,
  ResetConfig,
  ResetStorageMemory,
  RestoreQuarantineItem,
  RunDetection,
  SetRuleEnabled,
  SimulateCleanup,
  SimulateScenario,
  StartScan,
  UpdateConfig,
  UpdateStorageBudget,
} from '../../wailsjs/go/app/App';
import { app as wailsApp, config as wailsConfig } from '../../wailsjs/go/models';
import { EventsOn } from '../../wailsjs/runtime/runtime';
import type {
  AIAssistantReply,
  AIConversation,
  AIMessage,
  AIModelSpec,
  AIRuntimeStatus,
  AppConfig,
  AppInfo,
  CleanupPreview,
  DetectionReport,
  DirNode,
  EvidenceReport,
  ExecutionReport,
  ExhaustionForecast,
  HistoryRecord,
  OptimizationWorkflow,
  QuarantineVaultSummary,
  RelocationRecommendation,
  RuleSummary,
  ScanMode,
  ScanProgress,
  ScanSession,
  ScanSummary,
  ScenarioParams,
  SimulationResult,
  Snapshot,
  SnapshotComparison,
  SpaceLeak,
  StorageBudget,
  StorageMemorySummary,
  StorageOverview,
  TwinGraph,
  UnknownFolderInvestigation,
  UserDirectories,
} from '../types/app';

const hasWailsRuntime = () =>
  typeof window !== 'undefined' && Boolean((window as unknown as { go?: unknown }).go);

const FALLBACK_CONFIG: AppConfig = {
  theme: 'dark',
  launch_on_startup: false,
  scan_exclusions: [],
  protected_paths: [],
  confirm_tier1_cleanup: true,
  ai_enabled: false,
  selected_model_id: '',
  quarantine_retention_days: 14,
  quarantine_max_gb: 10,
  leak_monitor_enabled: true,
  memory_retention_enabled: true,
  scan_concurrency: 4,
  rule_auto_update: false,
};

export const backendService = {
  async getAppInfo(): Promise<AppInfo> {
    if (!hasWailsRuntime()) {
      return {
        name: 'CleanMyDrive AI',
        version: '0.5.0-phase5',
        phase: 'Phase 5: Local AI & Ask My Storage',
        os: 'windows',
        arch: 'amd64',
        app_data_dir: '%LOCALAPPDATA%\\CleanMyDriveAI',
        config_path: '%LOCALAPPDATA%\\CleanMyDriveAI\\config.json',
        db_path: '%LOCALAPPDATA%\\CleanMyDriveAI\\cleanmydrive.db',
        log_path: '%LOCALAPPDATA%\\CleanMyDriveAI\\logs\\app.log',
        db_healthy: true,
      };
    }
    return GetAppInfo();
  },

  async getStorageOverview(): Promise<StorageOverview> {
    if (!hasWailsRuntime()) {
      return {
        drives: [],
        total_capacity: 0,
        total_used: 0,
        total_available: 0,
        used_percent: 0,
        fixed_drive_count: 0,
        removable_count: 0,
      };
    }
    return (await GetStorageOverview()) as StorageOverview;
  },

  async getUserDirectories(): Promise<UserDirectories> {
    if (!hasWailsRuntime()) {
      return {
        user_profile: '',
        local_app_data: '',
        app_data: '',
        program_data: '',
        temp: '',
        tmp: '',
        downloads: '',
        documents: '',
        desktop: '',
        pictures: '',
        videos: '',
        system_drive: '',
        windows_dir: '',
      };
    }
    return GetUserDirectories();
  },

  async getConfig(): Promise<AppConfig> {
    if (!hasWailsRuntime()) return FALLBACK_CONFIG;
    return (await GetConfig()) as AppConfig;
  },

  async updateConfig(cfg: AppConfig): Promise<AppConfig> {
    if (!hasWailsRuntime()) return cfg;
    const payload = wailsConfig.Config.createFrom(cfg);
    return (await UpdateConfig(payload)) as AppConfig;
  },

  async resetConfig(): Promise<AppConfig> {
    if (!hasWailsRuntime()) return FALLBACK_CONFIG;
    return (await ResetConfig()) as AppConfig;
  },

  async startScan(mode: ScanMode, targetPath = ''): Promise<string> {
    if (!hasWailsRuntime()) return 'mock-scan';
    return StartScan(mode, targetPath);
  },

  async cancelScan(): Promise<void> {
    if (!hasWailsRuntime()) return;
    return CancelScan();
  },

  async getLatestScan(drivePath = ''): Promise<ScanSummary | null> {
    if (!hasWailsRuntime()) return null;
    const res = await GetLatestScan(drivePath);
    return res ? (res as unknown as ScanSummary) : null;
  },

  async getScanChildren(
    scanID: string,
    parentPath: string,
    search = '',
    minSizeBytes = 0,
    statusFilter = ''
  ): Promise<DirNode[]> {
    if (!hasWailsRuntime()) return [];
    const res = await GetScanChildren(scanID, parentPath, search, minSizeBytes, statusFilter);
    return (res ?? []) as unknown as DirNode[];
  },

  async getScanHistory(limit = 15): Promise<ScanSession[]> {
    if (!hasWailsRuntime()) return [];
    const res = await GetScanHistory(limit);
    return (res ?? []) as unknown as ScanSession[];
  },

  onScanProgress(cb: (progress: ScanProgress) => void): () => void {
    if (!hasWailsRuntime()) return () => {};
    return EventsOn('scan:progress', cb);
  },

  onScanComplete(cb: (summary: ScanSummary | null) => void): () => void {
    if (!hasWailsRuntime()) return () => {};
    return EventsOn('scan:complete', cb);
  },

  onScanError(cb: (err: { scan_id: string; error: string }) => void): () => void {
    if (!hasWailsRuntime()) return () => {};
    return EventsOn('scan:error', cb);
  },

  async runDetection(scanID = ''): Promise<DetectionReport | null> {
    if (!hasWailsRuntime()) return null;
    const res = await RunDetection(scanID);
    return res ? (res as unknown as DetectionReport) : null;
  },

  async getLatestDetection(): Promise<DetectionReport | null> {
    if (!hasWailsRuntime()) return null;
    const res = await GetLatestDetection();
    return res ? (res as unknown as DetectionReport) : null;
  },

  async getRuleCatalog(): Promise<RuleSummary[]> {
    if (!hasWailsRuntime()) return [];
    const res = await GetRuleCatalog();
    return (res ?? []) as unknown as RuleSummary[];
  },

  async setRuleEnabled(ruleID: string, enabled: boolean): Promise<void> {
    if (!hasWailsRuntime()) return;
    return SetRuleEnabled(ruleID, enabled);
  },

  async simulateCleanup(matchIDs: string[]): Promise<SimulationResult | null> {
    if (!hasWailsRuntime()) return null;
    return (await SimulateCleanup(matchIDs)) as unknown as SimulationResult;
  },

  async simulateScenario(params: ScenarioParams): Promise<SimulationResult | null> {
    if (!hasWailsRuntime()) return null;
    const payload = wailsApp.ScenarioParams.createFrom(params);
    return (await SimulateScenario(payload)) as unknown as SimulationResult;
  },

  async getEvidenceForMatch(matchID: string): Promise<EvidenceReport | null> {
    if (!hasWailsRuntime()) return null;
    return (await GetEvidenceForMatch(matchID)) as unknown as EvidenceReport;
  },

  async buildCleanupPreview(matchIDs: string[]): Promise<CleanupPreview | null> {
    if (!hasWailsRuntime()) return null;
    return (await BuildCleanupPreview(matchIDs)) as unknown as CleanupPreview;
  },

  async executeCleanup(matchIDs: string[]): Promise<ExecutionReport | null> {
    if (!hasWailsRuntime()) return null;
    return (await ExecuteCleanup(matchIDs)) as unknown as ExecutionReport;
  },

  async buildProjectCleanupPreview(projectIDs: string[]): Promise<CleanupPreview | null> {
    if (!hasWailsRuntime()) return null;
    return (await BuildProjectCleanupPreview(projectIDs)) as unknown as CleanupPreview;
  },

  async executeProjectCleanup(projectIDs: string[]): Promise<ExecutionReport | null> {
    if (!hasWailsRuntime()) return null;
    return (await ExecuteProjectCleanup(projectIDs)) as unknown as ExecutionReport;
  },

  async recordCleanupRejection(matchIDs: string[], reason: string): Promise<void> {
    if (!hasWailsRuntime()) return;
    return RecordCleanupRejection(matchIDs, reason);
  },

  async getCleanupHistory(limit = 50): Promise<HistoryRecord[]> {
    if (!hasWailsRuntime()) return [];
    const res = await GetCleanupHistory(limit);
    return (res ?? []) as unknown as HistoryRecord[];
  },

  async getCleanupHistoryFiltered(
    limit = 100,
    statusFilter = '',
    search = ''
  ): Promise<HistoryRecord[]> {
    if (!hasWailsRuntime()) return [];
    const res = await GetCleanupHistoryFiltered(limit, statusFilter, search);
    return (res ?? []) as unknown as HistoryRecord[];
  },

  async restoreQuarantineItem(cleanupID: string): Promise<void> {
    if (!hasWailsRuntime()) return;
    return RestoreQuarantineItem(cleanupID);
  },

  async getQuarantineVault(): Promise<QuarantineVaultSummary | null> {
    if (!hasWailsRuntime()) return null;
    return (await GetQuarantineVault()) as unknown as QuarantineVaultSummary;
  },

  async deleteQuarantineItem(cleanupID: string): Promise<void> {
    if (!hasWailsRuntime()) return;
    return DeleteQuarantineItem(cleanupID);
  },

  async purgeQuarantineExpired(): Promise<number> {
    if (!hasWailsRuntime()) return 0;
    return PurgeQuarantineExpired();
  },

  async getAIStatus(): Promise<AIRuntimeStatus> {
    if (!hasWailsRuntime()) {
      return {
        state: 'unavailable',
        binary_path: '',
        binary_found: false,
        active_model_id: '',
        endpoint: '',
        installed_models_count: 0,
        message: 'Using grounded deterministic offline mode.',
      };
    }
    return (await GetAIStatus()) as unknown as AIRuntimeStatus;
  },

  async getAIModelCatalog(): Promise<AIModelSpec[]> {
    if (!hasWailsRuntime()) return [];
    return ((await GetAIModelCatalog()) ?? []) as unknown as AIModelSpec[];
  },

  async deleteAIModel(modelID: string): Promise<void> {
    if (!hasWailsRuntime()) return;
    return DeleteAIModel(modelID);
  },

  async askMyStorage(conversationID: string, question: string): Promise<AIAssistantReply | null> {
    if (!hasWailsRuntime()) return null;
    return (await AskMyStorage(conversationID, question)) as unknown as AIAssistantReply;
  },

  async investigateFolder(
    folderPath: string,
    sizeBytes = 0,
    fileCount = 0,
    extensions: Record<string, number> = {}
  ): Promise<UnknownFolderInvestigation | null> {
    if (!hasWailsRuntime()) return null;
    return (await InvestigateFolder(
      folderPath,
      sizeBytes,
      fileCount,
      extensions
    )) as unknown as UnknownFolderInvestigation;
  },

  async listAIConversations(): Promise<AIConversation[]> {
    if (!hasWailsRuntime()) return [];
    return ((await ListAIConversations()) ?? []) as unknown as AIConversation[];
  },

  async getAIConversationMessages(conversationID: string): Promise<AIMessage[]> {
    if (!hasWailsRuntime()) return [];
    return ((await GetAIConversationMessages(conversationID)) ?? []) as unknown as AIMessage[];
  },

  async clearAIConversations(): Promise<void> {
    if (!hasWailsRuntime()) return;
    return ClearAIConversations();
  },

  async getStorageMemory(windowDays = 30): Promise<StorageMemorySummary | null> {
    if (!hasWailsRuntime()) return null;
    return (await GetStorageMemory(windowDays)) as unknown as StorageMemorySummary;
  },

  async resetStorageMemory(): Promise<void> {
    if (!hasWailsRuntime()) return;
    return ResetStorageMemory();
  },

  async getStorageSnapshots(driveID = '', limit = 30): Promise<Snapshot[]> {
    if (!hasWailsRuntime()) return [];
    return ((await GetStorageSnapshots(driveID, limit)) ?? []) as unknown as Snapshot[];
  },

  async compareStorageSnapshots(driveID = '', window = '7d'): Promise<SnapshotComparison | null> {
    if (!hasWailsRuntime()) return null;
    return (await CompareStorageSnapshots(driveID, window)) as unknown as SnapshotComparison;
  },

  async analyzeSpaceLeaks(driveID = '', windowDays = 7): Promise<SpaceLeak[]> {
    if (!hasWailsRuntime()) return [];
    return ((await AnalyzeSpaceLeaks(driveID, windowDays)) ?? []) as unknown as SpaceLeak[];
  },

  async getStorageBudgets(): Promise<StorageBudget[]> {
    if (!hasWailsRuntime()) return [];
    return ((await GetStorageBudgets()) ?? []) as unknown as StorageBudget[];
  },

  async updateStorageBudget(
    category: string,
    limitGB: number,
    thresholdPct: number,
    enabled: boolean
  ): Promise<void> {
    if (!hasWailsRuntime()) return;
    return UpdateStorageBudget(category, limitGB, thresholdPct, enabled);
  },

  async forecastDriveExhaustion(driveID = ''): Promise<ExhaustionForecast | null> {
    if (!hasWailsRuntime()) return null;
    return (await ForecastDriveExhaustion(driveID)) as unknown as ExhaustionForecast;
  },

  async getRelocationRecommendations(): Promise<RelocationRecommendation[]> {
    if (!hasWailsRuntime()) return [];
    return ((await GetRelocationRecommendations()) ?? []) as unknown as RelocationRecommendation[];
  },

  async getOptimizationWorkflows(): Promise<OptimizationWorkflow[]> {
    if (!hasWailsRuntime()) return [];
    return ((await GetOptimizationWorkflows()) ?? []) as unknown as OptimizationWorkflow[];
  },

  async getStorageDigitalTwin(): Promise<TwinGraph | null> {
    if (!hasWailsRuntime()) return null;
    return (await GetStorageDigitalTwin()) as unknown as TwinGraph;
  },
};
