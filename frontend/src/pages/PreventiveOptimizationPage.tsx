import React, { useCallback, useEffect, useState } from 'react';
import { ArrowRightLeft, RefreshCw, ShieldAlert, Terminal, Wrench } from 'lucide-react';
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
import type { OptimizationWorkflow, RelocationRecommendation } from '../types/app';

export const PreventiveOptimizationPage: React.FC = () => {
  const [relocations, setRelocations] = useState<RelocationRecommendation[]>([]);
  const [workflows, setWorkflows] = useState<OptimizationWorkflow[]>([]);
  const [loading, setLoading] = useState<boolean>(false);

  const loadAll = useCallback(async () => {
    setLoading(true);
    try {
      const [rels, wfs] = await Promise.all([
        backendService.getRelocationRecommendations(),
        backendService.getOptimizationWorkflows(),
      ]);
      setRelocations(rels);
      setWorkflows(wfs);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadAll();
  }, [loadAll]);

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Preventive Optimization</h1>
          <p className="text-sm text-slate-500 dark:text-slate-400">
            Intelligent cross-drive relocation and opt-in guided workflows for Docker, WSL2, and Windows
          </p>
        </div>
        <Button size="sm" variant="secondary" onClick={loadAll} disabled={loading}>
          <RefreshCw className={cn('h-3.5 w-3.5', loading && 'animate-spin')} />
          Refresh
        </Button>
      </div>

      {/* Intelligent Storage Relocation */}
      <div className="space-y-3">
        <h2 className="flex items-center gap-2 text-base font-semibold">
          <ArrowRightLeft className="h-4 w-4 text-sky-500" />
          Intelligent Storage Relocation
        </h2>
        {relocations.length === 0 ? (
          <Card>
            <CardContent className="py-8 text-center text-sm text-slate-500">
              No cross-drive relocation opportunities found (requires a secondary fixed drive and ≥100 MB relocatable caches/SDKs).
            </CardContent>
          </Card>
        ) : (
          <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
            {relocations.map((r) => (
              <Card key={r.id}>
                <CardHeader className="pb-2">
                  <div className="flex items-center justify-between">
                    <CardTitle className="text-sm">{r.workload}</CardTitle>
                    <Badge variant="sky">{formatBytes(r.size_bytes)}</Badge>
                  </div>
                  <CardDescription>
                    Move from {r.source_drive} to {r.dest_drive} via {r.env_var_name}
                  </CardDescription>
                </CardHeader>
                <CardContent className="space-y-2 text-xs">
                  <div className="rounded-md bg-slate-100 p-2 font-mono text-[11px] dark:bg-slate-950">
                    {r.command_preview}
                  </div>
                  <div className="text-slate-500">{r.performance_note}</div>
                  <div className="text-[11px] text-emerald-600 dark:text-emerald-400">
                    Rollback: {r.rollback_guidance}
                  </div>
                </CardContent>
              </Card>
            ))}
          </div>
        )}
      </div>

      {/* Guided Opt-In Workflows */}
      <div className="space-y-3">
        <h2 className="flex items-center gap-2 text-base font-semibold">
          <Wrench className="h-4 w-4 text-sky-500" />
          Guided System Workflows (Opt-In Only)
        </h2>
        <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
          {workflows.map((wf) => (
            <Card key={wf.id}>
              <CardHeader className="pb-2">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <CardTitle className="text-sm">{wf.title}</CardTitle>
                  <div className="flex gap-1.5">
                    <Badge variant={wf.detected ? 'emerald' : 'outline'}>
                      {wf.detected ? 'Detected' : 'Not Detected'}
                    </Badge>
                    {wf.requires_elevation && <Badge variant="amber">Admin Required</Badge>}
                    {wf.reversible && <Badge variant="sky">Reversible</Badge>}
                  </div>
                </div>
                <CardDescription>{wf.summary}</CardDescription>
              </CardHeader>
              <CardContent className="space-y-2.5 text-xs">
                <ul className="space-y-1 text-slate-600 dark:text-slate-300">
                  {wf.steps.map((s) => (
                    <li key={s}>• {s}</li>
                  ))}
                </ul>
                <div className="flex items-center gap-2 rounded-md bg-slate-100 p-2 font-mono text-[11px] dark:bg-slate-950">
                  <Terminal className="h-3.5 w-3.5 shrink-0 text-sky-500" />
                  <span className="truncate" title={wf.command}>{wf.command}</span>
                </div>
                <div className="flex items-start gap-1.5 text-[11px] text-amber-600 dark:text-amber-400">
                  <ShieldAlert className="mt-0.5 h-3.5 w-3.5 shrink-0" />
                  <span>{wf.warning}</span>
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      </div>
    </div>
  );
};
