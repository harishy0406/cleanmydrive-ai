import React, { useCallback, useEffect, useState } from 'react';
import { History, RefreshCw, RotateCcw } from 'lucide-react';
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
import type { HistoryRecord } from '../types/app';

export const CleanupHistoryPage: React.FC = () => {
  const [records, setRecords] = useState<HistoryRecord[]>([]);
  const [loading, setLoading] = useState<boolean>(false);
  const [restoringID, setRestoringID] = useState<string | null>(null);
  const [statusMsg, setStatusMsg] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  const loadHistory = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const list = await backendService.getCleanupHistory(100);
      setRecords(list);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadHistory();
  }, [loadHistory]);

  const handleRestore = async (cleanupID: string) => {
    setRestoringID(cleanupID);
    setError(null);
    setStatusMsg(null);
    try {
      await backendService.restoreQuarantineItem(cleanupID);
      setStatusMsg(`Restored item ${cleanupID} back to its original path.`);
      await loadHistory();
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setRestoringID(null);
    }
  };

  const totalReclaimed = records.reduce(
    (sum, r) => (r.cleanup_status === 'success' && !r.restored_at ? sum + r.target_size : sum),
    0
  );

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
            Audit trail of executed cleanups, skipped/locked targets, and Quarantine recovery
          </p>
        </div>
        <div className="flex items-center gap-3">
          <Badge variant="sky">{formatBytes(totalReclaimed)} net reclaimed</Badge>
          <Button size="sm" variant="secondary" onClick={loadHistory} disabled={loading}>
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

      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <History className="h-4 w-4 text-sky-500" />
            Audit Log
          </CardTitle>
          <CardDescription>
            Every approved, skipped, failed, and restored cleanup operation persisted in SQLite
          </CardDescription>
        </CardHeader>
        <CardContent>
          {records.length === 0 ? (
            <div className="py-10 text-center text-sm text-slate-500">
              No cleanup operations recorded yet.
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
                    <div className="truncate font-mono text-slate-700 dark:text-slate-300" title={rec.original_path}>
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
                        disabled={restoringID === rec.cleanup_id}
                        onClick={() => handleRestore(rec.cleanup_id)}
                      >
                        <RotateCcw className="h-3.5 w-3.5" />
                        {restoringID === rec.cleanup_id ? 'Restoring...' : 'Restore'}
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
