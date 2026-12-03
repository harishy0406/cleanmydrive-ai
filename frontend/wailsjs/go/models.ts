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

