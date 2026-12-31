export type NavSection =
  | 'dashboard'
  | 'analyzer'
  | 'recommendations'
  | 'ask'
  | 'history'
  | 'optimize'
  | 'cleanup-history'
  | 'settings';

export type ThemeMode = 'system' | 'dark' | 'light';

export interface AppInfo {
  name: string;
  version: string;
  phase: string;
  os: string;
  arch: string;
  app_data_dir: string;
  config_path: string;
  db_path: string;
  log_path: string;
  db_healthy: boolean;
}

export interface DriveInfo {
  drive_id: string;
  drive_path: string;
  volume_label: string;
  total_capacity: number;
  available_capacity: number;
  used_bytes: number;
  used_percent: number;
  filesystem_type: string;
  drive_type: 'fixed' | 'removable' | string;
  is_system_drive: boolean;
  updated_at: string;
}

export interface StorageOverview {
  drives: DriveInfo[];
  total_capacity: number;
  total_used: number;
  total_available: number;
  used_percent: number;
  fixed_drive_count: number;
  removable_count: number;
}

export interface UserDirectories {
  user_profile: string;
  local_app_data: string;
  app_data: string;
  program_data: string;
  temp: string;
  tmp: string;
  downloads: string;
  documents: string;
  desktop: string;
  pictures: string;
  videos: string;
  system_drive: string;
  windows_dir: string;
}

export interface AppConfig {
  theme: ThemeMode;
  launch_on_startup: boolean;
  scan_exclusions: string[];
  protected_paths: string[];
  confirm_tier1_cleanup: boolean;
  ai_enabled: boolean;
  selected_model_id: string;
  quarantine_retention_days: number;
  quarantine_max_gb: number;
  leak_monitor_enabled: boolean;
  memory_retention_enabled: boolean;
  scan_concurrency: number;
  rule_auto_update: boolean;
}

export type ScanMode = 'quick' | 'full' | 'custom';
export type ScanStatus = 'measured' | 'estimated' | 'incomplete';
export type SessionStatus = 'running' | 'completed' | 'cancelled' | 'failed';

export interface ScanSession {
  scan_id: string;
  drive_path: string;
  scan_mode: ScanMode;
  started_at: string;
  completed_at: string;
  status: SessionStatus;
  scan_duration_ms: number;
  files_scanned: number;
  dirs_scanned: number;
  inaccessible_count: number;
  total_bytes: number;
  error_message: string;
}

export interface DirNode {
  result_id: string;
  scan_id: string;
  parent_path: string;
  path: string;
  name: string;
  size_bytes: number;
  own_size_bytes: number;
  file_count: number;
  dir_count: number;
  last_modified: string;
  extensions: Record<string, number>;
  empty_dirs_count: number;
  has_git_marker: boolean;
  is_reparse_point: boolean;
  scan_status: ScanStatus;
  category: string;
  rule_id: string;
  risk_tier: string;
  evidence_score: number;
}

export interface LargeFileEntry {
  file_id: string;
  scan_id: string;
  path: string;
  name: string;
  size_bytes: number;
  extension: string;
  last_modified: string;
}

export interface ExtensionStat {
  extension: string;
  size_bytes: number;
}

export interface ScanProgress {
  scan_id: string;
  current_path: string;
  files_scanned: number;
  dirs_scanned: number;
  bytes_scanned: number;
  inaccessible_count: number;
  elapsed_ms: number;
}

export interface ScanSummary {
  session: ScanSession;
  root_nodes: DirNode[];
  top_folders: DirNode[];
  largest_files: LargeFileEntry[];
  extension_totals: ExtensionStat[];
}

export type RiskTier = 'safe' | 'review' | 'protected';

export interface RuleMatch {
  match_id: string;
  rule_id: string;
  rule_name: string;
  app_name: string;
  category: string;
  risk_tier: RiskTier;
  path: string;
  size_bytes: number;
  file_count: number;
  last_modified: string;
  cleanup_method: string;
  quarantine_supported: boolean;
  requires_elevation: boolean;
  active_process_detected: boolean;
  description: string;
  reason: string;
  regenerable: boolean;
  warnings: string[];
  recommended_procedure: string;
}

export interface AppComponent {
  label: string;
  path: string;
  size_bytes: number;
  kind: 'install' | 'profile' | 'extensions' | 'cache';
  cleanable: boolean;
  risk_tier: string;
}

export interface AppFootprint {
  footprint_id: string;
  scan_id: string;
  app_id: string;
  app_name: string;
  install_path: string;
  total_bytes: number;
  cleanable_bytes: number;
  components: AppComponent[];
}

