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
