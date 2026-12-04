import React, { useCallback, useEffect, useState } from 'react';
import { Sidebar } from './components/layout/Sidebar';
import { DashboardPage } from './pages/DashboardPage';
import { StorageAnalyzerPage } from './pages/StorageAnalyzerPage';
import { SettingsPage } from './pages/SettingsPage';
import { PlaceholderSectionPage } from './pages/PlaceholderSectionPage';
import { backendService } from './services/backend';
import type {
  AppConfig,
  AppInfo,
  NavSection,
  StorageOverview,
  ThemeMode,
  UserDirectories,
} from './types/app';

function applyThemeClass(theme: ThemeMode) {
  const root = document.documentElement;
  if (theme === 'system') {
    const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches;
    root.classList.toggle('dark', prefersDark);
  } else {
    root.classList.toggle('dark', theme === 'dark');
  }
}

export function App() {
  const [section, setSection] = useState<NavSection>('dashboard');
  const [appInfo, setAppInfo] = useState<AppInfo | null>(null);
  const [overview, setOverview] = useState<StorageOverview | null>(null);
  const [userDirs, setUserDirs] = useState<UserDirectories | null>(null);
  const [config, setConfig] = useState<AppConfig | null>(null);
  const [loading, setLoading] = useState<boolean>(true);
  const [savingConfig, setSavingConfig] = useState<boolean>(false);
  const [error, setError] = useState<string | null>(null);

  const loadInitialData = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const [info, storage, dirs, cfg] = await Promise.all([
        backendService.getAppInfo(),
        backendService.getStorageOverview(),
        backendService.getUserDirectories(),
        backendService.getConfig(),
      ]);
      setAppInfo(info);
      setOverview(storage);
      setUserDirs(dirs);
      setConfig(cfg);
      applyThemeClass(cfg.theme);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadInitialData();
  }, [loadInitialData]);

  const handleRefreshDrives = async () => {
    setLoading(true);
    setError(null);
    try {
      const storage = await backendService.getStorageOverview();
      setOverview(storage);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setLoading(false);
    }
  };

  const handleSaveConfig = async (updated: AppConfig) => {
    setSavingConfig(true);
    try {
      const saved = await backendService.updateConfig(updated);
      setConfig(saved);
      applyThemeClass(saved.theme);
    } finally {
      setSavingConfig(false);
    }
  };

  const handleResetConfig = async () => {
    setSavingConfig(true);
    try {
      const reset = await backendService.resetConfig();
      setConfig(reset);
      applyThemeClass(reset.theme);
    } finally {
      setSavingConfig(false);
    }
  };

  const renderPage = () => {
    switch (section) {
      case 'dashboard':
        return (
          <DashboardPage
            overview={overview}
            appInfo={appInfo}
            loading={loading}
            error={error}
            onRefresh={handleRefreshDrives}
            onNavigate={setSection}
          />
        );
      case 'analyzer':
        return (
          <StorageAnalyzerPage
            drives={overview?.drives ?? []}
            directories={userDirs}
          />
        );
      case 'recommendations':
        return (
          <PlaceholderSectionPage
            title="Cleanup Recommendations"
            subtitle="Rule-based bloat detection, App Footprints, Evidence Scores & What-If Simulator"
            phase="Phases 3–4"
            highlights={[
              'YAML/JSON declarative rules across Windows, Browsers, Gaming, Creators, and Developers',
              'App Footprint Detective grouping scattered app data into unified breakdowns',
              'Deterministic 0–100 Cleanup Confidence & Evidence Score',
              'What-If Storage Simulator to preview drive impact before cleaning',
            ]}
          />
        );
      case 'ask':
        return (
          <PlaceholderSectionPage
            title="Ask My Storage"
            subtitle="Local LLM storage intelligence powered by llama.cpp and Personal Storage Memory"
            phase="Phase 5"
            highlights={[
              '100% local GGUF inference via llama-server with zero file content uploads',
              'Answers grounded in real scan results, Space Leaks, and What-If Simulations',
              'Unknown folder investigation with explicit confidence and uncertainty reporting',
              'Personal Storage Memory recalling recurring storage culprits and past outcomes',
            ]}
          />
        );
      case 'history':
        return (
          <PlaceholderSectionPage
            title="Storage History"
            subtitle="Historical snapshots, Space Leak Detective, and exhaustion forecasts"
            phase="Phase 6"
            highlights={[
              '24-hour, 7-day, and 30-day folder growth diffs across snapshots',
              'Space Leak Detective attributing continuous growth and post-cleanup regrowth',
              'Storage Budget & Early-Warning exhaustion forecasting',
              'Interactive Storage Digital Twin topology map',
            ]}
          />
        );
      case 'optimize':
        return (
          <PlaceholderSectionPage
            title="Preventive Optimization"
            subtitle="Intelligent multi-drive relocation, AI Model Manager & guided system optimization"
            phase="Phase 6"
            highlights={[
              'Intelligent Storage Relocation with checksum verification and rollback',
              'AI Model Storage Manager for GGUF, Ollama, Hugging Face & duplicate checkpoints',
              'Project Lifecycle Cleanup for inactive dev & media artifacts',
              'Opt-in Docker prune, WSL2 VHDX compaction, and Hibernation workflows',
            ]}
          />
        );
      case 'cleanup-history':
        return (
          <PlaceholderSectionPage
            title="Cleanup History"
            subtitle="Audit log of executed operations, skipped files, and Quarantine restoration"
            phase="Phase 4"
            highlights={[
              'Complete audit trail of every cleanup batch with space reclaimed',
              'Separate reporting for succeeded, locked/skipped, and failed items',
              'One-click Quarantine restoration with original path validation',
            ]}
          />
        );
      case 'settings':
        return config ? (
          <SettingsPage
            config={config}
            appInfo={appInfo}
            saving={savingConfig}
            onSave={handleSaveConfig}
            onReset={handleResetConfig}
          />
        ) : (
          <div className="text-sm text-slate-500">Loading settings...</div>
        );
    }
  };

  return (
    <div className="flex h-screen w-screen overflow-hidden bg-[var(--bg-app)] text-[var(--text-primary)]">
      <Sidebar active={section} onNavigate={setSection} appInfo={appInfo} />
      <main className="flex-1 overflow-y-auto px-6 py-6 md:px-8">{renderPage()}</main>
    </div>
  );
}

export default App;
