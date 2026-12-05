export namespace aimodels {
	
	export class ModelAsset {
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
	
	    static createFrom(source: any = {}) {
	        return new ModelAsset(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.model_entry_id = source["model_entry_id"];
	        this.scan_id = source["scan_id"];
	        this.runtime = source["runtime"];
	        this.model_name = source["model_name"];
	        this.path = source["path"];
	        this.size_bytes = source["size_bytes"];
	        this.partial_hash = source["partial_hash"];
	        this.last_accessed = source["last_accessed"];
	        this.dependent_apps = source["dependent_apps"];
	        this.is_duplicate = source["is_duplicate"];
	        this.duplicate_of = source["duplicate_of"];
	        this.risk_tier = source["risk_tier"];
	    }
	}
	export class InventoryReport {
	    assets: ModelAsset[];
	    total_bytes: number;
	    duplicate_bytes: number;
	    duplicate_count: number;
	
	    static createFrom(source: any = {}) {
	        return new InventoryReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.assets = this.convertValues(source["assets"], ModelAsset);
	        this.total_bytes = source["total_bytes"];
	        this.duplicate_bytes = source["duplicate_bytes"];
	        this.duplicate_count = source["duplicate_count"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace analyzer {
	
	export class DetectionReport {
	    generated_at: string;
	    scan_id: string;
	    rule_matches: rules.RuleMatch[];
	    rule_conflicts: rules.RuleConflict[];
	    app_footprints: footprints.AppFootprint[];
	    ai_models: aimodels.InventoryReport;
	    projects: projects.ProjectFinding[];
	    total_cleanable_bytes: number;
	    total_project_artifact_bytes: number;
	
	    static createFrom(source: any = {}) {
	        return new DetectionReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.generated_at = source["generated_at"];
	        this.scan_id = source["scan_id"];
	        this.rule_matches = this.convertValues(source["rule_matches"], rules.RuleMatch);
	        this.rule_conflicts = this.convertValues(source["rule_conflicts"], rules.RuleConflict);
	        this.app_footprints = this.convertValues(source["app_footprints"], footprints.AppFootprint);
	        this.ai_models = this.convertValues(source["ai_models"], aimodels.InventoryReport);
	        this.projects = this.convertValues(source["projects"], projects.ProjectFinding);
	        this.total_cleanable_bytes = source["total_cleanable_bytes"];
	        this.total_project_artifact_bytes = source["total_project_artifact_bytes"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RuleSummary {
	    id: string;
	    version: string;
	    name: string;
	    app_name: string;
	    category: string;
	    risk_tier: string;
	    description: string;
	    regenerable: boolean;
	    enabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new RuleSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.version = source["version"];
	        this.name = source["name"];
	        this.app_name = source["app_name"];
	        this.category = source["category"];
	        this.risk_tier = source["risk_tier"];
	        this.description = source["description"];
	        this.regenerable = source["regenerable"];
	        this.enabled = source["enabled"];
	    }
	}

}

export namespace app {
	
	export class AppInfo {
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
	
	    static createFrom(source: any = {}) {
	        return new AppInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.version = source["version"];
	        this.phase = source["phase"];
	        this.os = source["os"];
	        this.arch = source["arch"];
	        this.app_data_dir = source["app_data_dir"];
	        this.config_path = source["config_path"];
	        this.db_path = source["db_path"];
	        this.log_path = source["log_path"];
	        this.db_healthy = source["db_healthy"];
	    }
	}

}

export namespace config {
	
	export class Config {
	    theme: string;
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
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.theme = source["theme"];
	        this.launch_on_startup = source["launch_on_startup"];
	        this.scan_exclusions = source["scan_exclusions"];
	        this.protected_paths = source["protected_paths"];
	        this.confirm_tier1_cleanup = source["confirm_tier1_cleanup"];
	        this.ai_enabled = source["ai_enabled"];
	        this.selected_model_id = source["selected_model_id"];
	        this.quarantine_retention_days = source["quarantine_retention_days"];
	        this.quarantine_max_gb = source["quarantine_max_gb"];
	        this.leak_monitor_enabled = source["leak_monitor_enabled"];
	        this.memory_retention_enabled = source["memory_retention_enabled"];
	        this.scan_concurrency = source["scan_concurrency"];
	        this.rule_auto_update = source["rule_auto_update"];
	    }
	}

}

export namespace discovery {
	
	export class StorageOverview {
	    drives: platform.DriveInfo[];
	    total_capacity: number;
	    total_used: number;
	    total_available: number;
	    used_percent: number;
	    fixed_drive_count: number;
	    removable_count: number;
	
	    static createFrom(source: any = {}) {
	        return new StorageOverview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.drives = this.convertValues(source["drives"], platform.DriveInfo);
	        this.total_capacity = source["total_capacity"];
	        this.total_used = source["total_used"];
	        this.total_available = source["total_available"];
	        this.used_percent = source["used_percent"];
	        this.fixed_drive_count = source["fixed_drive_count"];
	        this.removable_count = source["removable_count"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace footprints {
	
	export class AppComponent {
	    label: string;
	    path: string;
	    size_bytes: number;
	    kind: string;
	    cleanable: boolean;
	    risk_tier: string;
	
	    static createFrom(source: any = {}) {
	        return new AppComponent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.path = source["path"];
	        this.size_bytes = source["size_bytes"];
	        this.kind = source["kind"];
	        this.cleanable = source["cleanable"];
	        this.risk_tier = source["risk_tier"];
	    }
	}
	export class AppFootprint {
	    footprint_id: string;
	    scan_id: string;
	    app_id: string;
	    app_name: string;
	    install_path: string;
	    total_bytes: number;
	    cleanable_bytes: number;
	    components: AppComponent[];
	
	    static createFrom(source: any = {}) {
	        return new AppFootprint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.footprint_id = source["footprint_id"];
	        this.scan_id = source["scan_id"];
	        this.app_id = source["app_id"];
	        this.app_name = source["app_name"];
	        this.install_path = source["install_path"];
	        this.total_bytes = source["total_bytes"];
	        this.cleanable_bytes = source["cleanable_bytes"];
	        this.components = this.convertValues(source["components"], AppComponent);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace platform {
	
	export class DriveInfo {
	    drive_id: string;
	    drive_path: string;
	    volume_label: string;
	    total_capacity: number;
	    available_capacity: number;
	    used_bytes: number;
	    used_percent: number;
	    filesystem_type: string;
	    drive_type: string;
	    is_system_drive: boolean;
	    updated_at: string;
	
	    static createFrom(source: any = {}) {
	        return new DriveInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.drive_id = source["drive_id"];
	        this.drive_path = source["drive_path"];
	        this.volume_label = source["volume_label"];
	        this.total_capacity = source["total_capacity"];
	        this.available_capacity = source["available_capacity"];
	        this.used_bytes = source["used_bytes"];
	        this.used_percent = source["used_percent"];
	        this.filesystem_type = source["filesystem_type"];
	        this.drive_type = source["drive_type"];
	        this.is_system_drive = source["is_system_drive"];
	        this.updated_at = source["updated_at"];
	    }
	}
	export class UserDirectories {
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
	
	    static createFrom(source: any = {}) {
	        return new UserDirectories(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.user_profile = source["user_profile"];
	        this.local_app_data = source["local_app_data"];
	        this.app_data = source["app_data"];
	        this.program_data = source["program_data"];
	        this.temp = source["temp"];
	        this.tmp = source["tmp"];
	        this.downloads = source["downloads"];
	        this.documents = source["documents"];
	        this.desktop = source["desktop"];
	        this.pictures = source["pictures"];
	        this.videos = source["videos"];
	        this.system_drive = source["system_drive"];
	        this.windows_dir = source["windows_dir"];
	    }
	}

}

export namespace projects {
	
	export class ArtifactDir {
	    name: string;
	    path: string;
	    size_bytes: number;
	    kind: string;
	
	    static createFrom(source: any = {}) {
	        return new ArtifactDir(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.size_bytes = source["size_bytes"];
	        this.kind = source["kind"];
	    }
	}
	export class ProjectFinding {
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
	
	    static createFrom(source: any = {}) {
	        return new ProjectFinding(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.project_id = source["project_id"];
	        this.name = source["name"];
	        this.path = source["path"];
	        this.project_type = source["project_type"];
	        this.has_git = source["has_git"];
	        this.inactive_days = source["inactive_days"];
	        this.last_source_edit = source["last_source_edit"];
	        this.total_artifact_size = source["total_artifact_size"];
	        this.artifacts = this.convertValues(source["artifacts"], ArtifactDir);
	        this.stale = source["stale"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace rules {
	
	export class RuleConflict {
	    path: string;
	    winning_rule: string;
	    skipped_rule: string;
	    reason: string;
	
	    static createFrom(source: any = {}) {
	        return new RuleConflict(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.winning_rule = source["winning_rule"];
	        this.skipped_rule = source["skipped_rule"];
	        this.reason = source["reason"];
	    }
	}
	export class RuleMatch {
	    match_id: string;
	    rule_id: string;
	    rule_name: string;
	    app_name: string;
	    category: string;
	    risk_tier: string;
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
	
	    static createFrom(source: any = {}) {
	        return new RuleMatch(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.match_id = source["match_id"];
	        this.rule_id = source["rule_id"];
	        this.rule_name = source["rule_name"];
	        this.app_name = source["app_name"];
	        this.category = source["category"];
	        this.risk_tier = source["risk_tier"];
	        this.path = source["path"];
	        this.size_bytes = source["size_bytes"];
	        this.file_count = source["file_count"];
	        this.last_modified = source["last_modified"];
	        this.cleanup_method = source["cleanup_method"];
	        this.quarantine_supported = source["quarantine_supported"];
	        this.requires_elevation = source["requires_elevation"];
	        this.active_process_detected = source["active_process_detected"];
	        this.description = source["description"];
	        this.reason = source["reason"];
	        this.regenerable = source["regenerable"];
	        this.warnings = source["warnings"];
	        this.recommended_procedure = source["recommended_procedure"];
	    }
	}

}

export namespace scanner {
	
	export class DirNode {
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
	    scan_status: string;
	    category: string;
	    rule_id: string;
	    risk_tier: string;
	    evidence_score: number;
	
	    static createFrom(source: any = {}) {
	        return new DirNode(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.result_id = source["result_id"];
	        this.scan_id = source["scan_id"];
	        this.parent_path = source["parent_path"];
	        this.path = source["path"];
	        this.name = source["name"];
	        this.size_bytes = source["size_bytes"];
	        this.own_size_bytes = source["own_size_bytes"];
	        this.file_count = source["file_count"];
	        this.dir_count = source["dir_count"];
	        this.last_modified = source["last_modified"];
	        this.extensions = source["extensions"];
	        this.empty_dirs_count = source["empty_dirs_count"];
	        this.has_git_marker = source["has_git_marker"];
	        this.is_reparse_point = source["is_reparse_point"];
	        this.scan_status = source["scan_status"];
	        this.category = source["category"];
	        this.rule_id = source["rule_id"];
	        this.risk_tier = source["risk_tier"];
	        this.evidence_score = source["evidence_score"];
	    }
	}
	export class ExtensionStat {
	    extension: string;
	    size_bytes: number;
	
	    static createFrom(source: any = {}) {
	        return new ExtensionStat(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.extension = source["extension"];
	        this.size_bytes = source["size_bytes"];
	    }
	}
	export class LargeFileEntry {
	    file_id: string;
	    scan_id: string;
	    path: string;
	    name: string;
	    size_bytes: number;
	    extension: string;
	    last_modified: string;
	
	    static createFrom(source: any = {}) {
	        return new LargeFileEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.file_id = source["file_id"];
	        this.scan_id = source["scan_id"];
	        this.path = source["path"];
	        this.name = source["name"];
	        this.size_bytes = source["size_bytes"];
	        this.extension = source["extension"];
	        this.last_modified = source["last_modified"];
	    }
	}
	export class ScanSession {
	    scan_id: string;
	    drive_path: string;
	    scan_mode: string;
	    started_at: string;
	    completed_at: string;
	    status: string;
	    scan_duration_ms: number;
	    files_scanned: number;
	    dirs_scanned: number;
	    inaccessible_count: number;
	    total_bytes: number;
	    error_message: string;
	
	    static createFrom(source: any = {}) {
	        return new ScanSession(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.scan_id = source["scan_id"];
	        this.drive_path = source["drive_path"];
	        this.scan_mode = source["scan_mode"];
	        this.started_at = source["started_at"];
	        this.completed_at = source["completed_at"];
	        this.status = source["status"];
	        this.scan_duration_ms = source["scan_duration_ms"];
	        this.files_scanned = source["files_scanned"];
	        this.dirs_scanned = source["dirs_scanned"];
	        this.inaccessible_count = source["inaccessible_count"];
	        this.total_bytes = source["total_bytes"];
	        this.error_message = source["error_message"];
	    }
	}
	export class ScanSummary {
	    session: ScanSession;
	    root_nodes: DirNode[];
	    top_folders: DirNode[];
	    largest_files: LargeFileEntry[];
	    extension_totals: ExtensionStat[];
	
	    static createFrom(source: any = {}) {
	        return new ScanSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.session = this.convertValues(source["session"], ScanSession);
	        this.root_nodes = this.convertValues(source["root_nodes"], DirNode);
	        this.top_folders = this.convertValues(source["top_folders"], DirNode);
	        this.largest_files = this.convertValues(source["largest_files"], LargeFileEntry);
	        this.extension_totals = this.convertValues(source["extension_totals"], ExtensionStat);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

