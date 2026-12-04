import React, { useCallback, useEffect, useState } from 'react';
import {
  ChevronRight,
  FileText,
  Folder,
  FolderOpen,
  GitBranch,
  HardDrive,
  Play,
  Search,
  Square,
  AlertTriangle,
  CheckCircle2,
  ArrowLeft,
} from 'lucide-react';
import {
  BarChart,
  Bar,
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
  DirNode,
  DriveInfo,
  ScanMode,
  ScanProgress,
  ScanSummary,
  UserDirectories,
} from '../types/app';

interface StorageAnalyzerPageProps {
  drives: DriveInfo[];
  directories: UserDirectories | null;
}

type AnalyzerTab = 'explorer' | 'largest' | 'extensions' | 'paths';

export const StorageAnalyzerPage: React.FC<StorageAnalyzerPageProps> = ({
  drives,
  directories,
}) => {
  const [mode, setMode] = useState<ScanMode>('quick');
  const [selectedDrive, setSelectedDrive] = useState<string>(drives[0]?.drive_path ?? 'C:\\');
  const [customPath, setCustomPath] = useState<string>('');
  const [scanning, setScanning] = useState<boolean>(false);
  const [progress, setProgress] = useState<ScanProgress | null>(null);
  const [summary, setSummary] = useState<ScanSummary | null>(null);
  const [scanError, setScanError] = useState<string | null>(null);

  // Explorer drill-down & filters
  const [tab, setTab] = useState<AnalyzerTab>('explorer');
  const [breadcrumbs, setBreadcrumbs] = useState<string[]>([]);
  const [nodes, setNodes] = useState<DirNode[]>([]);
  const [loadingNodes, setLoadingNodes] = useState<boolean>(false);
  const [search, setSearch] = useState<string>('');
  const [minSizeMB, setMinSizeMB] = useState<number>(0);
  const [statusFilter, setStatusFilter] = useState<string>('');

  useEffect(() => {
    if (drives.length > 0 && !drives.some((d) => d.drive_path === selectedDrive)) {
      setSelectedDrive(drives[0].drive_path);
    }
  }, [drives, selectedDrive]);

  const loadLatest = useCallback(async () => {
    try {
      const latest = await backendService.getLatestScan('');
      if (latest) {
        setSummary(latest);
        setNodes(latest.root_nodes ?? []);
        setBreadcrumbs([]);
      }
    } catch {
      // Ignore initial empty state
    }
  }, []);

  useEffect(() => {
    void loadLatest();
  }, [loadLatest]);

  useEffect(() => {
    const offProgress = backendService.onScanProgress((p) => {
      setProgress(p);
    });
    const offComplete = backendService.onScanComplete((sum) => {
      setScanning(false);
      setProgress(null);
      if (sum) {
        setSummary(sum);
        setNodes(sum.root_nodes ?? []);
        setBreadcrumbs([]);
        setTab('explorer');
      }
    });
    const offError = backendService.onScanError((err) => {
      setScanning(false);
      setProgress(null);
      setScanError(err.error || 'Scan failed');
    });

    return () => {
      offProgress();
      offComplete();
      offError();
    };
  }, []);

  const currentParent = breadcrumbs.length > 0 ? breadcrumbs[breadcrumbs.length - 1] : '';

  const fetchChildren = useCallback(
    async (scanID: string, parentPath: string, q: string, minMB: number, status: string) => {
      setLoadingNodes(true);
      try {
        const children = await backendService.getScanChildren(
          scanID,
          parentPath,
          q,
          minMB * 1024 * 1024,
          status
        );
        setNodes(children);
      } finally {
        setLoadingNodes(false);
      }
    },
    []
  );

  useEffect(() => {
    if (!summary?.session?.scan_id) return;
    void fetchChildren(summary.session.scan_id, currentParent, search, minSizeMB, statusFilter);
  }, [summary?.session?.scan_id, currentParent, search, minSizeMB, statusFilter, fetchChildren]);

  const handleStartScan = async () => {
    setScanError(null);
    const target = mode === 'full' ? selectedDrive : mode === 'custom' ? customPath.trim() : '';
    if (mode === 'custom' && !target) {
      setScanError('Please enter a directory path to scan.');
      return;
    }
    try {
      setScanning(true);
      setProgress(null);
      await backendService.startScan(mode, target);
    } catch (err) {
      setScanning(false);
      setScanError(err instanceof Error ? err.message : String(err));
    }
  };

  const handleCancelScan = async () => {
    await backendService.cancelScan();
  };

  const drillInto = (node: DirNode) => {
    setSearch('');
    setBreadcrumbs((prev) => [...prev, node.path]);
  };

  const navigateBreadcrumb = (index: number) => {
    if (index < 0) {
      setBreadcrumbs([]);
    } else {
      setBreadcrumbs((prev) => prev.slice(0, index + 1));
    }
  };

  const maxNodeSize = nodes.reduce((max, n) => Math.max(max, n.size_bytes), 0) || 1;

  const userDirEntries: { label: string; key: keyof UserDirectories; tag: string }[] = [
    { label: 'User Profile', key: 'user_profile', tag: 'ENV' },
    { label: 'Local AppData', key: 'local_app_data', tag: 'ENV' },
    { label: 'Roaming AppData', key: 'app_data', tag: 'ENV' },
    { label: 'ProgramData', key: 'program_data', tag: 'ENV' },
    { label: 'User Temp', key: 'temp', tag: 'TEMP' },
    { label: 'Downloads', key: 'downloads', tag: 'Known Folder' },
    { label: 'Documents', key: 'documents', tag: 'Known Folder' },
    { label: 'Desktop', key: 'desktop', tag: 'Known Folder' },
    { label: 'Pictures', key: 'pictures', tag: 'Known Folder' },
    { label: 'Videos', key: 'videos', tag: 'Known Folder' },
  ];

  const extChartData = (summary?.extension_totals ?? []).map((e) => ({
    ext: e.extension,
    SizeMB: Number((e.size_bytes / 1024 ** 2).toFixed(2)),
  }));

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Storage Analyzer</h1>
          <p className="text-sm text-slate-500 dark:text-slate-400">
            Concurrent directory traversal with junction guards, size breakdowns, and large-file detection
          </p>
        </div>
        <Badge variant="sky">Phase 2 Scanner Engine</Badge>
      </div>

      {/* Scan Control Bar */}
      <Card>
        <CardContent className="p-4">
          <div className="flex flex-wrap items-center gap-3">
            <div className="flex rounded-lg border border-slate-200 p-0.5 dark:border-slate-800">
              {(
                [
                  { id: 'quick', label: 'Quick Scan' },
                  { id: 'full', label: 'Drive Scan' },
                  { id: 'custom', label: 'Custom Path' },
                ] as { id: ScanMode; label: string }[]
              ).map((item) => (
                <button
                  key={item.id}
                  type="button"
                  disabled={scanning}
                  onClick={() => setMode(item.id)}
                  className={cn(
                    'rounded-md px-3 py-1.5 text-xs font-medium transition-colors cursor-pointer disabled:opacity-50',
                    mode === item.id
                      ? 'bg-sky-600 text-white'
                      : 'text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-100'
                  )}
                >
                  {item.label}
                </button>
              ))}
            </div>

            {mode === 'full' && (
              <select
                aria-label="Select drive"
                disabled={scanning}
                value={selectedDrive}
                onChange={(e) => setSelectedDrive(e.target.value)}
                className="h-9 rounded-lg border border-slate-300 bg-white px-3 text-sm dark:border-slate-700 dark:bg-slate-900"
              >
                {drives.map((d) => (
                  <option key={d.drive_id} value={d.drive_path}>
                    {d.drive_path} ({d.volume_label || 'Local Disk'}) — {formatBytes(d.used_bytes)} used
                  </option>
                ))}
              </select>
            )}

            {mode === 'custom' && (
              <input
                type="text"
                disabled={scanning}
                placeholder="Enter folder path (e.g. D:\Projects)"
                value={customPath}
                onChange={(e) => setCustomPath(e.target.value)}
                className="h-9 min-w-[260px] flex-1 rounded-lg border border-slate-300 bg-transparent px-3 text-sm dark:border-slate-700"
              />
            )}

            {mode === 'quick' && (
              <span className="text-xs text-slate-500 dark:text-slate-400">
                Scans AppData, Temp, Downloads, Documents, Desktop, Pictures & Videos
              </span>
            )}

            <div className="ml-auto flex items-center gap-2">
              {!scanning ? (
                <Button size="sm" onClick={handleStartScan}>
                  <Play className="h-3.5 w-3.5" />
                  Start Scan
                </Button>
              ) : (
                <Button size="sm" variant="danger" onClick={handleCancelScan}>
                  <Square className="h-3.5 w-3.5" />
                  Cancel Scan
                </Button>
              )}
            </div>
          </div>

          {scanError && (
            <div className="mt-3 rounded-lg border border-rose-500/30 bg-rose-500/10 px-3 py-2 text-xs text-rose-700 dark:text-rose-300">
              {scanError}
            </div>
          )}

          {scanning && (
            <div className="mt-4 space-y-2 rounded-lg border border-sky-500/25 bg-sky-500/5 p-3">
              <div className="flex flex-wrap items-center justify-between gap-2 text-xs">
                <span className="font-semibold text-sky-600 dark:text-sky-400">
                  Scanning filesystem...
                </span>
                <span className="text-slate-500 dark:text-slate-400">
                  {progress
                    ? `${progress.files_scanned.toLocaleString()} files • ${progress.dirs_scanned.toLocaleString()} folders • ${formatBytes(progress.bytes_scanned)}`
                    : 'Initializing workers...'}
                </span>
              </div>
              <div className="h-1.5 w-full overflow-hidden rounded-full bg-slate-200 dark:bg-slate-800">
                <div className="h-full w-1/3 animate-pulse rounded-full bg-sky-500" />
              </div>
              <div className="flex items-center justify-between text-[11px] text-slate-500">
                <span className="truncate font-mono">{progress?.current_path || 'Preparing...'}</span>
                {progress && progress.inaccessible_count > 0 && (
                  <span className="shrink-0 text-amber-500">
                    {progress.inaccessible_count} protected/locked skipped
                  </span>
                )}
              </div>
            </div>
          )}
        </CardContent>
      </Card>

      {/* Summary KPIs when a scan exists */}
      {summary && (
        <div className="grid grid-cols-2 gap-4 lg:grid-cols-5">
          <Card>
            <CardContent className="p-4">
              <div className="text-xs text-slate-500">Measured Size</div>
              <div className="mt-1 text-xl font-bold">{formatBytes(summary.session.total_bytes)}</div>
            </CardContent>
          </Card>
          <Card>
            <CardContent className="p-4">
              <div className="text-xs text-slate-500">Files Scanned</div>
              <div className="mt-1 text-xl font-bold">{summary.session.files_scanned.toLocaleString()}</div>
            </CardContent>
          </Card>
          <Card>
            <CardContent className="p-4">
              <div className="text-xs text-slate-500">Directories</div>
              <div className="mt-1 text-xl font-bold">{summary.session.dirs_scanned.toLocaleString()}</div>
            </CardContent>
          </Card>
          <Card>
            <CardContent className="p-4">
              <div className="text-xs text-slate-500">Duration</div>
              <div className="mt-1 text-xl font-bold">
                {(summary.session.scan_duration_ms / 1000).toFixed(2)}s
              </div>
            </CardContent>
          </Card>
          <Card>
            <CardContent className="p-4">
              <div className="text-xs text-slate-500">Scan Status</div>
              <div className="mt-1 flex items-center gap-2">
                <Badge variant={summary.session.status === 'completed' ? 'emerald' : 'amber'}>
                  {summary.session.status}
                </Badge>
                {summary.session.inaccessible_count > 0 && (
                  <span className="text-[11px] text-amber-500">
                    {summary.session.inaccessible_count} skipped
                  </span>
                )}
              </div>
            </CardContent>
          </Card>
        </div>
      )}

      {/* Navigation Tabs */}
      <div className="flex flex-wrap gap-2 border-b border-slate-200 pb-2 dark:border-slate-800">
        {(
          [
            { id: 'explorer', label: 'Directory Explorer' },
            { id: 'largest', label: 'Largest Folders & Files' },
            { id: 'extensions', label: 'Extensions Breakdown' },
            { id: 'paths', label: 'Discovered User Paths' },
          ] as { id: AnalyzerTab; label: string }[]
        ).map((t) => (
          <button
            key={t.id}
            type="button"
            onClick={() => setTab(t.id)}
            className={cn(
              'rounded-lg px-3 py-1.5 text-xs font-medium transition-colors cursor-pointer',
              tab === t.id
                ? 'bg-sky-500/15 text-sky-700 dark:text-sky-300'
                : 'text-slate-600 hover:bg-slate-100 dark:text-slate-400 dark:hover:bg-slate-800/60'
            )}
          >
            {t.label}
          </button>
        ))}
      </div>

      {/* Tab Content */}
      {tab === 'explorer' && (
        <Card>
          <CardHeader className="pb-3">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div className="flex flex-wrap items-center gap-1.5 text-xs">
                <button
                  type="button"
                  onClick={() => navigateBreadcrumb(-1)}
                  className="inline-flex items-center gap-1 rounded px-2 py-1 font-medium hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
                >
                  <HardDrive className="h-3.5 w-3.5 text-sky-500" />
                  Scan Roots
                </button>
                {breadcrumbs.map((crumb, idx) => (
                  <React.Fragment key={crumb}>
                    <ChevronRight className="h-3.5 w-3.5 text-slate-400" />
                    <button
                      type="button"
                      onClick={() => navigateBreadcrumb(idx)}
                      className="max-w-[180px] truncate rounded px-2 py-1 font-mono hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
                      title={crumb}
                    >
                      {crumb.split(/[\\/]/).filter(Boolean).pop() || crumb}
                    </button>
                  </React.Fragment>
                ))}
              </div>

              {breadcrumbs.length > 0 && (
                <Button
                  size="sm"
                  variant="ghost"
                  onClick={() => navigateBreadcrumb(breadcrumbs.length - 2)}
                >
                  <ArrowLeft className="h-3.5 w-3.5" />
                  Up
                </Button>
              )}
            </div>

            <div className="mt-3 flex flex-wrap items-center gap-2">
              <div className="relative flex-1 min-w-[200px]">
                <Search className="absolute left-2.5 top-2.5 h-3.5 w-3.5 text-slate-400" />
                <input
                  type="text"
                  placeholder="Filter folders by path..."
                  value={search}
                  onChange={(e) => setSearch(e.target.value)}
                  className="h-8 w-full rounded-lg border border-slate-300 bg-transparent pl-8 pr-3 text-xs dark:border-slate-700"
                />
              </div>
              <select
                aria-label="Minimum folder size"
                value={minSizeMB}
                onChange={(e) => setMinSizeMB(Number(e.target.value))}
                className="h-8 rounded-lg border border-slate-300 bg-white px-2.5 text-xs dark:border-slate-700 dark:bg-slate-900"
              >
                <option value={0}>Any size</option>
                <option value={10}>&gt;= 10 MB</option>
                <option value={100}>&gt;= 100 MB</option>
                <option value={1024}>&gt;= 1 GB</option>
              </select>
              <select
                aria-label="Scan status filter"
                value={statusFilter}
                onChange={(e) => setStatusFilter(e.target.value)}
                className="h-8 rounded-lg border border-slate-300 bg-white px-2.5 text-xs dark:border-slate-700 dark:bg-slate-900"
              >
                <option value="">All statuses</option>
                <option value="measured">Measured only</option>
                <option value="incomplete">Incomplete only</option>
              </select>
            </div>
          </CardHeader>

          <CardContent>
            {!summary ? (
              <div className="py-10 text-center text-sm text-slate-500">
                No scan results yet. Click <strong>Start Scan</strong> above to analyze your storage.
              </div>
            ) : loadingNodes ? (
              <div className="py-8 text-center text-xs text-slate-500">Loading directory nodes...</div>
            ) : nodes.length === 0 ? (
              <div className="py-8 text-center text-xs text-slate-500">
                No subdirectories match the current filter.
              </div>
            ) : (
              <div className="divide-y divide-slate-200 dark:divide-slate-800">
                {nodes.map((node) => {
                  const pct = Math.max(2, Math.round((node.size_bytes / maxNodeSize) * 100));
                  return (
                    <button
                      key={node.result_id}
                      type="button"
                      onClick={() => drillInto(node)}
                      className="flex w-full items-center justify-between gap-4 py-2.5 px-2 text-left hover:bg-slate-50 dark:hover:bg-slate-800/40 rounded-md transition-colors cursor-pointer"
                    >
                      <div className="min-w-0 flex-1">
                        <div className="flex items-center gap-2">
                          <Folder className="h-4 w-4 shrink-0 text-sky-500" />
                          <span className="truncate text-sm font-medium" title={node.path}>
                            {breadcrumbs.length === 0 ? node.path : node.name}
                          </span>
                          {node.has_git_marker && (
                            <Badge variant="amber" className="gap-1">
                              <GitBranch className="h-2.5 w-2.5" />
                              .git
                            </Badge>
                          )}
                          {node.scan_status === 'incomplete' ? (
                            <Badge variant="rose" className="gap-1">
                              <AlertTriangle className="h-2.5 w-2.5" />
                              incomplete
                            </Badge>
                          ) : (
                            <Badge variant="emerald" className="gap-1">
                              <CheckCircle2 className="h-2.5 w-2.5" />
                              measured
                            </Badge>
                          )}
                        </div>
                        <div className="mt-1.5 flex items-center gap-3">
                          <div className="h-1.5 w-40 overflow-hidden rounded-full bg-slate-200 dark:bg-slate-800">
                            <div
                              className="h-full rounded-full bg-sky-500"
                              style={{ width: `${pct}%` }}
                            />
                          </div>
                          <span className="text-[11px] text-slate-500">
                            {node.file_count.toLocaleString()} files • {node.dir_count.toLocaleString()} folders
                            {node.empty_dirs_count > 0 ? ` • ${node.empty_dirs_count} empty` : ''}
                          </span>
                        </div>
                      </div>

                      <div className="shrink-0 text-right">
                        <div className="text-sm font-semibold">{formatBytes(node.size_bytes)}</div>
                        <div className="text-[11px] text-slate-500">
                          {node.last_modified ? node.last_modified.slice(0, 10) : '—'}
                        </div>
                      </div>
                    </button>
                  );
                })}
              </div>
            )}
          </CardContent>
        </Card>
      )}

      {tab === 'largest' && (
        <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
          <Card>
            <CardHeader>
              <CardTitle>Top Largest Folders</CardTitle>
              <CardDescription>Heaviest directories across the latest scan</CardDescription>
            </CardHeader>
            <CardContent className="space-y-2 text-xs">
              {(summary?.top_folders ?? []).slice(0, 15).map((f) => (
                <div
                  key={f.result_id}
                  className="flex items-center justify-between gap-2 rounded-md border border-slate-200 px-3 py-2 dark:border-slate-800"
                >
                  <span className="truncate font-mono" title={f.path}>
                    {f.path}
                  </span>
                  <span className="shrink-0 font-semibold">{formatBytes(f.size_bytes)}</span>
                </div>
              ))}
              {(!summary || summary.top_folders.length === 0) && (
                <p className="text-slate-500">Run a scan to populate top folders.</p>
              )}
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle>Top Largest Files</CardTitle>
              <CardDescription>Largest individual files discovered</CardDescription>
            </CardHeader>
            <CardContent className="space-y-2 text-xs">
              {(summary?.largest_files ?? []).slice(0, 15).map((lf) => (
                <div
                  key={lf.file_id}
                  className="flex items-center justify-between gap-2 rounded-md border border-slate-200 px-3 py-2 dark:border-slate-800"
                >
                  <span className="flex min-w-0 items-center gap-2">
                    <FileText className="h-3.5 w-3.5 shrink-0 text-sky-500" />
                    <span className="truncate font-mono" title={lf.path}>
                      {lf.path}
                    </span>
                  </span>
                  <span className="shrink-0 font-semibold">{formatBytes(lf.size_bytes)}</span>
                </div>
              ))}
              {(!summary || summary.largest_files.length === 0) && (
                <p className="text-slate-500">Run a scan to populate largest files.</p>
              )}
            </CardContent>
          </Card>
        </div>
      )}

      {tab === 'extensions' && (
        <Card>
          <CardHeader>
            <CardTitle>Storage by File Extension (MB)</CardTitle>
            <CardDescription>Top file types consuming space in the scanned scope</CardDescription>
          </CardHeader>
          <CardContent className="h-72">
            {extChartData.length > 0 ? (
              <ResponsiveContainer width="100%" height="100%">
                <BarChart data={extChartData} margin={{ top: 8, right: 16, left: 0, bottom: 0 }}>
                  <XAxis dataKey="ext" stroke="#94a3b8" fontSize={12} />
                  <YAxis stroke="#94a3b8" fontSize={12} unit=" MB" />
                  <Tooltip
                    contentStyle={{
                      backgroundColor: '#0f172a',
                      borderColor: '#1e293b',
                      borderRadius: '0.5rem',
                      color: '#f8fafc',
                      fontSize: '12px',
                    }}
                  />
                  <Bar dataKey="SizeMB" name="Size (MB)" fill="#0ea5e9" radius={[4, 4, 0, 0]} />
                </BarChart>
              </ResponsiveContainer>
            ) : (
              <div className="flex h-full items-center justify-center text-xs text-slate-500">
                Run a scan to view extension distribution.
              </div>
            )}
          </CardContent>
        </Card>
      )}

      {tab === 'paths' && (
        <Card>
          <CardHeader>
            <CardTitle>Dynamically Discovered User Directories</CardTitle>
            <CardDescription>
              Resolved via Windows environment variables and Known Folder APIs
            </CardDescription>
          </CardHeader>
          <CardContent>
            <div className="grid grid-cols-1 gap-3 md:grid-cols-2">
              {userDirEntries.map((item) => {
                const value = directories?.[item.key] || 'Not resolved';
                return (
                  <div
                    key={item.key}
                    className="flex items-start justify-between gap-3 rounded-lg border border-slate-200 bg-slate-50/60 p-3 dark:border-slate-800 dark:bg-slate-950/50"
                  >
                    <div className="min-w-0 flex-1">
                      <div className="flex items-center gap-2">
                        <FolderOpen className="h-3.5 w-3.5 shrink-0 text-sky-500" />
                        <span className="text-xs font-semibold">{item.label}</span>
                      </div>
                      <div
                        className="mt-1 truncate font-mono text-xs text-slate-600 dark:text-slate-300"
                        title={value}
                      >
                        {value}
                      </div>
                    </div>
                    <Badge variant="outline">{item.tag}</Badge>
                  </div>
                );
              })}
            </div>
          </CardContent>
        </Card>
      )}
    </div>
  );
};
