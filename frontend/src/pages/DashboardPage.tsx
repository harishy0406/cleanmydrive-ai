import React from 'react';
import {
  HardDrive,
  RefreshCw,
  Database,
  Shield,
  Activity,
  Cpu,
  ArrowUpRight,
} from 'lucide-react';
import {
  BarChart,
  Bar,
  XAxis,
  YAxis,
  Tooltip,
  ResponsiveContainer,
  Legend,
} from 'recharts';
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
  Badge,
  Button,
} from '../components/ui/primitives';
import { cn, formatBytes, formatPercent } from '../lib/format';
import type { AppInfo, NavSection, StorageOverview } from '../types/app';

interface DashboardPageProps {
  overview: StorageOverview | null;
  appInfo: AppInfo | null;
  loading: boolean;
  error: string | null;
  onRefresh: () => void;
  onNavigate: (section: NavSection) => void;
}

export const DashboardPage: React.FC<DashboardPageProps> = ({
  overview,
  appInfo,
  loading,
  error,
  onRefresh,
  onNavigate,
}) => {
  const drives = overview?.drives ?? [];

  const chartData = drives.map((d) => ({
    name: d.drive_path.replace(/\\$/, ''),
    UsedGB: Number((d.used_bytes / 1024 ** 3).toFixed(2)),
    FreeGB: Number((d.available_capacity / 1024 ** 3).toFixed(2)),
  }));

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Storage Dashboard</h1>
          <p className="text-sm text-slate-500 dark:text-slate-400">
            Real-time Windows drive discovery and local storage telemetry
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Button variant="secondary" size="sm" onClick={() => onNavigate('analyzer')}>
            Inspect User Paths
            <ArrowUpRight className="h-3.5 w-3.5" />
          </Button>
          <Button size="sm" onClick={onRefresh} disabled={loading}>
            <RefreshCw className={cn('h-3.5 w-3.5', loading && 'animate-spin')} />
            {loading ? 'Refreshing...' : 'Refresh Drives'}
          </Button>
        </div>
      </div>

      {error && (
        <div className="rounded-lg border border-rose-500/30 bg-rose-500/10 px-4 py-3 text-sm text-rose-700 dark:text-rose-300">
          {error}
        </div>
      )}

      {/* Top KPI Row */}
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Total Capacity</CardDescription>
            <CardTitle className="text-2xl font-bold">
              {overview ? formatBytes(overview.total_capacity) : '—'}
            </CardTitle>
          </CardHeader>
          <CardContent>
            <p className="text-xs text-slate-500 dark:text-slate-400">
              {overview
                ? `${overview.fixed_drive_count} fixed • ${overview.removable_count} removable`
                : 'Scanning volumes...'}
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Used Storage</CardDescription>
            <CardTitle className="text-2xl font-bold">
              {overview ? formatBytes(overview.total_used) : '—'}
            </CardTitle>
          </CardHeader>
          <CardContent>
            <p className="text-xs text-slate-500 dark:text-slate-400">
              {overview ? `${formatPercent(overview.used_percent)} occupied across drives` : '—'}
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Available Free Space</CardDescription>
            <CardTitle className="text-2xl font-bold text-emerald-600 dark:text-emerald-400">
              {overview ? formatBytes(overview.total_available) : '—'}
            </CardTitle>
          </CardHeader>
          <CardContent>
            <p className="text-xs text-slate-500 dark:text-slate-400">
              Dynamically queried via Win32 APIs
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Engine & Database</CardDescription>
            <CardTitle className="flex items-center gap-2 text-lg font-semibold">
              <Database className="h-4 w-4 text-sky-500" />
              {appInfo?.db_healthy ? 'SQLite Ready' : 'Initializing'}
            </CardTitle>
          </CardHeader>
          <CardContent>
            <p className="text-xs text-slate-500 dark:text-slate-400">
              {appInfo?.phase ?? 'Phase 1'}
            </p>
          </CardContent>
        </Card>
      </div>

      {/* Connected Drives List */}
      <div className="space-y-3">
        <div className="flex items-center justify-between">
          <h2 className="text-base font-semibold">Connected Drives</h2>
          <Badge variant="outline">{drives.length} discovered</Badge>
        </div>

        {drives.length === 0 && !loading ? (
          <Card>
            <CardContent className="py-8 text-center text-sm text-slate-500 dark:text-slate-400">
              No accessible fixed or removable drives were returned. Click Refresh Drives to retry.
            </CardContent>
          </Card>
        ) : (
          <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
            {drives.map((drive) => {
              const barColor =
                drive.used_percent >= 90
                  ? 'bg-rose-500'
                  : drive.used_percent >= 75
                  ? 'bg-amber-500'
                  : 'bg-sky-500';

              return (
                <Card key={drive.drive_id}>
                  <CardContent className="p-5">
                    <div className="flex items-start justify-between gap-3">
                      <div className="flex items-center gap-3">
                        <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-slate-100 text-slate-700 dark:bg-slate-800 dark:text-sky-400">
                          <HardDrive className="h-5 w-5" />
                        </div>
                        <div>
                          <div className="flex items-center gap-2">
                            <span className="text-base font-semibold">
                              {drive.drive_path}
                            </span>
                            <span className="text-sm text-slate-500 dark:text-slate-400">
                              {drive.volume_label || 'Local Disk'}
                            </span>
                          </div>
                          <div className="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
                            {formatBytes(drive.used_bytes)} used of{' '}
                            {formatBytes(drive.total_capacity)}
                          </div>
                        </div>
                      </div>

                      <div className="flex flex-wrap items-center gap-1.5">
                        {drive.is_system_drive && <Badge variant="sky">System Drive</Badge>}
                        {drive.filesystem_type && (
                          <Badge variant="outline">{drive.filesystem_type}</Badge>
                        )}
                        <Badge variant="default" className="capitalize">
                          {drive.drive_type}
                        </Badge>
                      </div>
                    </div>

                    <div className="mt-4 space-y-1.5">
                      <div className="h-2.5 w-full overflow-hidden rounded-full bg-slate-100 dark:bg-slate-800">
                        <div
                          className={cn('h-full rounded-full transition-all', barColor)}
                          style={{ width: `${Math.min(100, Math.max(0, drive.used_percent))}%` }}
                        />
                      </div>
                      <div className="flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
                        <span>{formatPercent(drive.used_percent)} used</span>
                        <span className="font-medium text-emerald-600 dark:text-emerald-400">
                          {formatBytes(drive.available_capacity)} free
                        </span>
                      </div>
                    </div>
                  </CardContent>
                </Card>
              );
            })}
          </div>
        )}
      </div>

      {/* Visualization + Roadmap Readiness */}
      <div className="grid grid-cols-1 gap-4 xl:grid-cols-3">
        <Card className="xl:col-span-2">
          <CardHeader>
            <CardTitle>Capacity Breakdown by Drive (GB)</CardTitle>
            <CardDescription>Used vs. available storage across discovered volumes</CardDescription>
          </CardHeader>
          <CardContent className="h-64">
            {chartData.length > 0 ? (
              <ResponsiveContainer width="100%" height="100%">
                <BarChart data={chartData} margin={{ top: 8, right: 16, left: 0, bottom: 0 }}>
                  <XAxis dataKey="name" stroke="#94a3b8" fontSize={12} />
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
                  <Legend wrapperStyle={{ fontSize: '12px' }} />
                  <Bar dataKey="UsedGB" name="Used (GB)" stackId="a" fill="#0ea5e9" radius={[0, 0, 0, 0]} />
                  <Bar dataKey="FreeGB" name="Free (GB)" stackId="a" fill="#10b981" radius={[4, 4, 0, 0]} />
                </BarChart>
              </ResponsiveContainer>
            ) : (
              <div className="flex h-full items-center justify-center text-xs text-slate-500">
                No drive metrics available for chart
              </div>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Intelligence Pipeline</CardTitle>
            <CardDescription>Upcoming modules wired into this foundation</CardDescription>
          </CardHeader>
          <CardContent className="space-y-3 text-xs">
            <div className="flex items-start gap-2.5 rounded-lg border border-slate-200 p-2.5 dark:border-slate-800">
              <Activity className="mt-0.5 h-4 w-4 shrink-0 text-sky-500" />
              <div>
                <div className="font-semibold">Phase 2: Storage Scanner</div>
                <div className="text-slate-500 dark:text-slate-400">
                  Concurrent directory walker with junction-loop protection
                </div>
              </div>
            </div>
            <div className="flex items-start gap-2.5 rounded-lg border border-slate-200 p-2.5 dark:border-slate-800">
              <Shield className="mt-0.5 h-4 w-4 shrink-0 text-emerald-500" />
              <div>
                <div className="font-semibold">Phase 3–4: Footprints & Safety</div>
                <div className="text-slate-500 dark:text-slate-400">
                  App Footprint Detective, Evidence Score, What-If Simulator & Quarantine
                </div>
              </div>
            </div>
            <div className="flex items-start gap-2.5 rounded-lg border border-slate-200 p-2.5 dark:border-slate-800">
              <Cpu className="mt-0.5 h-4 w-4 shrink-0 text-amber-500" />
              <div>
                <div className="font-semibold">Phase 5–6: Ask My Storage & Leaks</div>
                <div className="text-slate-500 dark:text-slate-400">
                  Space Leak Detective, Budgets, Digital Twin & local llama.cpp AI
                </div>
              </div>
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  );
};
