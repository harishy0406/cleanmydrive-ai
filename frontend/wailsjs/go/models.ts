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

