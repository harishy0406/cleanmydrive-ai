import React, { useCallback, useEffect, useState } from 'react';
import {
  AlertTriangle,
  AppWindow,
  Boxes,
  CheckSquare,
  ChevronDown,
  ChevronRight,
  Cpu,
  FlaskConical,
  GitBranch,
  RefreshCw,
  Shield,
  Sparkles,
  Square,
  Trash2,
  X,
} from 'lucide-react';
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
import { cn, formatBytes, formatPercent } from '../lib/format';
import { backendService } from '../services/backend';
import type {
  CleanupPreview,
  DetectionReport,
  ExecutionReport,
  RuleMatch,
  RuleSummary,
  SimulationResult,
} from '../types/app';

type RecTab = 'rules' | 'footprints' | 'projects' | 'aimodels' | 'catalog';

export const RecommendationsPage: React.FC = () => {
  const [tab, setTab] = useState<RecTab>('rules');
  const [report, setReport] = useState<DetectionReport | null>(null);
  const [catalog, setCatalog] = useState<RuleSummary[]>([]);
  const [loading, setLoading] = useState<boolean>(false);
  const [error, setError] = useState<string | null>(null);
  const [selectedIDs, setSelectedIDs] = useState<Record<string, boolean>>({});
  const [expandedIDs, setExpandedIDs] = useState<Record<string, boolean>>({});
  const [categoryFilter, setCategoryFilter] = useState<string>('all');
  const [simResult, setSimResult] = useState<SimulationResult | null>(null);
  const [simLoading, setSimLoading] = useState<boolean>(false);
  const [preview, setPreview] = useState<CleanupPreview | null>(null);
  const [executing, setExecuting] = useState<boolean>(false);
  const [execReport, setExecReport] = useState<ExecutionReport | null>(null);

  const runAnalysis = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const [rep, rulesList] = await Promise.all([
        backendService.runDetection(''),
        backendService.getRuleCatalog(),
      ]);
      if (rep) {
        setReport(rep);
        const defaults: Record<string, boolean> = {};
        for (const m of rep.rule_matches ?? []) {
          if (m.risk_tier === 'safe') {
            defaults[m.match_id] = true;
          }
        }
        setSelectedIDs(defaults);
      }
      setCatalog(rulesList);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    const loadExisting = async () => {
      try {
        const [existing, rulesList] = await Promise.all([
          backendService.getLatestDetection(),
          backendService.getRuleCatalog(),
        ]);
        setCatalog(rulesList);
        if (existing) {
          setReport(existing);
        } else {
          await runAnalysis();
        }
      } catch {
        await runAnalysis();
      }
    };
    void loadExisting();
  }, [runAnalysis]);

  const matches = report?.rule_matches ?? [];
  const filteredMatches =
    categoryFilter === 'all' ? matches : matches.filter((m) => m.category === categoryFilter);

  const selectedBytes = matches.reduce(
    (sum, m) => (selectedIDs[m.match_id] ? sum + m.size_bytes : sum),
    0
  );
  const selectedCount = Object.values(selectedIDs).filter(Boolean).length;

  const selectedIDList = Object.entries(selectedIDs)
    .filter(([, v]) => v)
    .map(([k]) => k);

  const handleSimulate = async () => {
    if (selectedIDList.length === 0) return;
    setSimLoading(true);
    setError(null);
    try {
      const res = await backendService.simulateCleanup(selectedIDList);
      setSimResult(res);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setSimLoading(false);
    }
  };

  const handleOpenPreview = async () => {
    if (selectedIDList.length === 0) return;
    setError(null);
    setExecReport(null);
    try {
      const p = await backendService.buildCleanupPreview(selectedIDList);
      setPreview(p);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    }
  };

  const handleExecuteCleanup = async () => {
    if (selectedIDList.length === 0) return;
    setExecuting(true);
    setError(null);
    try {
      const rep = await backendService.executeCleanup(selectedIDList);
      setExecReport(rep);
      setPreview(null);
      setSimResult(null);
      await runAnalysis();
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setExecuting(false);
    }
  };

  const toggleSelect = (id: string) => {
    setSelectedIDs((prev) => ({ ...prev, [id]: !prev[id] }));
  };

  const toggleExpand = (id: string) => {
    setExpandedIDs((prev) => ({ ...prev, [id]: !prev[id] }));
  };

  const handleToggleRule = async (rule: RuleSummary, nextEnabled: boolean) => {
    await backendService.setRuleEnabled(rule.id, nextEnabled);
    setCatalog((prev) => prev.map((r) => (r.id === rule.id ? { ...r, enabled: nextEnabled } : r)));
  };

  const riskBadgeVariant = (tier: RuleMatch['risk_tier']) => {
    switch (tier) {
      case 'safe':
        return 'emerald' as const;
      case 'review':
        return 'amber' as const;
      default:
        return 'rose' as const;
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Cleanup & Intelligence</h1>
          <p className="text-sm text-slate-500 dark:text-slate-400">
            Declarative bloat rules, App Footprint Detective, Project Lifecycle & AI Model Manager
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Button size="sm" onClick={runAnalysis} disabled={loading}>
            <RefreshCw className={cn('h-3.5 w-3.5', loading && 'animate-spin')} />
            {loading ? 'Analyzing...' : 'Analyze Storage'}
          </Button>
        </div>
      </div>

      {error && (
        <div className="rounded-lg border border-rose-500/30 bg-rose-500/10 px-4 py-3 text-sm text-rose-700 dark:text-rose-300">
          {error}
        </div>
      )}

      {/* KPI Strip */}
      <div className="grid grid-cols-2 gap-4 lg:grid-cols-4">
        <Card>
          <CardContent className="p-4">
            <div className="text-xs text-slate-500">Rule-Detected Bloat</div>
            <div className="mt-1 text-xl font-bold text-sky-600 dark:text-sky-400">
              {formatBytes(report?.total_cleanable_bytes ?? 0)}
            </div>
            <div className="text-[11px] text-slate-500">{matches.length} targets matched</div>
          </CardContent>
        </Card>
        <Card>
          <CardContent className="p-4">
            <div className="text-xs text-slate-500">App Footprints</div>
            <div className="mt-1 text-xl font-bold">{report?.app_footprints?.length ?? 0}</div>
            <div className="text-[11px] text-slate-500">Unified app breakdowns</div>
          </CardContent>
        </Card>
        <Card>
          <CardContent className="p-4">
            <div className="text-xs text-slate-500">Project Artifacts</div>
            <div className="mt-1 text-xl font-bold">
              {formatBytes(report?.total_project_artifact_bytes ?? 0)}
            </div>
            <div className="text-[11px] text-slate-500">
              {report?.projects?.filter((p) => p.stale).length ?? 0} stale projects
            </div>
          </CardContent>
        </Card>
        <Card>
          <CardContent className="p-4">
            <div className="text-xs text-slate-500">Local AI Models</div>
            <div className="mt-1 text-xl font-bold">
              {formatBytes(report?.ai_models?.total_bytes ?? 0)}
            </div>
            <div className="text-[11px] text-slate-500">
              {report?.ai_models?.duplicate_count ?? 0} duplicate files
            </div>
          </CardContent>
        </Card>
      </div>

      {/* Tabs */}
      <div className="flex flex-wrap gap-2 border-b border-slate-200 pb-2 dark:border-slate-800">
        {(
          [
            { id: 'rules', label: 'Recommendations' },
            { id: 'footprints', label: 'App Footprints' },
            { id: 'projects', label: 'Project Lifecycle' },
            { id: 'aimodels', label: 'AI Model Manager' },
            { id: 'catalog', label: `Rule Catalog (${catalog.length})` },
          ] as { id: RecTab; label: string }[]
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

      {/* Tab 1: Rule Recommendations */}
      {tab === 'rules' && (
        <div className="space-y-4">
          <div className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-slate-200 bg-white px-4 py-3 dark:border-slate-800 dark:bg-slate-900">
            <div className="flex flex-wrap items-center gap-2">
              {['all', 'windows', 'browser', 'gaming', 'creator', 'developer'].map((cat) => (
                <button
                  key={cat}
                  type="button"
                  onClick={() => setCategoryFilter(cat)}
                  className={cn(
                    'rounded-md px-2.5 py-1 text-xs font-medium capitalize cursor-pointer',
                    categoryFilter === cat
                      ? 'bg-sky-600 text-white'
                      : 'bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-300'
                  )}
                >
                  {cat}
                </button>
              ))}
            </div>
            <div className="flex items-center gap-2 text-xs">
              <span className="mr-1">
                Selected: <strong>{selectedCount}</strong> items (
                <strong className="text-sky-600 dark:text-sky-400">{formatBytes(selectedBytes)}</strong>)
              </span>
              <Button
                size="sm"
                variant="secondary"
                disabled={selectedCount === 0 || simLoading}
                onClick={handleSimulate}
              >
                <FlaskConical className="h-3.5 w-3.5" />
                {simLoading ? 'Simulating...' : 'Simulate What-If'}
              </Button>
              <Button
                size="sm"
                disabled={selectedCount === 0 || executing}
                onClick={handleOpenPreview}
              >
                <Trash2 className="h-3.5 w-3.5" />
                Preview & Clean
              </Button>
            </div>
          </div>

          {execReport && (
            <div className="rounded-lg border border-emerald-500/30 bg-emerald-500/10 px-4 py-3 text-xs text-emerald-700 dark:text-emerald-300">
              Cleanup batch <strong>{execReport.batch_id}</strong> completed: {execReport.succeeded_count}{' '}
              succeeded ({formatBytes(execReport.reclaimed_bytes)} reclaimed), {execReport.skipped_count}{' '}
              skipped, {execReport.failed_count} failed.
            </div>
          )}

          {simResult && (
            <Card className="border-sky-500/30 bg-sky-500/5">
              <CardHeader className="pb-2">
                <div className="flex items-center justify-between">
                  <CardTitle className="flex items-center gap-2 text-sm">
                    <FlaskConical className="h-4 w-4 text-sky-500" />
                    What-If Storage Simulation
                  </CardTitle>
                  <button
                    type="button"
                    onClick={() => setSimResult(null)}
                    className="rounded p-1 text-slate-400 hover:text-slate-600 cursor-pointer"
                    aria-label="Close simulation"
                  >
                    <X className="h-4 w-4" />
                  </button>
                </div>
                <CardDescription>
                  Estimated recovery: <strong>{formatBytes(simResult.estimated_recovered_bytes)}</strong>{' '}
                  across {simResult.approved_count} approved items
                  {simResult.blocked_count > 0
                    ? ` (${simResult.blocked_count} protected items blocked)`
                    : ''}
                </CardDescription>
              </CardHeader>
              <CardContent className="space-y-3 text-xs">
                <div className="grid grid-cols-1 gap-3 md:grid-cols-2">
                  {simResult.drives.map((d) => (
                    <div
                      key={d.drive_path}
                      className="rounded-lg border border-slate-200 bg-white p-3 dark:border-slate-800 dark:bg-slate-900"
                    >
                      <div className="flex items-center justify-between font-semibold">
                        <span>
                          {d.drive_path} {d.volume_label && `(${d.volume_label})`}
                        </span>
                        <span className="text-emerald-600 dark:text-emerald-400">
                          +{formatBytes(d.recovered_bytes)} free
                        </span>
                      </div>
                      <div className="mt-1.5 text-[11px] text-slate-500">
                        Before: {formatPercent(d.before_used_percent)} used → After:{' '}
                        <strong>{formatPercent(d.after_used_percent)}</strong> used
                      </div>
                    </div>
                  ))}
                </div>
              </CardContent>
            </Card>
          )}

          {filteredMatches.length === 0 ? (
            <Card>
              <CardContent className="py-10 text-center text-sm text-slate-500">
                No bloat targets matched in this category.
              </CardContent>
            </Card>
          ) : (
            <div className="space-y-2.5">
              {filteredMatches.map((m) => {
                const isSelected = Boolean(selectedIDs[m.match_id]);
                const isExpanded = Boolean(expandedIDs[m.match_id]);
                return (
                  <Card key={m.match_id}>
                    <CardContent className="p-4">
                      <div className="flex items-start justify-between gap-3">
                        <div className="flex min-w-0 flex-1 items-start gap-3">
                          <button
                            type="button"
                            onClick={() => toggleSelect(m.match_id)}
                            aria-label={`Select ${m.rule_name}`}
                            className="mt-0.5 text-sky-500 cursor-pointer"
                          >
                            {isSelected ? (
                              <CheckSquare className="h-4 w-4" />
                            ) : (
                              <Square className="h-4 w-4 text-slate-400" />
                            )}
                          </button>
                          <div className="min-w-0 flex-1">
                            <div className="flex flex-wrap items-center gap-2">
                              <span className="text-sm font-semibold">{m.rule_name}</span>
                              <Badge variant={riskBadgeVariant(m.risk_tier)}>{m.risk_tier}</Badge>
                              <Badge variant="outline" className="capitalize">
                                {m.category}
                              </Badge>
                              {m.regenerable && <Badge variant="sky">Regenerable</Badge>}
                              {m.active_process_detected && (
                                <Badge variant="rose" className="gap-1">
                                  <AlertTriangle className="h-2.5 w-2.5" />
                                  App Running
                                </Badge>
                              )}
                            </div>
                            <div className="mt-1 truncate font-mono text-xs text-slate-500" title={m.path}>
                              {m.path}
                            </div>
                          </div>
                        </div>

                        <div className="flex shrink-0 items-center gap-3">
                          <div className="text-right">
                            <div className="text-sm font-bold">{formatBytes(m.size_bytes)}</div>
                            <div className="text-[11px] text-slate-500">
                              {m.file_count.toLocaleString()} files
                            </div>
                          </div>
                          <button
                            type="button"
                            onClick={() => toggleExpand(m.match_id)}
                            aria-label={`Details for ${m.rule_name}`}
                            className="rounded p-1 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
                          >
                            {isExpanded ? (
                              <ChevronDown className="h-4 w-4" />
                            ) : (
                              <ChevronRight className="h-4 w-4" />
                            )}
                          </button>
                        </div>
                      </div>

                      {isExpanded && (
                        <div className="mt-3 space-y-2 border-t border-slate-200 pt-3 text-xs dark:border-slate-800">
                          <div>
                            <span className="font-semibold">What it is: </span>
                            <span className="text-slate-600 dark:text-slate-300">{m.description}</span>
                          </div>
                          <div>
                            <span className="font-semibold">Why it grows: </span>
                            <span className="text-slate-600 dark:text-slate-300">{m.reason}</span>
                          </div>
                          <div>
                            <span className="font-semibold">Cleanup method: </span>
                            <span className="font-mono">{m.cleanup_method}</span>
                            {m.recommended_procedure && ` — ${m.recommended_procedure}`}
                          </div>
                          {m.warnings?.length > 0 && (
                            <div className="rounded-md bg-amber-500/10 p-2 text-amber-700 dark:text-amber-300">
                              {m.warnings.map((w) => (
                                <div key={w}>• {w}</div>
                              ))}
                            </div>
                          )}
                        </div>
                      )}
                    </CardContent>
                  </Card>
                );
              })}
            </div>
          )}
        </div>
      )}

      {/* Tab 2: App Footprints */}
      {tab === 'footprints' && (
        <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
          {(report?.app_footprints ?? []).map((fp) => (
            <Card key={fp.footprint_id}>
              <CardHeader>
                <div className="flex items-center justify-between">
                  <CardTitle className="flex items-center gap-2 text-base">
                    <AppWindow className="h-4 w-4 text-sky-500" />
                    {fp.app_name}
                  </CardTitle>
                  <div className="text-right">
                    <div className="text-sm font-bold">{formatBytes(fp.total_bytes)}</div>
                    <div className="text-[11px] text-emerald-600 dark:text-emerald-400">
                      {formatBytes(fp.cleanable_bytes)} cleanable
                    </div>
                  </div>
                </div>
                {fp.install_path && (
                  <CardDescription className="truncate font-mono">{fp.install_path}</CardDescription>
                )}
              </CardHeader>
              <CardContent className="space-y-2 text-xs">
                {fp.components.map((c) => (
                  <div
                    key={`${fp.footprint_id}-${c.path}-${c.label}`}
                    className="flex items-center justify-between gap-2 rounded-md border border-slate-200 px-3 py-2 dark:border-slate-800"
                  >
                    <div className="min-w-0 flex-1">
                      <div className="flex items-center gap-2">
                        <span className="font-medium">{c.label}</span>
                        <Badge variant={c.cleanable ? 'sky' : 'outline'}>
                          {c.cleanable ? 'Cleanable' : c.kind}
                        </Badge>
                      </div>
                      <div className="truncate font-mono text-[11px] text-slate-500" title={c.path}>
                        {c.path}
                      </div>
                    </div>
                    <span className="shrink-0 font-semibold">{formatBytes(c.size_bytes)}</span>
                  </div>
                ))}
              </CardContent>
            </Card>
          ))}
          {(report?.app_footprints?.length ?? 0) === 0 && (
            <Card className="lg:col-span-2">
              <CardContent className="py-10 text-center text-sm text-slate-500">
                No multi-location application footprints detected yet.
              </CardContent>
            </Card>
          )}
        </div>
      )}

      {/* Tab 3: Project Lifecycle */}
      {tab === 'projects' && (
        <div className="space-y-3">
          {(report?.projects ?? []).map((proj) => (
            <Card key={proj.project_id}>
              <CardContent className="p-4">
                <div className="flex flex-wrap items-start justify-between gap-3">
                  <div className="min-w-0 flex-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <Boxes className="h-4 w-4 text-sky-500" />
                      <span className="text-sm font-semibold">{proj.name}</span>
                      <Badge variant="outline">{proj.project_type}</Badge>
                      {proj.has_git && (
                        <Badge variant="emerald" className="gap-1">
                          <GitBranch className="h-2.5 w-2.5" />
                          .git protected
                        </Badge>
                      )}
                      {proj.stale ? (
                        <Badge variant="amber">Untouched {proj.inactive_days}d</Badge>
                      ) : (
                        <Badge variant="sky">Active ({proj.inactive_days}d)</Badge>
                      )}
                    </div>
                    <div className="mt-1 truncate font-mono text-xs text-slate-500">{proj.path}</div>
                  </div>
                  <div className="text-right">
                    <div className="text-sm font-bold text-amber-600 dark:text-amber-400">
                      {formatBytes(proj.total_artifact_size)}
                    </div>
                    <div className="text-[11px] text-slate-500">regenerable artifacts</div>
                  </div>
                </div>
                <div className="mt-3 flex flex-wrap gap-2">
                  {proj.artifacts.map((a) => (
                    <Badge key={a.path} variant="default">
                      {a.name}: {formatBytes(a.size_bytes)}
                    </Badge>
                  ))}
                </div>
              </CardContent>
            </Card>
          ))}
          {(report?.projects?.length ?? 0) === 0 && (
            <Card>
              <CardContent className="py-10 text-center text-sm text-slate-500">
                No projects with regenerable build/dependency artifacts found in standard user folders.
              </CardContent>
            </Card>
          )}
        </div>
      )}

      {/* Tab 4: AI Model Storage Manager */}
      {tab === 'aimodels' && (
        <div className="space-y-3">
          <Card>
            <CardContent className="flex items-center gap-3 p-4 text-xs text-slate-600 dark:text-slate-300">
              <Shield className="h-4 w-4 shrink-0 text-amber-500" />
              <span>
                AI models are always classified as <strong>Review First</strong>—CleanMyDrive AI
                never removes models automatically based on recency alone.
              </span>
            </CardContent>
          </Card>

          {(report?.ai_models?.assets ?? []).map((asset) => (
            <Card key={asset.model_entry_id}>
              <CardContent className="flex items-center justify-between gap-4 p-4">
                <div className="min-w-0 flex-1">
                  <div className="flex flex-wrap items-center gap-2">
                    <Cpu className="h-4 w-4 text-sky-500" />
                    <span className="text-sm font-semibold">{asset.model_name}</span>
                    <Badge variant="outline">{asset.runtime}</Badge>
                    {asset.is_duplicate && <Badge variant="rose">Duplicate</Badge>}
                    {asset.dependent_apps.map((app) => (
                      <Badge key={app} variant="sky">
                        {app}
                      </Badge>
                    ))}
                  </div>
                  <div className="mt-1 truncate font-mono text-xs text-slate-500" title={asset.path}>
                    {asset.path}
                  </div>
                  {asset.is_duplicate && asset.duplicate_of && (
                    <div className="mt-1 truncate text-[11px] text-rose-500">
                      Matches: {asset.duplicate_of}
                    </div>
                  )}
                </div>
                <div className="shrink-0 text-right">
                  <div className="text-sm font-bold">{formatBytes(asset.size_bytes)}</div>
                  <div className="text-[11px] text-slate-500">{asset.partial_hash.slice(0, 10)}</div>
                </div>
              </CardContent>
            </Card>
          ))}
          {(report?.ai_models?.assets?.length ?? 0) === 0 && (
            <Card>
              <CardContent className="py-10 text-center text-sm text-slate-500">
                No local GGUF, Ollama, Hugging Face, LM Studio, or Stable Diffusion models detected.
              </CardContent>
            </Card>
          )}
        </div>
      )}

      {/* Tab 5: Rule Catalog */}
      {tab === 'catalog' && (
        <div className="space-y-2">
          {catalog.map((rule) => (
            <Card key={rule.id}>
              <CardContent className="flex items-center justify-between gap-4 p-4">
                <div className="min-w-0 flex-1">
                  <div className="flex flex-wrap items-center gap-2">
                    <Sparkles className="h-3.5 w-3.5 text-sky-500" />
                    <span className="text-sm font-semibold">{rule.name}</span>
                    <Badge variant="outline">{rule.category}</Badge>
                    <Badge variant={rule.risk_tier === 'safe' ? 'emerald' : 'amber'}>
                      {rule.risk_tier}
                    </Badge>
                    <span className="font-mono text-[11px] text-slate-500">v{rule.version}</span>
                  </div>
                  <p className="mt-1 text-xs text-slate-500">{rule.description}</p>
                </div>
                <Switch
                  checked={rule.enabled}
                  label={`Toggle ${rule.name}`}
                  onChange={(v) => void handleToggleRule(rule, v)}
                />
              </CardContent>
            </Card>
          ))}
        </div>
      )}

      {/* Mandatory Dry-Run Preview Modal (FR-009) */}
      {preview && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4"
          role="dialog"
          aria-modal="true"
          aria-label="Dry-Run Cleanup Preview"
        >
          <Card className="max-h-[85vh] w-full max-w-2xl overflow-hidden flex flex-col">
            <CardHeader className="border-b border-slate-200 dark:border-slate-800">
              <div className="flex items-center justify-between">
                <CardTitle className="text-base">Dry-Run Cleanup Preview</CardTitle>
                <button
                  type="button"
                  onClick={() => setPreview(null)}
                  className="rounded p-1 text-slate-400 hover:text-slate-600 cursor-pointer"
                  aria-label="Close preview"
                >
                  <X className="h-4 w-4" />
                </button>
              </div>
              <CardDescription>
                {preview.approved_count} approved ({formatBytes(preview.total_size_bytes)}) •{' '}
                {preview.locked_count} locked • {preview.blocked_count} protected blocked
              </CardDescription>
            </CardHeader>
            <CardContent className="flex-1 space-y-2.5 overflow-y-auto p-5 text-xs">
              {preview.items.map((item) => (
                <div
                  key={item.match_id}
                  className="rounded-lg border border-slate-200 p-3 dark:border-slate-800"
                >
                  <div className="flex items-center justify-between gap-2">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="font-semibold">{item.rule_name}</span>
                      <Badge variant={item.evidence.score >= 80 ? 'emerald' : 'amber'}>
                        Evidence {item.evidence.score}/100 ({item.evidence.level})
                      </Badge>
                      <Badge variant="outline">{item.method}</Badge>
                      {item.locked && <Badge variant="rose">Locked (Will Skip)</Badge>}
                    </div>
                    <span className="font-bold">{formatBytes(item.size_bytes)}</span>
                  </div>
                  <div className="mt-1 truncate font-mono text-[11px] text-slate-500">
                    {item.path}
                  </div>
                </div>
              ))}
              {preview.blocked_items?.length > 0 && (
                <div className="rounded-lg border border-amber-500/30 bg-amber-500/10 p-3">
                  <div className="font-semibold text-amber-700 dark:text-amber-300">
                    Protected Paths Automatically Blocked:
                  </div>
                  {preview.blocked_items.map((b) => (
                    <div key={b.path} className="mt-1 truncate font-mono text-[11px]">
                      {b.path} — {b.reason}
                    </div>
                  ))}
                </div>
              )}
            </CardContent>
            <div className="flex items-center justify-end gap-2 border-t border-slate-200 p-4 dark:border-slate-800">
              <Button variant="secondary" size="sm" onClick={() => setPreview(null)}>
                Cancel
              </Button>
              <Button
                variant="danger"
                size="sm"
                disabled={executing || preview.approved_count === 0}
                onClick={handleExecuteCleanup}
              >
                <Trash2 className="h-3.5 w-3.5" />
                {executing ? 'Cleaning...' : 'Confirm & Execute Cleanup'}
              </Button>
            </div>
          </Card>
        </div>
      )}
    </div>
  );
};