export interface ModelAsset {
  model_entry_id: string;
  scan_id: string;
  runtime: string;
  model_name: string;
  path: string;
  size_bytes: number;
  partial_hash: string;
  last_accessed: string;
  dependent_apps: string[];
  is_duplicate: boolean;
  duplicate_of: string;
  risk_tier: string;
}

export interface AIInventoryReport {
  assets: ModelAsset[];
  total_bytes: number;
  duplicate_bytes: number;
  duplicate_count: number;
}

export interface ArtifactDir {
  name: string;
  path: string;
  size_bytes: number;
  kind: string;
}

export interface ProjectFinding {
  project_id: string;
  name: string;
  path: string;
  project_type: string;
  has_git: boolean;
  inactive_days: number;
  last_source_edit: string;
  total_artifact_size: number;
  artifacts: ArtifactDir[];
  stale: boolean;
}

export interface DetectionReport {
  generated_at: string;
  scan_id: string;
  rule_matches: RuleMatch[];
  app_footprints: AppFootprint[];
  ai_models: AIInventoryReport;
  projects: ProjectFinding[];
  total_cleanable_bytes: number;
  total_project_artifact_bytes: number;
}

export interface RuleSummary {
  id: string;
  version: string;
  name: string;
  app_name: string;
  category: string;
  risk_tier: RiskTier;
  description: string;
  regenerable: boolean;
  enabled: boolean;
}

export interface EvidenceReport {
  score: number;
  level: 'High' | 'Moderate' | 'Low' | string;
  checks_passed: string[];
  checks_failed: string[];
  disclaimer: string;
}

export interface BlockedItem {
  path: string;
  rule_id: string;
  reason: string;
}

export interface DriveSimulation {
  drive_path: string;
  volume_label: string;
  total_capacity: number;
  before_used: number;
  before_free: number;
  before_used_percent: number;
  after_used: number;
  after_free: number;
  after_used_percent: number;
  recovered_bytes: number;
  added_bytes: number;
}

export interface RiskBreakdown {
  safe_count: number;
  safe_bytes: number;
  review_count: number;
  review_bytes: number;
  protected_count: number;
  protected_bytes: number;
}

export interface ImpactNote {
  action_type: string;
  rule_id: string;
  rule_name: string;
  app_name: string;
  size_bytes: number;
  reversibility: string;
  impact: string;
  evidence_score: number;
}

export interface RelocationAction {
  label: string;
  source_path: string;
  dest_drive: string;
  size_bytes: number;
}

export interface ScenarioParams {
  scenario_label: string;
  min_evidence_score: number;
  match_ids: string[];
  project_ids: string[];
  relocations: RelocationAction[];
}

export interface SimulationResult {
  scenario_label: string;
  drives: DriveSimulation[];
  estimated_recovered_bytes: number;
  shifted_bytes: number;
  approved_count: number;
  blocked_count: number;
  blocked_bytes: number;
  blocked_items: BlockedItem[];
  risk_breakdown: RiskBreakdown;
  impacts: ImpactNote[];
}

export interface QuarantineManifest {
  cleanup_id: string;
  original_path: string;
  stored_path: string;
  size_bytes: number;
  quarantined_at: string;
  expires_at: string;
  is_expired: boolean;
}

export interface QuarantineVaultSummary {
  vault_dir: string;
  items: QuarantineManifest[];
  item_count: number;
  total_bytes: number;
  max_bytes: number;
  expired_count: number;
}

export interface AIRuntimeStatus {
  state: 'stopped' | 'starting' | 'ready' | 'unavailable' | string;
  binary_path: string;
  binary_found: boolean;
  active_model_id: string;
  endpoint: string;
  installed_models_count: number;
  message: string;
}

export interface AIModelSpec {
  id: string;
  name: string;
  family: string;
  file_name: string;
  size_label: string;
  size_bytes: number;
  ram_required_gb: number;
  quantization: string;
  license: string;
  download_url: string;
  sha256: string;
  description: string;
  installed: boolean;
  local_path: string;
}

export interface AIConversation {
  conversation_id: string;
  title: string;
  created_at: string;
  updated_at: string;
}

export interface AIMessage {
  message_id: string;
  conversation_id: string;
  role: 'user' | 'assistant' | string;
  content: string;
  referenced_paths: string[];
  created_at: string;
}

export interface AIAssistantReply {
  conversation_id: string;
  message: AIMessage;
  mode: 'local_llm' | 'deterministic_offline' | string;
  verified_paths: string[];
  ungrounded_paths: string[];
}

