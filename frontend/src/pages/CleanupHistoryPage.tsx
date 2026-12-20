import React, { useCallback, useEffect, useState } from 'react';
import { Archive, History, RefreshCw, RotateCcw, Search, Trash2 } from 'lucide-react';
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
import type { HistoryRecord, QuarantineVaultSummary } from '../types/app';

export const CleanupHistoryPage: React.FC = () => {
  const [records, setRecords] = useState<HistoryRecord[]>([]);
  const [vault, setVault] = useState<QuarantineVaultSummary | null>(null);
  const [loading, setLoading] = useState<boolean>(false);
  const [busyID, setBusyID] = useState<string | null>(null);
  const [statusFilter, setStatusFilter] = useState<string>('');
  const [search, setSearch] = useState<string>('');
  const [statusMsg, setStatusMsg] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  const loadAll = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const [list, vaultSum] = await Promise.all([
        backendService.getCleanupHistoryFiltered(100, statusFilter, search),
        backendService.getQuarantineVault(),
      ]);
      setRecords(list);
      setVault(vaultSum);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setLoading(false);
    }
  }, [statusFilter, search]);

  useEffect(() => {
    void loadAll();
  }, [loadAll]);

  const handleRestore = async (cleanupID: string) => {
    setBusyID(cleanupID);
    setError(null);
    setStatusMsg(null);
    try {
      await backendService.restoreQuarantineItem(cleanupID);
      setStatusMsg(`Restored item ${cleanupID} back to its original path.`);
      await loadAll();
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setBusyID(null);
    }
  };

  const handleDeleteVaultItem = async (cleanupID: string) => {
    setBusyID(cleanupID);
    setError(null);
    setStatusMsg(null);
    try {
      await backendService.deleteQuarantineItem(cleanupID);
      setStatusMsg(`Permanently removed quarantined item ${cleanupID}.`);
      await loadAll();
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setBusyID(null);
    }
  };

  const handlePurgeExpired = async () => {
    setBusyID('purge');
    setError(null);
    setStatusMsg(null);
    try {
      const count = await backendService.purgeQuarantineExpired();
      setStatusMsg(`Purged ${count} expired quarantine item${count === 1 ? '' : 's'}.`);
      await loadAll();
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setBusyID(null);
    }
  };

  const totalReclaimed = records.reduce(
    (sum, r) => (r.cleanup_status === 'success' && !r.restored_at ? sum + r.target_size : sum),
    0
  );
  const succeededCount = records.filter((r) => r.cleanup_status === 'success').length;
  const skippedCount = records.filter((r) => r.cleanup_status.startsWith('skipped')).length;
  const failedCount = records.filter((r) => r.cleanup_status === 'failed').length;

  const vaultPct =
    vault && vault.max_bytes > 0
      ? Math.min(100, (vault.total_bytes / vault.max_bytes) * 100)
      : 0;

  const statusVariant = (status: string) => {
    if (status === 'success') return 'emerald' as const;
    if (status.startsWith('skipped')) return 'amber' as const;
    return 'rose' as const;
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Cleanup History</h1>
          <p className="text-sm text-slate-500 dark:text-slate-400">
            Audit trail of executed cleanups, skipped/locked targets, and Quarantine Vault management
          </p>
        </div>
        <div className="flex items-center gap-3">
          <Badge variant="sky">{formatBytes(totalReclaimed)} net reclaimed</Badge>
          <Button size="sm" variant="secondary" onClick={loadAll} disabled={loading}>
            <RefreshCw className={cn('h-3.5 w-3.5', loading && 'animate-spin')} />
            Refresh
          </Button>
        </div>
      </div>

      {statusMsg && (
        <div className="rounded-lg border border-emerald-500/30 bg-emerald-500/10 px-4 py-2.5 text-xs text-emerald-700 dark:text-emerald-300">
          {statusMsg}
        </div>
      )}
      {error && (
        <div className="rounded-lg border border-rose-500/30 bg-rose-500/10 px-4 py-2.5 text-xs text-rose-700 dark:text-rose-300">
          {error}
        </div>
      )}

      {/* Summary KPIs */}
      <div className="grid grid-cols-2 gap-4 lg:grid-cols-4">
        <Card>
          <CardContent className="p-4">
            <div className="text-xs text-slate-500">Succeeded</div>
            <div className="mt-1 text-xl font-bold text-emerald-600 dark:text-emerald-400">
              {succeededCount}
            </div>
          </CardContent>
        </Card>
        <Card>
          <CardContent className="p-4">
            <div className="text-xs text-slate-500">Skipped / Locked</div>
            <div className="mt-1 text-xl font-bold text-amber-600 dark:text-amber-400">
              {skippedCount}
            </div>
          </CardContent>
        </Card>
        <Card>
          <CardContent className="p-4">
            <div className="text-xs text-slate-500">Failed / Interrupted</div>
            <div className="mt-1 text-xl font-bold text-rose-600 dark:text-rose-400">
              {failedCount}
            </div>
          </CardContent>
        </Card>
        <Card>
          <CardContent className="p-4">
            <div className="text-xs text-slate-500">Quarantine Vault</div>
            <div className="mt-1 text-xl font-bold">{formatBytes(vault?.total_bytes ?? 0)}</div>
          </CardContent>
        </Card>
      </div>

      {/* Quarantine Vault Management */}
      <Card>
        <CardHeader className="pb-3">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div>
              <CardTitle className="flex items-center gap-2">
                <Archive className="h-4 w-4 text-sky-500" />
                Quarantine Vault
              </CardTitle>
              <CardDescription>
                {vault
                  ? `${vault.item_count} stored item(s) • ${formatBytes(vault.total_bytes)} of ${formatBytes(vault.max_bytes)} quota`
                  : 'Inspecting local quarantine vault...'}
              </CardDescription>
            </div>
            <Button
              size="sm"
              variant="secondary"
              disabled={!vault || vault.expired_count === 0 || busyID === 'purge'}
              onClick={handlePurgeExpired}
            >
              <Trash2 className="h-3.5 w-3.5" />
              Purge Expired ({vault?.expired_count ?? 0})
            </Button>
          </div>
          <div className="mt-2 h-1.5 w-full overflow-hidden rounded-full bg-slate-200 dark:bg-slate-800">
            <div
              className={cn(
                'h-full rounded-full transition-all',
                vaultPct > 85 ? 'bg-rose-500' : 'bg-sky-500'
              )}
              style={{ width: `${vaultPct}%` }}
            />
          </div>
        </CardHeader>
        {vault && vault.items && vault.items.length > 0 && (
          <CardContent className="divide-y divide-slate-200 pt-0 dark:divide-slate-800">
            {vault.items.map((item) => (
              <div
                key={item.cleanup_id}
                className="flex flex-wrap items-center justify-between gap-3 py-2.5 text-xs"
              >
                <div className="min-w-0 flex-1">
                  <div className="flex items-center gap-2">
                    <span className="truncate font-mono font-medium" title={item.original_path}>
                      {item.original_path}
                    </span>
                    {item.is_expired && <Badge variant="rose">Expired</Badge>}
                  </div>
                  <div className="text-[11px] text-slate-500">
                    {formatBytes(item.size_bytes)} • Expires{' '}
                    {item.expires_at ? item.expires_at.slice(0, 10) : '—'}
                  </div>
                </div>
                <div className="flex shrink-0 items-center gap-2">
                  <Button
                    size="sm"
                    variant="secondary"
                    disabled={busyID === item.cleanup_id}
                    onClick={() => handleRestore(item.cleanup_id)}
                  >
                    <RotateCcw className="h-3.5 w-3.5" />
                    Restore
                  </Button>
                  <Button
                    size="sm"
                    variant="danger"
                    disabled={busyID === item.cleanup_id}
                    onClick={() => handleDeleteVaultItem(item.cleanup_id)}
                  >
                    <Trash2 className="h-3.5 w-3.5" />
                    Delete
                  </Button>
                </div>
              </div>
            ))}
          </CardContent>
        )}
      </Card>

      {/* Audit Log */}
      <Card>
        <CardHeader>
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div>
              <CardTitle className="flex items-center gap-2">
                <History className="h-4 w-4 text-sky-500" />
                Audit Log
              </CardTitle>
              <CardDescription>
                Every approved, skipped, failed, and restored cleanup operation persisted in SQLite
              </CardDescription>
            </div>
            <div className="flex flex-wrap items-center gap-2">
              <div className="relative">
                <Search className="absolute left-2.5 top-2 h-3.5 w-3.5 text-slate-400" />
                <input
                  type="text"
                  placeholder="Search path or rule..."
                  value={search}
                  onChange={(e) => setSearch(e.target.value)}
                  className="h-8 rounded-lg border border-slate-300 bg-transparent pl-8 pr-3 text-xs dark:border-slate-700"
                />
              </div>
              <select
                aria-label="Filter cleanup status"
                value={statusFilter}
                onChange={(e) => setStatusFilter(e.target.value)}
                className="h-8 rounded-lg border border-slate-300 bg-white px-2.5 text-xs dark:border-slate-700 dark:bg-slate-900"
              >
                <option value="">All statuses</option>
                <option value="success">Success</option>
                <option value="skipped_locked">Skipped (Locked)</option>
                <option value="skipped_protected">Skipped (Protected)</option>
                <option value="failed">Failed / Interrupted</option>
                <option value="in_progress">In Progress</option>
              </select>
            </div>
          </div>
        </CardHeader>
        <CardContent>
          {records.length === 0 ? (
            <div className="py-10 text-center text-sm text-slate-500">
              No cleanup operations match the current filter.
            </div>
          ) : (
            <div className="divide-y divide-slate-200 dark:divide-slate-800">
              {records.map((rec) => (
                <div
                  key={rec.cleanup_id}
                  className="flex flex-wrap items-center justify-between gap-4 py-3 text-xs"
                >
                  <div className="min-w-0 flex-1 space-y-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <Badge variant={statusVariant(rec.cleanup_status)}>{rec.cleanup_status}</Badge>
                      <Badge variant="outline">{rec.operation_type}</Badge>
                      {rec.rule_id && <span className="font-mono text-slate-500">{rec.rule_id}</span>}
                      {rec.restored_at && <Badge variant="sky">Restored</Badge>}
                    </div>
                    <div
                      className="truncate font-mono text-slate-700 dark:text-slate-300"
                      title={rec.original_path}
                    >
                      {rec.original_path}
                    </div>
                    {rec.error_message && (
                      <div className="text-[11px] text-amber-600 dark:text-amber-400">
                        {rec.error_message}
                      </div>
                    )}
                  </div>

                  <div className="flex shrink-0 items-center gap-3">
                    <div className="text-right">
                      <div className="font-semibold">{formatBytes(rec.target_size)}</div>
                      <div className="text-[11px] text-slate-500">
                        {rec.timestamp ? rec.timestamp.slice(0, 19).replace('T', ' ') : '—'}
                      </div>
                    </div>
                    {rec.can_restore && (
                      <Button
                        size="sm"
                        variant="secondary"
                        disabled={busyID === rec.cleanup_id}
                        onClick={() => handleRestore(rec.cleanup_id)}
                      >
                        <RotateCcw className="h-3.5 w-3.5" />
                        {busyID === rec.cleanup_id ? 'Restoring...' : 'Restore'}
                      </Button>
                    )}
                  </div>
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
};
