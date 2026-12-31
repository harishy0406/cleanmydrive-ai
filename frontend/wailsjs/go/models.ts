export namespace ai {
	
	export class Message {
	    message_id: string;
	    conversation_id: string;
	    role: string;
	    content: string;
	    referenced_paths: string[];
	    created_at: string;
	
	    static createFrom(source: any = {}) {
	        return new Message(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.message_id = source["message_id"];
	        this.conversation_id = source["conversation_id"];
	        this.role = source["role"];
	        this.content = source["content"];
	        this.referenced_paths = source["referenced_paths"];
	        this.created_at = source["created_at"];
	    }
	}
	export class AssistantReply {
	    conversation_id: string;
	    message: Message;
	    mode: string;
	    verified_paths: string[];
	    ungrounded_paths: string[];
	
	    static createFrom(source: any = {}) {
	        return new AssistantReply(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.conversation_id = source["conversation_id"];
	        this.message = this.convertValues(source["message"], Message);
	        this.mode = source["mode"];
	        this.verified_paths = source["verified_paths"];
	        this.ungrounded_paths = source["ungrounded_paths"];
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
	export class Conversation {
	    conversation_id: string;
	    title: string;
	    created_at: string;
	    updated_at: string;
	
	    static createFrom(source: any = {}) {
	        return new Conversation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.conversation_id = source["conversation_id"];
	        this.title = source["title"];
	        this.created_at = source["created_at"];
	        this.updated_at = source["updated_at"];
	    }
	}
	
	export class ModelSpec {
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
	
	    static createFrom(source: any = {}) {
	        return new ModelSpec(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.family = source["family"];
	        this.file_name = source["file_name"];
	        this.size_label = source["size_label"];
	        this.size_bytes = source["size_bytes"];
	        this.ram_required_gb = source["ram_required_gb"];
	        this.quantization = source["quantization"];
	        this.license = source["license"];
	        this.download_url = source["download_url"];
	        this.sha256 = source["sha256"];
	        this.description = source["description"];
	        this.installed = source["installed"];
	        this.local_path = source["local_path"];
	    }
	}
	export class RuntimeStatus {
	    state: string;
	    binary_path: string;
	    binary_found: boolean;
	    active_model_id: string;
	    endpoint: string;
	    installed_models_count: number;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new RuntimeStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.state = source["state"];
	        this.binary_path = source["binary_path"];
	        this.binary_found = source["binary_found"];
	        this.active_model_id = source["active_model_id"];
	        this.endpoint = source["endpoint"];
	        this.installed_models_count = source["installed_models_count"];
	        this.message = source["message"];
	    }
	}
	export class UnknownFolderInvestigation {
	    path: string;
	    probable_purpose: string;
	    confidence: string;
	    investigation_steps: string[];
	    safety_note: string;
	    mode: string;
	
	    static createFrom(source: any = {}) {
	        return new UnknownFolderInvestigation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.probable_purpose = source["probable_purpose"];
	        this.confidence = source["confidence"];
	        this.investigation_steps = source["investigation_steps"];
	        this.safety_note = source["safety_note"];
	        this.mode = source["mode"];
	    }
	}

}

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
	export class ScenarioParams {
	    scenario_label: string;
	    min_evidence_score: number;
	    match_ids: string[];
	    project_ids: string[];
	    relocations: simulator.RelocationAction[];
	
	    static createFrom(source: any = {}) {
	        return new ScenarioParams(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.scenario_label = source["scenario_label"];
	        this.min_evidence_score = source["min_evidence_score"];
	        this.match_ids = source["match_ids"];
	        this.project_ids = source["project_ids"];
	        this.relocations = this.convertValues(source["relocations"], simulator.RelocationAction);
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

export namespace budgets {
	
	export class Budget {
	    budget_id: string;
	    category: string;
	    display_name: string;
	    limit_bytes: number;
	    alert_threshold_pct: number;
	    enabled: boolean;
	    used_bytes: number;
	    used_percent: number;
	    status: string;
	    updated_at: string;
	
	    static createFrom(source: any = {}) {
	        return new Budget(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.budget_id = source["budget_id"];
	        this.category = source["category"];
	        this.display_name = source["display_name"];
	        this.limit_bytes = source["limit_bytes"];
	        this.alert_threshold_pct = source["alert_threshold_pct"];
	        this.enabled = source["enabled"];
	        this.used_bytes = source["used_bytes"];
	        this.used_percent = source["used_percent"];
	        this.status = source["status"];
	        this.updated_at = source["updated_at"];
	    }
	}
	export class ExhaustionForecast {
	    drive_id: string;
	    has_sufficient_data: boolean;
	    snapshot_count: number;
	    span_days: number;
	    growth_bytes_per_day: number;
	    days_until_full: number;
	    uncertainty_days: number;
	    estimated_full_date: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new ExhaustionForecast(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.drive_id = source["drive_id"];
	        this.has_sufficient_data = source["has_sufficient_data"];
	        this.snapshot_count = source["snapshot_count"];
	        this.span_days = source["span_days"];
	        this.growth_bytes_per_day = source["growth_bytes_per_day"];
	        this.days_until_full = source["days_until_full"];
	        this.uncertainty_days = source["uncertainty_days"];
	        this.estimated_full_date = source["estimated_full_date"];
	        this.message = source["message"];
	    }
	}

}

export namespace cleanup {
	
	export class PreviewItem {
	    match_id: string;
	    rule_id: string;
	    rule_name: string;
	    app_name: string;
	    path: string;
	    size_bytes: number;
	    method: string;
	    risk_tier: string;
	    evidence: safety.EvidenceReport;
	    locked: boolean;
	    warnings: string[];
	
	    static createFrom(source: any = {}) {
	        return new PreviewItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.match_id = source["match_id"];
	        this.rule_id = source["rule_id"];
	        this.rule_name = source["rule_name"];
	        this.app_name = source["app_name"];
	        this.path = source["path"];
	        this.size_bytes = source["size_bytes"];
	        this.method = source["method"];
	        this.risk_tier = source["risk_tier"];
	        this.evidence = this.convertValues(source["evidence"], safety.EvidenceReport);
	        this.locked = source["locked"];
	        this.warnings = source["warnings"];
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
	export class CleanupPreview {
	    items: PreviewItem[];
	    blocked_items: safety.BlockedItem[];
	    total_size_bytes: number;
	    approved_count: number;
	    blocked_count: number;
	    locked_count: number;
	
	    static createFrom(source: any = {}) {
	        return new CleanupPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], PreviewItem);
	        this.blocked_items = this.convertValues(source["blocked_items"], safety.BlockedItem);
	        this.total_size_bytes = source["total_size_bytes"];
	        this.approved_count = source["approved_count"];
	        this.blocked_count = source["blocked_count"];
	        this.locked_count = source["locked_count"];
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
	export class HistoryRecord {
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
	
	    static createFrom(source: any = {}) {
	        return new HistoryRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cleanup_id = source["cleanup_id"];
	        this.batch_id = source["batch_id"];
	        this.operation_type = source["operation_type"];
	        this.original_path = source["original_path"];
	        this.quarantine_path = source["quarantine_path"];
	        this.target_size = source["target_size"];
	        this.cleanup_status = source["cleanup_status"];
	        this.rule_id = source["rule_id"];
	        this.risk_tier = source["risk_tier"];
	        this.error_message = source["error_message"];
	        this.restored_at = source["restored_at"];
	        this.timestamp = source["timestamp"];
	        this.can_restore = source["can_restore"];
	    }
	}
	export class ExecutionReport {
	    batch_id: string;
	    succeeded_count: number;
	    skipped_count: number;
	    failed_count: number;
	    reclaimed_bytes: number;
	    records: HistoryRecord[];
	
	    static createFrom(source: any = {}) {
	        return new ExecutionReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.batch_id = source["batch_id"];
	        this.succeeded_count = source["succeeded_count"];
	        this.skipped_count = source["skipped_count"];
	        this.failed_count = source["failed_count"];
	        this.reclaimed_bytes = source["reclaimed_bytes"];
	        this.records = this.convertValues(source["records"], HistoryRecord);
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

export namespace leaks {
	
	export class SpaceLeak {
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
	
	    static createFrom(source: any = {}) {
	        return new SpaceLeak(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.leak_id = source["leak_id"];
	        this.path = source["path"];
	        this.category = source["category"];
	        this.app_name = source["app_name"];
	        this.growth_bytes = source["growth_bytes"];
	        this.growth_rate_per_day = source["growth_rate_per_day"];
	        this.window_days = source["window_days"];
	        this.regrowth_count = source["regrowth_count"];
	        this.suspected_process = source["suspected_process"];
	        this.explanation = source["explanation"];
	        this.detected_at = source["detected_at"];
	    }
	}

}

export namespace memory {
	
	export class AppMemoryStat {
	    app_name: string;
	    cleanup_count: number;
	    reclaimed_bytes: number;
	
	    static createFrom(source: any = {}) {
	        return new AppMemoryStat(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.app_name = source["app_name"];
	        this.cleanup_count = source["cleanup_count"];
	        this.reclaimed_bytes = source["reclaimed_bytes"];
	    }
	}
	export class Event {
	    event_id: string;
	    event_type: string;
	    target_path: string;
	    category: string;
	    app_name: string;
	    outcome: string;
	    bytes_affected: number;
	    notes: string;
	    created_at: string;
	
	    static createFrom(source: any = {}) {
	        return new Event(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.event_id = source["event_id"];
	        this.event_type = source["event_type"];
	        this.target_path = source["target_path"];
	        this.category = source["category"];
	        this.app_name = source["app_name"];
	        this.outcome = source["outcome"];
	        this.bytes_affected = source["bytes_affected"];
	        this.notes = source["notes"];
	        this.created_at = source["created_at"];
	    }
	}
	export class PathCount {
	    path: string;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new PathCount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.count = source["count"];
	    }
	}
	export class Summary {
	    window_days: number;
	    total_events: number;
	    total_reclaimed_bytes: number;
	    total_rejected_count: number;
	    top_recurring_apps: AppMemoryStat[];
	    rejected_targets: PathCount[];
	    frequent_lock_failures: PathCount[];
	    recent_events: Event[];
	
	    static createFrom(source: any = {}) {
	        return new Summary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.window_days = source["window_days"];
	        this.total_events = source["total_events"];
	        this.total_reclaimed_bytes = source["total_reclaimed_bytes"];
	        this.total_rejected_count = source["total_rejected_count"];
	        this.top_recurring_apps = this.convertValues(source["top_recurring_apps"], AppMemoryStat);
	        this.rejected_targets = this.convertValues(source["rejected_targets"], PathCount);
	        this.frequent_lock_failures = this.convertValues(source["frequent_lock_failures"], PathCount);
	        this.recent_events = this.convertValues(source["recent_events"], Event);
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

export namespace optimizer {
	
	export class Workflow {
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
	
	    static createFrom(source: any = {}) {
	        return new Workflow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.category = source["category"];
	        this.detected = source["detected"];
	        this.estimated_bytes = source["estimated_bytes"];
	        this.requires_elevation = source["requires_elevation"];
	        this.reversible = source["reversible"];
	        this.summary = source["summary"];
	        this.steps = source["steps"];
	        this.command = source["command"];
	        this.warning = source["warning"];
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

export namespace quarantine {
	
	export class Manifest {
	    cleanup_id: string;
	    original_path: string;
	    stored_path: string;
	    size_bytes: number;
	    quarantined_at: string;
	    expires_at: string;
	    is_expired: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Manifest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cleanup_id = source["cleanup_id"];
	        this.original_path = source["original_path"];
	        this.stored_path = source["stored_path"];
	        this.size_bytes = source["size_bytes"];
	        this.quarantined_at = source["quarantined_at"];
	        this.expires_at = source["expires_at"];
	        this.is_expired = source["is_expired"];
	    }
	}
	export class VaultSummary {
	    vault_dir: string;
	    items: Manifest[];
	    item_count: number;
	    total_bytes: number;
	    max_bytes: number;
	    expired_count: number;
	
	    static createFrom(source: any = {}) {
	        return new VaultSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.vault_dir = source["vault_dir"];
	        this.items = this.convertValues(source["items"], Manifest);
	        this.item_count = source["item_count"];
	        this.total_bytes = source["total_bytes"];
	        this.max_bytes = source["max_bytes"];
	        this.expired_count = source["expired_count"];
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

export namespace relocator {
	
	export class Recommendation {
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
	
	    static createFrom(source: any = {}) {
	        return new Recommendation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.workload = source["workload"];
	        this.source_path = source["source_path"];
	        this.source_drive = source["source_drive"];
	        this.dest_drive = source["dest_drive"];
	        this.suggested_dest = source["suggested_dest"];
	        this.size_bytes = source["size_bytes"];
	        this.method = source["method"];
	        this.env_var_name = source["env_var_name"];
	        this.performance_note = source["performance_note"];
	        this.command_preview = source["command_preview"];
	        this.rollback_guidance = source["rollback_guidance"];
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

export namespace safety {
	
	export class BlockedItem {
	    path: string;
	    rule_id: string;
	    reason: string;
	
	    static createFrom(source: any = {}) {
	        return new BlockedItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.rule_id = source["rule_id"];
	        this.reason = source["reason"];
	    }
	}
	export class EvidenceReport {
	    score: number;
	    level: string;
	    checks_passed: string[];
	    checks_failed: string[];
	    disclaimer: string;
	
	    static createFrom(source: any = {}) {
	        return new EvidenceReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.score = source["score"];
	        this.level = source["level"];
	        this.checks_passed = source["checks_passed"];
	        this.checks_failed = source["checks_failed"];
	        this.disclaimer = source["disclaimer"];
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

export namespace simulator {
	
	export class DriveSimulation {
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
	
	    static createFrom(source: any = {}) {
	        return new DriveSimulation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.drive_path = source["drive_path"];
	        this.volume_label = source["volume_label"];
	        this.total_capacity = source["total_capacity"];
	        this.before_used = source["before_used"];
	        this.before_free = source["before_free"];
	        this.before_used_percent = source["before_used_percent"];
	        this.after_used = source["after_used"];
	        this.after_free = source["after_free"];
	        this.after_used_percent = source["after_used_percent"];
	        this.recovered_bytes = source["recovered_bytes"];
	        this.added_bytes = source["added_bytes"];
	    }
	}
	export class ImpactNote {
	    action_type: string;
	    rule_id: string;
	    rule_name: string;
	    app_name: string;
	    size_bytes: number;
	    reversibility: string;
	    impact: string;
	    evidence_score: number;
	
	    static createFrom(source: any = {}) {
	        return new ImpactNote(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.action_type = source["action_type"];
	        this.rule_id = source["rule_id"];
	        this.rule_name = source["rule_name"];
	        this.app_name = source["app_name"];
	        this.size_bytes = source["size_bytes"];
	        this.reversibility = source["reversibility"];
	        this.impact = source["impact"];
	        this.evidence_score = source["evidence_score"];
	    }
	}
	export class RelocationAction {
	    label: string;
	    source_path: string;
	    dest_drive: string;
	    size_bytes: number;
	
	    static createFrom(source: any = {}) {
	        return new RelocationAction(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.source_path = source["source_path"];
	        this.dest_drive = source["dest_drive"];
	        this.size_bytes = source["size_bytes"];
	    }
	}
	export class RiskBreakdown {
	    safe_count: number;
	    safe_bytes: number;
	    review_count: number;
	    review_bytes: number;
	    protected_count: number;
	    protected_bytes: number;
	
	    static createFrom(source: any = {}) {
	        return new RiskBreakdown(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.safe_count = source["safe_count"];
	        this.safe_bytes = source["safe_bytes"];
	        this.review_count = source["review_count"];
	        this.review_bytes = source["review_bytes"];
	        this.protected_count = source["protected_count"];
	        this.protected_bytes = source["protected_bytes"];
	    }
	}
	export class SimulationResult {
	    scenario_label: string;
	    drives: DriveSimulation[];
	    estimated_recovered_bytes: number;
	    shifted_bytes: number;
	    approved_count: number;
	    blocked_count: number;
	    blocked_bytes: number;
	    blocked_items: safety.BlockedItem[];
	    risk_breakdown: RiskBreakdown;
	    impacts: ImpactNote[];
	
	    static createFrom(source: any = {}) {
	        return new SimulationResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.scenario_label = source["scenario_label"];
	        this.drives = this.convertValues(source["drives"], DriveSimulation);
	        this.estimated_recovered_bytes = source["estimated_recovered_bytes"];
	        this.shifted_bytes = source["shifted_bytes"];
	        this.approved_count = source["approved_count"];
	        this.blocked_count = source["blocked_count"];
	        this.blocked_bytes = source["blocked_bytes"];
	        this.blocked_items = this.convertValues(source["blocked_items"], safety.BlockedItem);
	        this.risk_breakdown = this.convertValues(source["risk_breakdown"], RiskBreakdown);
	        this.impacts = this.convertValues(source["impacts"], ImpactNote);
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

export namespace snapshots {
	
	export class FolderDelta {
	    path: string;
	    category: string;
	    baseline_bytes: number;
	    current_bytes: number;
	    delta_bytes: number;
	    is_new: boolean;
	
	    static createFrom(source: any = {}) {
	        return new FolderDelta(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.category = source["category"];
	        this.baseline_bytes = source["baseline_bytes"];
	        this.current_bytes = source["current_bytes"];
	        this.delta_bytes = source["delta_bytes"];
	        this.is_new = source["is_new"];
	    }
	}
	export class Snapshot {
	    snapshot_id: string;
	    drive_id: string;
	    scan_id: string;
	    total_used_bytes: number;
	    total_free_bytes: number;
	    is_incomplete: boolean;
	    created_at: string;
	
	    static createFrom(source: any = {}) {
	        return new Snapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.snapshot_id = source["snapshot_id"];
	        this.drive_id = source["drive_id"];
	        this.scan_id = source["scan_id"];
	        this.total_used_bytes = source["total_used_bytes"];
	        this.total_free_bytes = source["total_free_bytes"];
	        this.is_incomplete = source["is_incomplete"];
	        this.created_at = source["created_at"];
	    }
	}
	export class Comparison {
	    drive_id: string;
	    window: string;
	    baseline_snapshot?: Snapshot;
	    current_snapshot?: Snapshot;
	    baseline_incomplete: boolean;
	    total_used_delta: number;
	    window_days: number;
	    top_growing: FolderDelta[];
	    top_shrinking: FolderDelta[];
	    insight: string;
	
	    static createFrom(source: any = {}) {
	        return new Comparison(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.drive_id = source["drive_id"];
	        this.window = source["window"];
	        this.baseline_snapshot = this.convertValues(source["baseline_snapshot"], Snapshot);
	        this.current_snapshot = this.convertValues(source["current_snapshot"], Snapshot);
	        this.baseline_incomplete = source["baseline_incomplete"];
	        this.total_used_delta = source["total_used_delta"];
	        this.window_days = source["window_days"];
	        this.top_growing = this.convertValues(source["top_growing"], FolderDelta);
	        this.top_shrinking = this.convertValues(source["top_shrinking"], FolderDelta);
	        this.insight = source["insight"];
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

export namespace twin {
	
	export class TwinEdge {
	    edge_id: string;
	    source_node_id: string;
	    target_node_id: string;
	    relation_type: string;
	
	    static createFrom(source: any = {}) {
	        return new TwinEdge(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.edge_id = source["edge_id"];
	        this.source_node_id = source["source_node_id"];
	        this.target_node_id = source["target_node_id"];
	        this.relation_type = source["relation_type"];
	    }
	}
	export class TwinNode {
	    node_id: string;
	    node_type: string;
	    label: string;
	    path: string;
	    size_bytes: number;
	    metadata: Record<string, string>;
	    updated_at: string;
	
	    static createFrom(source: any = {}) {
	        return new TwinNode(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.node_id = source["node_id"];
	        this.node_type = source["node_type"];
	        this.label = source["label"];
	        this.path = source["path"];
	        this.size_bytes = source["size_bytes"];
	        this.metadata = source["metadata"];
	        this.updated_at = source["updated_at"];
	    }
	}
	export class TwinGraph {
	    nodes: TwinNode[];
	    edges: TwinEdge[];
	    updated_at: string;
	
	    static createFrom(source: any = {}) {
	        return new TwinGraph(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.nodes = this.convertValues(source["nodes"], TwinNode);
	        this.edges = this.convertValues(source["edges"], TwinEdge);
	        this.updated_at = source["updated_at"];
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