export interface UnknownFolderInvestigation {
  path: string;
  probable_purpose: string;
  confidence: 'high' | 'medium' | 'low' | 'insufficient_information' | string;
  investigation_steps: string[];
  safety_note: string;
  mode: string;
}

export interface StorageMemoryEvent {
  event_id: string;
  event_type: string;
  target_path: string;
  category: string;
  app_name: string;
  outcome: string;
  bytes_affected: number;
  notes: string;
  created_at: string;
}

export interface StorageMemorySummary {
  window_days: number;
  total_events: number;
  total_reclaimed_bytes: number;
  total_rejected_count: number;
  top_recurring_apps: { app_name: string; cleanup_count: number; reclaimed_bytes: number }[];
  rejected_targets: { path: string; count: number }[];
  frequent_lock_failures: { path: string; count: number }[];
  recent_events: StorageMemoryEvent[];
}

export interface Snapshot {
  snapshot_id: string;
  drive_id: string;
  scan_id: string;
  total_used_bytes: number;
  total_free_bytes: number;
  is_incomplete: boolean;
  created_at: string;
}

export interface FolderDelta {
  path: string;
  category: string;
  baseline_bytes: number;
  current_bytes: number;
  delta_bytes: number;
  is_new: boolean;
}

export interface SnapshotComparison {
  drive_id: string;
  window: string;
  baseline_snapshot: Snapshot | null;
  current_snapshot: Snapshot | null;
  baseline_incomplete: boolean;
  total_used_delta: number;
  window_days: number;
  top_growing: FolderDelta[];
  top_shrinking: FolderDelta[];
  insight: string;
}

export interface SpaceLeak {
  leak_id: string;
  path: string;
  category: string;
  app_name: string;
  growth_bytes: number;
  growth_rate_per_day: number;
  window_days: number;
  regrowth_count: number;
  suspected_process: string;
  explanation: string;
  detected_at: string;
}

export interface StorageBudget {
  budget_id: string;
  category: string;
  display_name: string;
  limit_bytes: number;
  alert_threshold_pct: number;
  enabled: boolean;
  used_bytes: number;
  used_percent: number;
  status: 'ok' | 'warning' | 'exceeded' | 'disabled' | string;
  updated_at: string;
}

export interface ExhaustionForecast {
  drive_id: string;
  has_sufficient_data: boolean;
  snapshot_count: number;
  span_days: number;
  growth_bytes_per_day: number;
  days_until_full: number;
  uncertainty_days: number;
  estimated_full_date: string;
  message: string;
}

export interface RelocationRecommendation {
  id: string;
  workload: string;
  source_path: string;
  source_drive: string;
  dest_drive: string;
  suggested_dest: string;
  size_bytes: number;
  method: string;
  env_var_name: string;
  performance_note: string;
  command_preview: string;
  rollback_guidance: string;
}

export interface OptimizationWorkflow {
  id: string;
  title: string;
  category: string;
  detected: boolean;
  estimated_bytes: number;
  requires_elevation: boolean;
  reversible: boolean;
  summary: string;
  steps: string[];
  command: string;
  warning: string;
}

export interface TwinNode {
  node_id: string;
  node_type: 'drive' | 'app' | 'cache' | 'project' | 'artifact' | 'ai_model' | 'ai_runtime' | string;
  label: string;
  path: string;
  size_bytes: number;
  metadata: Record<string, string>;
  updated_at: string;
}

export interface TwinEdge {
  edge_id: string;
  source_node_id: string;
  target_node_id: string;
  relation_type: string;
}

export interface TwinGraph {
  nodes: TwinNode[];
  edges: TwinEdge[];
  updated_at: string;
}

export interface PreviewItem {
  match_id: string;
  rule_id: string;
  rule_name: string;
  app_name: string;
  path: string;
  size_bytes: number;
  method: string;
  risk_tier: RiskTier;
  evidence: EvidenceReport;
  locked: boolean;
  warnings: string[];
}

export interface CleanupPreview {
  items: PreviewItem[];
  blocked_items: BlockedItem[];
  total_size_bytes: number;
  approved_count: number;
  blocked_count: number;
  locked_count: number;
}

export interface HistoryRecord {
  cleanup_id: string;
  batch_id: string;
  operation_type: string;
  original_path: string;
  quarantine_path: string;
  target_size: number;
  cleanup_status: string;
  rule_id: string;
  risk_tier: string;
  error_message: string;
  restored_at: string;
  timestamp: string;
  can_restore: boolean;
}

export interface ExecutionReport {
  batch_id: string;
  succeeded_count: number;
  skipped_count: number;
  failed_count: number;
  reclaimed_bytes: number;
  records: HistoryRecord[];
}
