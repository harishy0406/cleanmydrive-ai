import React, { useEffect, useState } from 'react';
import { Plus, RotateCcw, Save, Trash2, ShieldAlert, Database, Cpu, Brain } from 'lucide-react';
import {
  Badge,
  Button,
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
  Switch,
} from '../components/ui/primitives';
import { formatBytes } from '../lib/format';
import { backendService } from '../services/backend';
import type { AIModelSpec, AppConfig, AppInfo, StorageMemorySummary, ThemeMode } from '../types/app';

interface SettingsPageProps {
  config: AppConfig;
  appInfo: AppInfo | null;
  saving: boolean;
  onSave: (updated: AppConfig) => Promise<void>;
  onReset: () => Promise<void>;
}

export const SettingsPage: React.FC<SettingsPageProps> = ({
  config,
  appInfo,
  saving,
  onSave,
  onReset,
}) => {
  const [draft, setDraft] = useState<AppConfig>(config);
  const [newExclusion, setNewExclusion] = useState('');
  const [newProtected, setNewProtected] = useState('');
  const [statusMsg, setStatusMsg] = useState<string | null>(null);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [models, setModels] = useState<AIModelSpec[]>([]);
  const [memorySummary, setMemorySummary] = useState<StorageMemorySummary | null>(null);

  useEffect(() => {
    setDraft(config);
  }, [config]);

  useEffect(() => {
    const loadExtras = async () => {
      try {
        const [cat, mem] = await Promise.all([
          backendService.getAIModelCatalog(),
          backendService.getStorageMemory(30),
        ]);
        setModels(cat);
        setMemorySummary(mem);
      } catch {
        // ignore in unit tests if unmocked
      }
    };
    void loadExtras();
  }, []);

  const handleResetMemory = async () => {
    await backendService.resetStorageMemory();
    setMemorySummary(await backendService.getStorageMemory(30));
    setStatusMsg('Personal Storage Memory cleared.');
  };

  const handleDeleteModel = async (id: string) => {
    await backendService.deleteAIModel(id);
    setModels(await backendService.getAIModelCatalog());
    setStatusMsg(`Deleted local model ${id}.`);
  };

  const handleSave = async (next: AppConfig = draft) => {
    setErrorMsg(null);
    setStatusMsg(null);
    try {
      await onSave(next);
      setStatusMsg('Settings saved to local configuration.');
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : String(err));
    }
  };

  const addPath = (field: 'scan_exclusions' | 'protected_paths', value: string, clear: () => void) => {
    const trimmed = value.trim();
    if (!trimmed) return;
    if (draft[field].some((p) => p.toLowerCase() === trimmed.toLowerCase())) {
      clear();
      return;
    }
    const updated = { ...draft, [field]: [...draft[field], trimmed] };
    setDraft(updated);
    clear();
    void handleSave(updated);
  };

  const removePath = (field: 'scan_exclusions' | 'protected_paths', target: string) => {
    const updated = { ...draft, [field]: draft[field].filter((p) => p !== target) };
    setDraft(updated);
    void handleSave(updated);
  };

  const setTheme = (theme: ThemeMode) => {
    const updated = { ...draft, theme };
    setDraft(updated);
    void handleSave(updated);
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Settings</h1>
          <p className="text-sm text-slate-500 dark:text-slate-400">
            Appearance, safety policies, exclusions, and local AI/telemetry preferences
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Button variant="secondary" size="sm" onClick={onReset} disabled={saving}>
            <RotateCcw className="h-3.5 w-3.5" />
            Reset Defaults
          </Button>
          <Button size="sm" onClick={() => handleSave()} disabled={saving}>
            <Save className="h-3.5 w-3.5" />
            {saving ? 'Saving...' : 'Save Changes'}
          </Button>
        </div>
      </div>

      {statusMsg && (
        <div className="rounded-lg border border-emerald-500/30 bg-emerald-500/10 px-4 py-2.5 text-xs text-emerald-700 dark:text-emerald-300">
          {statusMsg}
        </div>
      )}
      {errorMsg && (
        <div className="rounded-lg border border-rose-500/30 bg-rose-500/10 px-4 py-2.5 text-xs text-rose-700 dark:text-rose-300">
          {errorMsg}
        </div>
      )}

      <div className="grid grid-cols-1 gap-5 lg:grid-cols-2">
        {/* Theme & Startup */}
        <Card>
          <CardHeader>
            <CardTitle>Appearance & Startup</CardTitle>
            <CardDescription>Customize theme and desktop launch behavior</CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div>
              <div className="mb-2 text-xs font-medium text-slate-600 dark:text-slate-300">
                Theme
              </div>
              <div className="grid grid-cols-3 gap-2">
                {(['dark', 'light', 'system'] as ThemeMode[]).map((mode) => (
                  <button
                    key={mode}
                    type="button"
                    onClick={() => setTheme(mode)}
                    className={`rounded-lg border px-3 py-2 text-xs font-medium capitalize transition-colors cursor-pointer ${
                      draft.theme === mode
                        ? 'border-sky-500 bg-sky-500/15 text-sky-600 dark:text-sky-300'
                        : 'border-slate-200 hover:bg-slate-50 dark:border-slate-800 dark:hover:bg-slate-800/60'
                    }`}
                  >
                    {mode}
                  </button>
                ))}
              </div>
            </div>

            <div className="flex items-center justify-between pt-2">
              <div>
                <div className="text-sm font-medium">Launch on Windows Startup</div>
                <div className="text-xs text-slate-500 dark:text-slate-400">
                  Start minimized for Space Leak & Budget monitoring
                </div>
              </div>
              <Switch
                checked={draft.launch_on_startup}
                label="Launch on Windows Startup"
                onChange={(v) => setDraft({ ...draft, launch_on_startup: v })}
              />
            </div>
          </CardContent>
        </Card>

        {/* Safety & Quarantine */}
        <Card>
          <CardHeader>
            <CardTitle>Safety & Quarantine Policy</CardTitle>
            <CardDescription>Control cleanup confirmation and recovery retention</CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="flex items-center justify-between">
              <div>
                <div className="text-sm font-medium">Confirm Tier 1 Safe Cleanup</div>
                <div className="text-xs text-slate-500 dark:text-slate-400">
                  Always show dry-run preview before deleting verified caches
                </div>
              </div>
              <Switch
                checked={draft.confirm_tier1_cleanup}
                label="Confirm Tier 1 Safe Cleanup"
                onChange={(v) => setDraft({ ...draft, confirm_tier1_cleanup: v })}
              />
            </div>

            <div className="grid grid-cols-2 gap-3 pt-1">
              <label className="space-y-1">
                <span className="text-xs font-medium text-slate-600 dark:text-slate-300">
                  Quarantine Retention (Days)
                </span>
                <input
                  type="number"
                  min={1}
                  max={365}
                  value={draft.quarantine_retention_days}
                  onChange={(e) =>
                    setDraft({
                      ...draft,
                      quarantine_retention_days: Math.max(1, Number(e.target.value) || 14),
                    })
                  }
                  className="w-full rounded-lg border border-slate-300 bg-transparent px-3 py-1.5 text-sm dark:border-slate-700"
                />
              </label>

              <label className="space-y-1">
                <span className="text-xs font-medium text-slate-600 dark:text-slate-300">
                  Quarantine Max Size (GB)
                </span>
                <input
                  type="number"
                  min={1}
                  max={500}
                  value={draft.quarantine_max_gb}
                  onChange={(e) =>
                    setDraft({
                      ...draft,
                      quarantine_max_gb: Math.max(1, Number(e.target.value) || 10),
                    })
                  }
                  className="w-full rounded-lg border border-slate-300 bg-transparent px-3 py-1.5 text-sm dark:border-slate-700"
                />
              </label>
            </div>
          </CardContent>
        </Card>

        {/* Scan Exclusions */}
        <Card>
          <CardHeader>
            <CardTitle>Scan Exclusions</CardTitle>
            <CardDescription>Directories skipped during filesystem traversal</CardDescription>
          </CardHeader>
          <CardContent className="space-y-3">
            <div className="flex gap-2">
              <input
                type="text"
                placeholder="e.g. D:\VirtualMachines"
                value={newExclusion}
                onChange={(e) => setNewExclusion(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') addPath('scan_exclusions', newExclusion, () => setNewExclusion(''));
                }}
                className="flex-1 rounded-lg border border-slate-300 bg-transparent px-3 py-1.5 text-sm dark:border-slate-700"
              />
              <Button
                size="sm"
                variant="secondary"
                onClick={() => addPath('scan_exclusions', newExclusion, () => setNewExclusion(''))}
              >
                <Plus className="h-3.5 w-3.5" />
                Add
              </Button>
            </div>
            <div className="space-y-1.5">
              {draft.scan_exclusions.length === 0 ? (
                <p className="text-xs text-slate-500">No scan exclusions configured.</p>
              ) : (
                draft.scan_exclusions.map((p) => (
                  <div
                    key={p}
                    className="flex items-center justify-between rounded-md border border-slate-200 px-3 py-1.5 text-xs dark:border-slate-800"
                  >
                    <span className="truncate font-mono">{p}</span>
                    <button
                      type="button"
                      onClick={() => removePath('scan_exclusions', p)}
                      className="text-slate-400 hover:text-rose-500 cursor-pointer"
                      aria-label={`Remove ${p}`}
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </button>
                  </div>
                ))
              )}
            </div>
          </CardContent>
        </Card>

        {/* Protected Directories */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <ShieldAlert className="h-4 w-4 text-amber-500" />
              Protected Directories (Tier 3)
            </CardTitle>
            <CardDescription>
              Never eligible for automated or rule-based deletion
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-3">
            <div className="flex gap-2">
              <input
                type="text"
                placeholder="e.g. D:\ImportantBackups"
                value={newProtected}
                onChange={(e) => setNewProtected(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') addPath('protected_paths', newProtected, () => setNewProtected(''));
                }}
                className="flex-1 rounded-lg border border-slate-300 bg-transparent px-3 py-1.5 text-sm dark:border-slate-700"
              />
              <Button
                size="sm"
                variant="secondary"
                onClick={() => addPath('protected_paths', newProtected, () => setNewProtected(''))}
              >
                <Plus className="h-3.5 w-3.5" />
                Add
              </Button>
            </div>
            <div className="space-y-1.5">
              {draft.protected_paths.length === 0 ? (
                <p className="text-xs text-slate-500">
                  Automatic Tier 3 protection still guards .git repos, databases, and personal folders.
                </p>
              ) : (
                draft.protected_paths.map((p) => (
                  <div
                    key={p}
                    className="flex items-center justify-between rounded-md border border-slate-200 px-3 py-1.5 text-xs dark:border-slate-800"
                  >
                    <span className="truncate font-mono">{p}</span>
                    <button
                      type="button"
                      onClick={() => removePath('protected_paths', p)}
                      className="text-slate-400 hover:text-rose-500 cursor-pointer"
                      aria-label={`Remove ${p}`}
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </button>
                  </div>
                ))
              )}
            </div>
          </CardContent>
        </Card>

        {/* Intelligence & AI Preferences */}
        <Card>
          <CardHeader>
            <CardTitle>Intelligence & Local AI</CardTitle>
            <CardDescription>
              Privacy-first local processing preferences (zero external file uploads)
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="flex items-center justify-between">
              <div>
                <div className="text-sm font-medium">Enable Local AI Assistant (llama.cpp)</div>
                <div className="text-xs text-slate-500 dark:text-slate-400">
                  Powers Ask My Storage & unknown folder explanations (Phase 5)
                </div>
              </div>
              <Switch
                checked={draft.ai_enabled}
                label="Enable Local AI Assistant"
                onChange={(v) => setDraft({ ...draft, ai_enabled: v })}
              />
            </div>

            <div className="flex items-center justify-between">
              <div>
                <div className="text-sm font-medium">Space Leak Growth Monitoring</div>
                <div className="text-xs text-slate-500 dark:text-slate-400">
                  Track continuous folder growth and regrowth patterns
                </div>
              </div>
              <Switch
                checked={draft.leak_monitor_enabled}
                label="Space Leak Growth Monitoring"
                onChange={(v) => setDraft({ ...draft, leak_monitor_enabled: v })}
              />
            </div>

            <div className="flex items-center justify-between">
              <div>
                <div className="text-sm font-medium">Personal Storage Memory</div>
                <div className="text-xs text-slate-500 dark:text-slate-400">
                  Remember approved cleanups, exclusions, and recurring issues locally
                </div>
              </div>
              <Switch
                checked={draft.memory_retention_enabled}
                label="Personal Storage Memory"
                onChange={(v) => setDraft({ ...draft, memory_retention_enabled: v })}
              />
            </div>
          </CardContent>
        </Card>

        {/* Diagnostics & Paths */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Database className="h-4 w-4 text-sky-500" />
              Local Storage & Diagnostics
            </CardTitle>
            <CardDescription>Active application state locations on this machine</CardDescription>
          </CardHeader>
          <CardContent className="space-y-2.5 text-xs">
            <div className="flex items-center justify-between">
              <span className="text-slate-500">SQLite Status</span>
              <Badge variant={appInfo?.db_healthy ? 'emerald' : 'amber'}>
                {appInfo?.db_healthy ? 'Connected (WAL)' : 'Unavailable'}
              </Badge>
            </div>
            <div>
              <div className="text-slate-500">Config File</div>
              <div className="truncate font-mono text-[11px]">{appInfo?.config_path || '—'}</div>
            </div>
            <div>
              <div className="text-slate-500">SQLite Database</div>
              <div className="truncate font-mono text-[11px]">{appInfo?.db_path || '—'}</div>
            </div>
            <div>
              <div className="text-slate-500">Application Log</div>
              <div className="truncate font-mono text-[11px]">{appInfo?.log_path || '—'}</div>
            </div>
          </CardContent>
        </Card>

        {/* Local AI Model Catalog */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Cpu className="h-4 w-4 text-sky-500" />
              Local GGUF Model Catalog
            </CardTitle>
            <CardDescription>
              Curated quantized models for optional offline llama.cpp inference
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-2 text-xs">
            {models.length === 0 ? (
              <p className="text-slate-500">Model catalog unavailable in this preview.</p>
            ) : (
              models.map((m) => (
                <div
                  key={m.id}
                  className="flex items-center justify-between gap-3 rounded-md border border-slate-200 px-3 py-2 dark:border-slate-800"
                >
                  <div className="min-w-0 flex-1">
                    <div className="flex flex-wrap items-center gap-1.5">
                      <span className="font-semibold">{m.name}</span>
                      <Badge variant="outline">{m.size_label}</Badge>
                      <Badge variant="default">{m.ram_required_gb} GB RAM</Badge>
                      {m.installed && <Badge variant="emerald">Installed</Badge>}
                    </div>
                    <div className="truncate text-[11px] text-slate-500">{m.description}</div>
                  </div>
                  {m.installed && (
                    <Button
                      size="sm"
                      variant="danger"
                      onClick={() => void handleDeleteModel(m.id)}
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </Button>
                  )}
                </div>
              ))
            )}
          </CardContent>
        </Card>

        {/* Personal Storage Memory Controls */}
        <Card>
          <CardHeader>
            <div className="flex items-center justify-between">
              <div>
                <CardTitle className="flex items-center gap-2">
                  <Brain className="h-4 w-4 text-sky-500" />
                  Personal Storage Memory
                </CardTitle>
                <CardDescription>
                  Long-term local memory of cleanups, rejections, and recurring issues
                </CardDescription>
              </div>
              <Button size="sm" variant="secondary" onClick={() => void handleResetMemory()}>
                <RotateCcw className="h-3.5 w-3.5" />
                Reset Memory
              </Button>
            </div>
          </CardHeader>
          <CardContent className="space-y-2 text-xs">
            <div className="grid grid-cols-3 gap-2">
              <div className="rounded-lg border border-slate-200 p-2.5 dark:border-slate-800">
                <div className="text-slate-500">Events (30d)</div>
                <div className="mt-0.5 text-base font-bold">{memorySummary?.total_events ?? 0}</div>
              </div>
              <div className="rounded-lg border border-slate-200 p-2.5 dark:border-slate-800">
                <div className="text-slate-500">Reclaimed</div>
                <div className="mt-0.5 text-base font-bold text-emerald-600 dark:text-emerald-400">
                  {formatBytes(memorySummary?.total_reclaimed_bytes ?? 0)}
                </div>
              </div>
              <div className="rounded-lg border border-slate-200 p-2.5 dark:border-slate-800">
                <div className="text-slate-500">Rejected</div>
                <div className="mt-0.5 text-base font-bold">{memorySummary?.total_rejected_count ?? 0}</div>
              </div>
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  );
};
