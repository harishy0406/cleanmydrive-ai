import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { describe, expect, it, vi, beforeEach } from 'vitest';
import App from './App';
import { backendService } from './services/backend';

vi.mock('./services/backend', () => ({
  backendService: {
    getAppInfo: vi.fn(),
    getStorageOverview: vi.fn(),
    getUserDirectories: vi.fn(),
    getConfig: vi.fn(),
    updateConfig: vi.fn(),
    resetConfig: vi.fn(),
    startScan: vi.fn(),
    cancelScan: vi.fn(),
    getLatestScan: vi.fn(),
    getScanChildren: vi.fn(),
    getScanHistory: vi.fn(),
    onScanProgress: vi.fn(() => () => {}),
    onScanComplete: vi.fn(() => () => {}),
    onScanError: vi.fn(() => () => {}),
    runDetection: vi.fn(),
    getLatestDetection: vi.fn(),
    getRuleCatalog: vi.fn(),
    setRuleEnabled: vi.fn(),
    simulateCleanup: vi.fn(),
    simulateScenario: vi.fn(),
    getEvidenceForMatch: vi.fn(),
    buildCleanupPreview: vi.fn(),
    executeCleanup: vi.fn(),
    buildProjectCleanupPreview: vi.fn(),
    executeProjectCleanup: vi.fn(),
    recordCleanupRejection: vi.fn(),
    getCleanupHistory: vi.fn(),
    getCleanupHistoryFiltered: vi.fn(),
    restoreQuarantineItem: vi.fn(),
    getQuarantineVault: vi.fn(),
    deleteQuarantineItem: vi.fn(),
    purgeQuarantineExpired: vi.fn(),
    getAIStatus: vi.fn(),
    getAIModelCatalog: vi.fn().mockResolvedValue([]),
    deleteAIModel: vi.fn(),
    askMyStorage: vi.fn(),
    investigateFolder: vi.fn(),
    listAIConversations: vi.fn().mockResolvedValue([]),
    getAIConversationMessages: vi.fn().mockResolvedValue([]),
    clearAIConversations: vi.fn(),
    getStorageMemory: vi.fn().mockResolvedValue(null),
    resetStorageMemory: vi.fn(),
    getStorageSnapshots: vi.fn().mockResolvedValue([]),
    compareStorageSnapshots: vi.fn().mockResolvedValue(null),
    analyzeSpaceLeaks: vi.fn().mockResolvedValue([]),
    getStorageBudgets: vi.fn().mockResolvedValue([]),
    updateStorageBudget: vi.fn(),
    forecastDriveExhaustion: vi.fn().mockResolvedValue(null),
    getRelocationRecommendations: vi.fn().mockResolvedValue([]),
    getOptimizationWorkflows: vi.fn().mockResolvedValue([]),
    getStorageDigitalTwin: vi.fn().mockResolvedValue(null),
  },
}));

describe('App Phase 1 shell', () => {
  beforeEach(() => {
    vi.mocked(backendService.getAppInfo).mockResolvedValue({
      name: 'CleanMyDrive AI',
      version: '0.1.0-phase1',
      phase: 'Phase 1: Foundation & Drive Discovery',
      os: 'windows',
      arch: 'amd64',
      app_data_dir: 'C:\\Users\\Test\\AppData\\Local\\CleanMyDriveAI',
      config_path: 'C:\\Users\\Test\\AppData\\Local\\CleanMyDriveAI\\config.json',
      db_path: 'C:\\Users\\Test\\AppData\\Local\\CleanMyDriveAI\\cleanmydrive.db',
      log_path: 'C:\\Users\\Test\\AppData\\Local\\CleanMyDriveAI\\logs\\app.log',
      db_healthy: true,
    });

    vi.mocked(backendService.getStorageOverview).mockResolvedValue({
      drives: [
        {
          drive_id: 'C-1234',
          drive_path: 'C:\\',
          volume_label: 'Windows',
          total_capacity: 512 * 1024 ** 3,
          available_capacity: 128 * 1024 ** 3,
          used_bytes: 384 * 1024 ** 3,
          used_percent: 75.0,
          filesystem_type: 'NTFS',
          drive_type: 'fixed',
          is_system_drive: true,
          updated_at: '2026-12-03T15:00:00Z',
        },
      ],
      total_capacity: 512 * 1024 ** 3,
      total_used: 384 * 1024 ** 3,
      total_available: 128 * 1024 ** 3,
      used_percent: 75.0,
      fixed_drive_count: 1,
      removable_count: 0,
    });

    vi.mocked(backendService.getUserDirectories).mockResolvedValue({
      user_profile: 'C:\\Users\\Test',
      local_app_data: 'C:\\Users\\Test\\AppData\\Local',
      app_data: 'C:\\Users\\Test\\AppData\\Roaming',
      program_data: 'C:\\ProgramData',
      temp: 'C:\\Users\\Test\\AppData\\Local\\Temp',
      tmp: 'C:\\Users\\Test\\AppData\\Local\\Temp',
      downloads: 'C:\\Users\\Test\\Downloads',
      documents: 'C:\\Users\\Test\\Documents',
      desktop: 'C:\\Users\\Test\\Desktop',
      pictures: 'C:\\Users\\Test\\Pictures',
      videos: 'C:\\Users\\Test\\Videos',
      system_drive: 'C:\\',
      windows_dir: 'C:\\Windows',
    });

    vi.mocked(backendService.getConfig).mockResolvedValue({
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
    });
  });

  it('renders Dashboard with discovered Windows drive and navigates to Settings', async () => {
    render(<App />);

    await waitFor(() => {
      expect(screen.getByText('Storage Dashboard')).toBeInTheDocument();
      expect(screen.getByText('C:\\')).toBeInTheDocument();
      expect(screen.getByText('System Drive')).toBeInTheDocument();
    });

    fireEvent.click(screen.getByRole('button', { name: 'Settings' }));

    await waitFor(() => {
      expect(screen.getByText('Safety & Quarantine Policy')).toBeInTheDocument();
      expect(screen.getByText('Connected (WAL)')).toBeInTheDocument();
    });
  });
});
