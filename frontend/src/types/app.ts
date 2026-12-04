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
