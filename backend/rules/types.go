package rules

// Category groups detection rules by domain.
type Category string

const (
	CategoryWindows   Category = "windows"
	CategoryBrowser   Category = "browser"
	CategoryGaming    Category = "gaming"
	CategoryCreator   Category = "creator"
	CategoryDeveloper Category = "developer"
	CategoryAIML      Category = "ai_ml"
)

// RiskTier defines the safety classification for a rule match.
type RiskTier string

const (
	RiskSafe      RiskTier = "safe"
	RiskReview    RiskTier = "review"
	RiskProtected RiskTier = "protected"
)

// CleanupMethod defines how a matched target should be handled.
type CleanupMethod string

const (
	MethodRecycleBin  CleanupMethod = "recycle_bin"
	MethodQuarantine  CleanupMethod = "quarantine"
	MethodPermanent   CleanupMethod = "permanent"
	MethodSpecialized CleanupMethod = "specialized"
)

// PathDiscovery describes how a rule locates its base directory without hardcoded paths.
type PathDiscovery struct {
	Method       string `yaml:"method" json:"method"` // environment | known_folder | glob
	Variable     string `yaml:"variable" json:"variable"`
	RelativePath string `yaml:"relative_path" json:"relative_path"`
}

// Conditions constrain when a matched directory is eligible for recommendation.
type Conditions struct {
	ApplicationExists     string   `yaml:"application_exists" json:"application_exists"`
	ProcessNames          []string `yaml:"process_names" json:"process_names"`
	TargetIsDirectory     bool     `yaml:"target_is_directory" json:"target_is_directory"`
	ExcludeActiveProfiles bool     `yaml:"exclude_active_profiles" json:"exclude_active_profiles"`
	MinAgeDays            int      `yaml:"min_age_days" json:"min_age_days"`
	MinSizeBytes          int64    `yaml:"min_size_bytes" json:"min_size_bytes"`
}

// CleanupSpec defines the allowed cleanup strategy for a rule.
type CleanupSpec struct {
	Method              CleanupMethod `yaml:"method" json:"method"`
	QuarantineSupported bool          `yaml:"quarantine_supported" json:"quarantine_supported"`
	SpecializedActionID string        `yaml:"specialized_action_id" json:"specialized_action_id"`
	RequiresElevation   bool          `yaml:"requires_elevation" json:"requires_elevation"`
}

// Rule represents a single declarative bloat-detection rule loaded from YAML/JSON.
type Rule struct {
	ID                   string        `yaml:"id" json:"id"`
	Version              string        `yaml:"version" json:"version"`
	Name                 string        `yaml:"name" json:"name"`
	AppName              string        `yaml:"app_name" json:"app_name"`
	Category             Category      `yaml:"category" json:"category"`
	RiskTier             RiskTier      `yaml:"risk_tier" json:"risk_tier"`
	OSTargets            []string      `yaml:"os_targets" json:"os_targets"`
	PathDiscovery        PathDiscovery `yaml:"path_discovery" json:"path_discovery"`
	TargetPatterns       []string      `yaml:"target_patterns" json:"target_patterns"`
	ExcludePatterns      []string      `yaml:"exclude_patterns" json:"exclude_patterns"`
	Conditions           Conditions    `yaml:"conditions" json:"conditions"`
	Cleanup              CleanupSpec   `yaml:"cleanup" json:"cleanup"`
	Description          string        `yaml:"description" json:"description"`
	Reason               string        `yaml:"reason" json:"reason"`
	Regenerable          bool          `yaml:"regenerable" json:"regenerable"`
	Warnings             []string      `yaml:"warnings" json:"warnings"`
	RecommendedProcedure string        `yaml:"recommended_procedure" json:"recommended_procedure"`
	Enabled              bool          `yaml:"enabled" json:"enabled"`
}

// RuleMatch represents a concrete filesystem path matched by a validated rule.
type RuleMatch struct {
	MatchID               string        `json:"match_id"`
	RuleID                string        `json:"rule_id"`
	RuleName              string        `json:"rule_name"`
	AppName               string        `json:"app_name"`
	Category              Category      `json:"category"`
	RiskTier              RiskTier      `json:"risk_tier"`
	Path                  string        `json:"path"`
	SizeBytes             int64         `json:"size_bytes"`
	FileCount             int64         `json:"file_count"`
	LastModified          string        `json:"last_modified"`
	CleanupMethod         CleanupMethod `json:"cleanup_method"`
	QuarantineSupported   bool          `json:"quarantine_supported"`
	RequiresElevation     bool          `json:"requires_elevation"`
	ActiveProcessDetected bool          `json:"active_process_detected"`
	Description           string        `json:"description"`
	Reason                string        `json:"reason"`
	Regenerable           bool          `json:"regenerable"`
	Warnings              []string      `json:"warnings"`
	RecommendedProcedure  string        `json:"recommended_procedure"`
}

// RuleConflict records overlapping rules targeting the same filesystem path.
type RuleConflict struct {
	Path        string `json:"path"`
	WinningRule string `json:"winning_rule"`
	SkippedRule string `json:"skipped_rule"`
	Reason      string `json:"reason"`
}
