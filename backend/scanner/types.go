package scanner

import "time"

// ScanMode defines the scope of a filesystem scan.
type ScanMode string

const (
	ScanModeQuick  ScanMode = "quick"
	ScanModeFull   ScanMode = "full"
	ScanModeCustom ScanMode = "custom"
)

// ScanStatus indicates measurement completeness for a scanned directory.
type ScanStatus string

const (
	StatusMeasured   ScanStatus = "measured"
	StatusEstimated  ScanStatus = "estimated"
	StatusIncomplete ScanStatus = "incomplete"
)

// SessionStatus represents the lifecycle state of a scan session.
type SessionStatus string

const (
	SessionRunning   SessionStatus = "running"
	SessionCompleted SessionStatus = "completed"
	SessionCancelled SessionStatus = "cancelled"
	SessionFailed    SessionStatus = "failed"
)

// ScanSession describes a single scan run persisted in SQLite.
type ScanSession struct {
	ScanID            string        `json:"scan_id"`
	DrivePath         string        `json:"drive_path"`
	ScanMode          ScanMode      `json:"scan_mode"`
	StartedAt         string        `json:"started_at"`
	CompletedAt       string        `json:"completed_at"`
	Status            SessionStatus `json:"status"`
	ScanDurationMs    int64         `json:"scan_duration_ms"`
	FilesScanned      int64         `json:"files_scanned"`
	DirsScanned       int64         `json:"dirs_scanned"`
	InaccessibleCount int64         `json:"inaccessible_count"`
	TotalBytes        int64         `json:"total_bytes"`
	ErrorMessage      string        `json:"error_message"`
}

// DirNode holds aggregated metadata for a scanned directory.
type DirNode struct {
	ResultID        string           `json:"result_id"`
	ScanID          string           `json:"scan_id"`
	ParentPath      string           `json:"parent_path"`
	Path            string           `json:"path"`
	Name            string           `json:"name"`
	SizeBytes       int64            `json:"size_bytes"`
	OwnSizeBytes    int64            `json:"own_size_bytes"`
	FileCount       int64            `json:"file_count"`
	DirCount        int64            `json:"dir_count"`
	LastModified    string           `json:"last_modified"`
	Extensions      map[string]int64 `json:"extensions"`
	EmptyDirsCount  int64            `json:"empty_dirs_count"`
	HasGitMarker    bool             `json:"has_git_marker"`
	IsReparsePoint  bool             `json:"is_reparse_point"`
	ScanStatus      ScanStatus       `json:"scan_status"`
	Category        string           `json:"category"`
	RuleID          string           `json:"rule_id"`
	RiskTier        string           `json:"risk_tier"`
	EvidenceScore   int              `json:"evidence_score"`
}

// LargeFileEntry represents one of the largest individual files discovered during a scan.
type LargeFileEntry struct {
	FileID       string `json:"file_id"`
	ScanID       string `json:"scan_id"`
	Path         string `json:"path"`
	Name         string `json:"name"`
	SizeBytes    int64  `json:"size_bytes"`
	Extension    string `json:"extension"`
	LastModified string `json:"last_modified"`
}

// ExtensionStat summarizes storage consumed by a file extension.
type ExtensionStat struct {
	Extension string `json:"extension"`
	SizeBytes int64  `json:"size_bytes"`
}

// ScanProgress is emitted periodically over Wails events while a scan runs.
type ScanProgress struct {
	ScanID            string `json:"scan_id"`
	CurrentPath       string `json:"current_path"`
	FilesScanned      int64  `json:"files_scanned"`
	DirsScanned       int64  `json:"dirs_scanned"`
	BytesScanned      int64  `json:"bytes_scanned"`
	InaccessibleCount int64  `json:"inaccessible_count"`
	ElapsedMs         int64  `json:"elapsed_ms"`
}

// ScanSummary bundles the session and top-level analytics for UI rendering.
type ScanSummary struct {
	Session         ScanSession      `json:"session"`
	RootNodes       []DirNode        `json:"root_nodes"`
	TopFolders      []DirNode        `json:"top_folders"`
	LargestFiles    []LargeFileEntry `json:"largest_files"`
	ExtensionTotals []ExtensionStat  `json:"extension_totals"`
}

// WalkOptions configures a filesystem traversal run.
type WalkOptions struct {
	ScanID         string
	Roots          []string
	Exclusions     []string
	Concurrency    int
	MaxLargeFiles  int
	ProgressEvery  time.Duration
	OnProgress     func(ScanProgress)
}
