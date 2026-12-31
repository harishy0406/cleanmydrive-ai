import React, { useCallback, useEffect, useState } from 'react';
import {
  Activity,
  AlertTriangle,
  Gauge,
  Network,
  RefreshCw,
  TrendingUp,
} from 'lucide-react';
import {
  AreaChart,
  Area,
  XAxis,
  YAxis,
  Tooltip,
  ResponsiveContainer,
} from 'recharts';
import {
  Badge,
  Button,
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '../components/ui/primitives';
import { cn, formatBytes } from '../lib/format';
import { backendService } from '../services/backend';
import type {
  DriveInfo,
  ExhaustionForecast,
  Snapshot,
  SnapshotComparison,
  SpaceLeak,
  StorageBudget,
  TwinGraph,
  TwinNode,
} from '../types/app';

interface StorageHistoryPageProps {
  drives: DriveInfo[];
}

type HistoryTab = 'trends' | 'leaks' | 'budgets' | 'twin';

export const StorageHistoryPage: React.FC<StorageHistoryPageProps> = ({ drives }) => {
  const [tab, setTab] = useState<HistoryTab>('trends');
  const [driveID, setDriveID] = useState<string>(drives[0]?.drive_id ?? '');
  const [windowKey, setWindowKey] = useState<string>('7d');
  const [snaps, setSnaps] = useState<Snapshot[]>([]);
  const [comparison, setComparison] = useState<SnapshotComparison | null>(null);
  const [leaks, setLeaks] = useState<SpaceLeak[]>([]);
  const [budgets, setBudgets] = useState<StorageBudget[]>([]);
  const [forecast, setForecast] = useState<ExhaustionForecast | null>(null);
  const [twin, setTwin] = useState<TwinGraph | null>(null);
  const [selectedNode, setSelectedNode] = useState<TwinNode | null>(null);
  const [loading, setLoading] = useState<boolean>(false);

  useEffect(() => {
    if (drives.length > 0 && !driveID) {
      const sys = drives.find((d) => d.is_system_drive) ?? drives[0];
      setDriveID(sys.drive_id);
    }
  }, [drives, driveID]);

  const loadAll = useCallback(async () => {
    setLoading(true);
    try {
      const [sList, comp, lkList, budList, fc, tw] = await Promise.all([
        backendService.getStorageSnapshots(driveID, 30),
        backendService.compareStorageSnapshots(driveID, windowKey),
        backendService.analyzeSpaceLeaks(driveID, windowKey === '30d' ? 30 : windowKey === '24h' ? 1 : 7),
        backendService.getStorageBudgets(),
        backendService.forecastDriveExhaustion(driveID),
        backendService.getStorageDigitalTwin(),
      ]);
      setSnaps(sList);
      setComparison(comp);
      setLeaks(lkList);
      setBudgets(budList);
      setForecast(fc);
      setTwin(tw);
    } finally {
      setLoading(false);
    }
  }, [driveID, windowKey]);

  useEffect(() => {
    void loadAll();
  }, [loadAll]);

  const handleAdjustBudget = async (b: StorageBudget, deltaGB: number) => {
    const nextGB = Math.max(5, Math.round(b.limit_bytes / 1024 ** 3) + deltaGB);
    await backendService.updateStorageBudget(b.category, nextGB, b.alert_threshold_pct, b.enabled);
    setBudgets(await backendService.getStorageBudgets());
  };

  const chartData = [...snaps].reverse().map((s) => ({
    date: s.created_at.slice(5, 10),
    UsedGB: Number((s.total_used_bytes / 1024 ** 3).toFixed(2)),
  }));

  const twinNodes = twin?.nodes ?? [];
  const driveNodes = twinNodes.filter((n) => n.node_type === 'drive');
  const midNodes = twinNodes.filter((n) => ['app', 'project', 'ai_runtime'].includes(n.node_type));
  const leafNodes = twinNodes.filter((n) => ['cache', 'artifact', 'ai_model'].includes(n.node_type));

  const badgeForBudget = (status: string) => {
    if (status === 'exceeded') return 'rose' as const;
    if (status === 'warning') return 'amber' as const;
    if (status === 'disabled') return 'outline' as const;
    return 'emerald' as const;
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Storage History & Digital Twin</h1>
          <p className="text-sm text-slate-500 dark:text-slate-400">
            Snapshot diffs, Space Leak Detective, category budgets, exhaustion forecasts & topology map
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          {drives.length > 0 && (
            <select
              aria-label="Select drive for history"
              value={driveID}
              onChange={(e) => setDriveID(e.target.value)}
              className="h-8 rounded-lg border border-slate-300 bg-white px-2.5 text-xs dark:border-slate-700 dark:bg-slate-900"
            >
              {drives.map((d) => (
                <option key={d.drive_id} value={d.drive_id}>
                  {d.drive_path} ({d.volume_label || 'Local Disk'})
                </option>
              ))}
            </select>
          )}
          <select
            aria-label="Select comparison window"
            value={windowKey}
            onChange={(e) => setWindowKey(e.target.value)}
            className="h-8 rounded-lg border border-slate-300 bg-white px-2.5 text-xs dark:border-slate-700 dark:bg-slate-900"
          >
            <option value="previous">Previous Scan</option>
            <option value="24h">Last 24 Hours</option>
            <option value="7d">Last 7 Days</option>
            <option value="30d">Last 30 Days</option>
          </select>
          <Button size="sm" variant="secondary" onClick={loadAll} disabled={loading}>
            <RefreshCw className={cn('h-3.5 w-3.5', loading && 'animate-spin')} />
            Refresh
          </Button>
        </div>
      </div>

      {/* Exhaustion Forecast Banner */}
      {forecast && (
        <Card className={forecast.has_sufficient_data && forecast.days_until_full > 0 && forecast.days_until_full < 30 ? 'border-amber-500/40 bg-amber-500/5' : ''}>
          <CardContent className="flex flex-wrap items-center justify-between gap-3 p-4 text-xs">
            <div className="flex items-center gap-2.5">
              <Gauge className="h-4 w-4 text-sky-500" />
              <span>{forecast.message}</span>
            </div>
            <Badge variant={forecast.has_sufficient_data ? 'sky' : 'outline'}>
              {forecast.snapshot_count} snapshots
            </Badge>
          </CardContent>
        </Card>
      )}

      {/* Tabs */}
      <div className="flex flex-wrap gap-2 border-b border-slate-200 pb-2 dark:border-slate-800">
        {(
          [
            { id: 'trends', label: 'Snapshots & Trends', icon: TrendingUp },
            { id: 'leaks', label: `Space Leak Detective (${leaks.length})`, icon: Activity },
            { id: 'budgets', label: 'Storage Budgets', icon: AlertTriangle },
            { id: 'twin', label: 'Storage Digital Twin', icon: Network },
          ] as { id: HistoryTab; label: string; icon: React.FC<{ className?: string }> }[]
        ).map((t) => {
          const Icon = t.icon;
          return (
            <button
              key={t.id}
              type="button"
              onClick={() => setTab(t.id)}
              className={cn(
                'inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-medium transition-colors cursor-pointer',
                tab === t.id
                  ? 'bg-sky-500/15 text-sky-700 dark:text-sky-300'
                  : 'text-slate-600 hover:bg-slate-100 dark:text-slate-400 dark:hover:bg-slate-800/60'
              )}
            >
              <Icon className="h-3.5 w-3.5" />
              {t.label}
            </button>
          );
        })}
      </div>

      {/* Tab 1: Trends */}
      {tab === 'trends' && (
        <div className="space-y-4">
          <Card>
            <CardHeader>
              <CardTitle>Drive Usage Over Time (GB)</CardTitle>
              <CardDescription>{comparison?.insight || 'Run scans regularly to track growth.'}</CardDescription>
            </CardHeader>
            <CardContent className="h-64">
              {chartData.length > 0 ? (
                <ResponsiveContainer width="100%" height="100%">
                  <AreaChart data={chartData} margin={{ top: 8, right: 16, left: 0, bottom: 0 }}>
                    <XAxis dataKey="date" stroke="#94a3b8" fontSize={12} />
                    <YAxis stroke="#94a3b8" fontSize={12} unit=" GB" />
                    <Tooltip
                      contentStyle={{
                        backgroundColor: '#0f172a',
                        borderColor: '#1e293b',
                        borderRadius: '0.5rem',
                        color: '#f8fafc',
                        fontSize: '12px',
                      }}
                    />
                    <Area type="monotone" dataKey="UsedGB" stroke="#0ea5e9" fill="#0ea5e9" fillOpacity={0.2} />
                  </AreaChart>
                </ResponsiveContainer>
              ) : (
                <div className="flex h-full items-center justify-center text-xs text-slate-500">
                  No snapshots captured yet. Complete a scan in Storage Analyzer to record one.
                </div>
              )}
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle>Top Growing Folders ({windowKey})</CardTitle>
            </CardHeader>
            <CardContent className="space-y-2 text-xs">
              {(comparison?.top_growing ?? []).length === 0 ? (
                <p className="text-slate-500">No growing folders detected in this window.</p>
              ) : (
                (comparison?.top_growing ?? []).map((g) => (
                  <div
                    key={g.path}
                    className="flex items-center justify-between gap-2 rounded-md border border-slate-200 px-3 py-2 dark:border-slate-800"
                  >
                    <span className="truncate font-mono" title={g.path}>
                      {g.path} {g.is_new && <Badge variant="sky" className="ml-1">New</Badge>}
                    </span>
                    <span className="shrink-0 font-semibold text-amber-600 dark:text-amber-400">
                      +{formatBytes(g.delta_bytes)}
                    </span>
                  </div>
                ))
              )}
            </CardContent>
          </Card>
        </div>
      )}

      {/* Tab 2: Space Leak Detective */}
      {tab === 'leaks' && (
        <div className="space-y-3">
          {leaks.length === 0 ? (
            <Card>
              <CardContent className="py-10 text-center text-sm text-slate-500">
                No persistent space leaks detected yet. Space Leak Detective flags folders growing ≥50 MB or regrowing after cleanup.
              </CardContent>
            </Card>
          ) : (
            leaks.map((l) => (
              <Card key={l.leak_id}>
                <CardContent className="p-4 text-xs">
                  <div className="flex flex-wrap items-start justify-between gap-2">
                    <div className="space-y-1">
                      <div className="flex flex-wrap items-center gap-2">
                        <span className="text-sm font-semibold">{l.app_name}</span>
                        {l.regrowth_count > 0 && (
                          <Badge variant="rose">Regrew {l.regrowth_count}x</Badge>
                        )}
                        {l.suspected_process && (
                          <Badge variant="amber">Active: {l.suspected_process}</Badge>
                        )}
                      </div>
                      <div className="font-mono text-slate-500">{l.path}</div>
                      <p className="text-slate-700 dark:text-slate-300">{l.explanation}</p>
                    </div>
                    <div className="text-right">
                      <div className="text-sm font-bold text-amber-600 dark:text-amber-400">
                        +{formatBytes(l.growth_bytes)}
                      </div>
                      <div className="text-[11px] text-slate-500">
                        ~{formatBytes(l.growth_rate_per_day)}/day
                      </div>
                    </div>
                  </div>
                </CardContent>
              </Card>
            ))
          )}
        </div>
      )}

      {/* Tab 3: Storage Budgets */}
      {tab === 'budgets' && (
        <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
          {budgets.map((b) => (
            <Card key={b.budget_id}>
              <CardContent className="space-y-3 p-4 text-xs">
                <div className="flex items-center justify-between">
                  <span className="text-sm font-semibold">{b.display_name}</span>
                  <Badge variant={badgeForBudget(b.status)}>{b.status}</Badge>
                </div>
                <div className="h-2 w-full overflow-hidden rounded-full bg-slate-200 dark:bg-slate-800">
                  <div
                    className={cn(
                      'h-full rounded-full transition-all',
                      b.status === 'exceeded'
                        ? 'bg-rose-500'
                        : b.status === 'warning'
                        ? 'bg-amber-500'
                        : 'bg-emerald-500'
                    )}
                    style={{ width: `${Math.min(100, b.used_percent)}%` }}
                  />
                </div>
                <div className="flex items-center justify-between">
                  <span className="text-slate-500">
                    {formatBytes(b.used_bytes)} / {formatBytes(b.limit_bytes)} ({b.used_percent.toFixed(0)}%)
                  </span>
                  <div className="flex gap-1.5">
                    <Button size="sm" variant="secondary" onClick={() => void handleAdjustBudget(b, -10)}>
                      -10 GB
                    </Button>
                    <Button size="sm" variant="secondary" onClick={() => void handleAdjustBudget(b, 10)}>
                      +10 GB
                    </Button>
                  </div>
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      )}

      {/* Tab 4: Storage Digital Twin */}
      {tab === 'twin' && (
        <Card>
          <CardHeader>
            <CardTitle>Live Storage Digital Twin</CardTitle>
            <CardDescription>
              Visual map linking drives → apps, projects & AI runtimes → caches, artifacts & models
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="grid grid-cols-1 gap-4 md:grid-cols-3">
              <div>
                <div className="mb-2 text-[11px] font-semibold uppercase tracking-wider text-slate-500">
                  Drives ({driveNodes.length})
                </div>
                <div className="space-y-2">
                  {driveNodes.map((n) => (
                    <button
                      key={n.node_id}
                      type="button"
                      onClick={() => setSelectedNode(n)}
                      className={cn(
                        'w-full rounded-lg border px-3 py-2 text-left text-xs transition-colors cursor-pointer',
                        selectedNode?.node_id === n.node_id
                          ? 'border-sky-500 bg-sky-500/10'
                          : 'border-slate-200 hover:bg-slate-50 dark:border-slate-800 dark:hover:bg-slate-800/60'
                      )}
                    >
                      <div className="font-semibold">{n.label}</div>
                      <div className="text-[11px] text-slate-500">{formatBytes(n.size_bytes)} used</div>
                    </button>
                  ))}
                </div>
              </div>

              <div>
                <div className="mb-2 text-[11px] font-semibold uppercase tracking-wider text-slate-500">
                  Apps, Projects & Runtimes ({midNodes.length})
                </div>
                <div className="space-y-2">
                  {midNodes.map((n) => (
                    <button
                      key={n.node_id}
                      type="button"
                      onClick={() => setSelectedNode(n)}
                      className={cn(
                        'w-full rounded-lg border px-3 py-2 text-left text-xs transition-colors cursor-pointer',
                        selectedNode?.node_id === n.node_id
                          ? 'border-sky-500 bg-sky-500/10'
                          : 'border-slate-200 hover:bg-slate-50 dark:border-slate-800 dark:hover:bg-slate-800/60'
                      )}
                    >
                      <div className="flex items-center justify-between gap-2">
                        <span className="truncate font-semibold">{n.label}</span>
                        <Badge variant="outline">{n.node_type}</Badge>
                      </div>
                      <div className="text-[11px] text-slate-500">{formatBytes(n.size_bytes)}</div>
                    </button>
                  ))}
                </div>
              </div>

              <div>
                <div className="mb-2 text-[11px] font-semibold uppercase tracking-wider text-slate-500">
                  Caches, Artifacts & Models ({leafNodes.length})
                </div>
                <div className="space-y-2">
                  {leafNodes.map((n) => (
                    <button
                      key={n.node_id}
                      type="button"
                      onClick={() => setSelectedNode(n)}
                      className={cn(
                        'w-full rounded-lg border px-3 py-2 text-left text-xs transition-colors cursor-pointer',
                        selectedNode?.node_id === n.node_id
                          ? 'border-sky-500 bg-sky-500/10'
                          : 'border-slate-200 hover:bg-slate-50 dark:border-slate-800 dark:hover:bg-slate-800/60'
                      )}
                    >
                      <div className="flex items-center justify-between gap-2">
                        <span className="truncate font-semibold">{n.label}</span>
                        <Badge variant="sky">{n.node_type}</Badge>
                      </div>
                      <div className="text-[11px] text-slate-500">{formatBytes(n.size_bytes)}</div>
                    </button>
                  ))}
                </div>
              </div>
            </div>

            {selectedNode && (
              <div className="rounded-lg border border-sky-500/30 bg-sky-500/5 p-3 text-xs">
                <div className="flex items-center justify-between">
                  <span className="font-semibold">{selectedNode.label}</span>
                  <Badge variant="sky">{selectedNode.node_type}</Badge>
                </div>
                {selectedNode.path && (
                  <div className="mt-1 font-mono text-[11px] text-slate-500">{selectedNode.path}</div>
                )}
                <div className="mt-1.5 text-[11px] text-slate-600 dark:text-slate-300">
                  Connected relationships:{' '}
                  {(twin?.edges ?? []).filter(
                    (e) =>
                      e.source_node_id === selectedNode.node_id ||
                      e.target_node_id === selectedNode.node_id
                  ).length}
                </div>
              </div>
            )}
          </CardContent>
        </Card>
      )}
    </div>
  );
};
