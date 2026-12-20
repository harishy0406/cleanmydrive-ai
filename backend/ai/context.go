package ai

import (
	"encoding/json"
	"fmt"
	"strings"

	"cleanmydrive-ai/backend/analyzer"
	"cleanmydrive-ai/backend/memory"
	"cleanmydrive-ai/backend/platform"
)

// StorageContextProvider supplies read-only structured storage metadata to the AI layer.
// It intentionally exposes zero file-content or cleanup-execution APIs.
type StorageContextProvider interface {
	ListDrives() ([]platform.DriveInfo, error)
	LatestDetection() *analyzer.DetectionReport
	MemorySummary(windowDays int) (memory.Summary, error)
}

// StructuredContext is the privacy-safe metadata snapshot supplied to the local LLM.
type StructuredContext struct {
	Drives              []DriveSummary     `json:"drives"`
	TopRuleMatches      []MatchSummary     `json:"top_rule_matches"`
	TopAppFootprints    []FootprintSummary `json:"top_app_footprints"`
	StaleProjects       []ProjectSummary   `json:"stale_projects"`
	AIModelTotalBytes   int64              `json:"ai_model_total_bytes"`
	AIModelDuplicates   int                `json:"ai_model_duplicates"`
	TotalCleanableBytes int64              `json:"total_cleanable_bytes"`
	MemoryReclaimed30d  int64              `json:"memory_reclaimed_30d_bytes"`
	MemoryRejectedCount int                `json:"memory_rejected_count"`
	MemoryTopApps       []memory.AppMemoryStat `json:"memory_top_apps"`
	KnownPaths          []string           `json:"-"`
}

// DriveSummary contains compact volume metrics.
type DriveSummary struct {
	Path        string  `json:"path"`
	Label       string  `json:"label"`
	TotalBytes  uint64  `json:"total_bytes"`
	UsedBytes   uint64  `json:"used_bytes"`
	FreeBytes   uint64  `json:"free_bytes"`
	UsedPercent float64 `json:"used_percent"`
}

// MatchSummary contains compact bloat rule match metadata.
type MatchSummary struct {
	RuleID      string `json:"rule_id"`
	Name        string `json:"name"`
	AppName     string `json:"app_name"`
	Path        string `json:"path"`
	SizeBytes   int64  `json:"size_bytes"`
	RiskTier    string `json:"risk_tier"`
	Regenerable bool   `json:"regenerable"`
}

// FootprintSummary contains compact app footprint totals.
type FootprintSummary struct {
	AppName        string `json:"app_name"`
	TotalBytes     int64  `json:"total_bytes"`
	CleanableBytes int64  `json:"cleanable_bytes"`
}

// ProjectSummary contains compact stale project artifact metadata.
type ProjectSummary struct {
	Name              string `json:"name"`
	Path              string `json:"path"`
	ProjectType       string `json:"project_type"`
	InactiveDays      int    `json:"inactive_days"`
	TotalArtifactSize int64  `json:"total_artifact_size"`
}

// ContextBuilder gathers metadata-only summaries strictly from SQLite/services.
type ContextBuilder struct {
	provider StorageContextProvider
}

// NewContextBuilder constructs a privacy-preserving ContextBuilder.
func NewContextBuilder(provider StorageContextProvider) *ContextBuilder {
	return &ContextBuilder{provider: provider}
}

// Build collects current drives, top bloat matches, footprints, stale projects, and memory stats.
func (cb *ContextBuilder) Build() StructuredContext {
	var ctx StructuredContext
	if cb.provider == nil {
		return ctx
	}

	knownSet := make(map[string]bool)
	addPath := func(p string) {
		p = strings.TrimSpace(p)
		if p == "" {
			return
		}
		key := strings.ToLower(p)
		if !knownSet[key] {
			knownSet[key] = true
			ctx.KnownPaths = append(ctx.KnownPaths, p)
		}
	}

	if drives, err := cb.provider.ListDrives(); err == nil {
		for _, d := range drives {
			ctx.Drives = append(ctx.Drives, DriveSummary{
				Path:        d.DrivePath,
				Label:       d.VolumeLabel,
				TotalBytes:  d.TotalCapacity,
				UsedBytes:   d.UsedBytes,
				FreeBytes:   d.AvailableBytes,
				UsedPercent: d.UsedPercent,
			})
			addPath(d.DrivePath)
		}
	}

	if rep := cb.provider.LatestDetection(); rep != nil {
		ctx.TotalCleanableBytes = rep.TotalCleanable
		ctx.AIModelTotalBytes = rep.AIModels.TotalBytes
		ctx.AIModelDuplicates = rep.AIModels.DuplicateCount

		for i, m := range rep.RuleMatches {
			if i >= 15 {
				break
			}
			ctx.TopRuleMatches = append(ctx.TopRuleMatches, MatchSummary{
				RuleID:      m.RuleID,
				Name:        m.RuleName,
				AppName:     m.AppName,
				Path:        m.Path,
				SizeBytes:   m.SizeBytes,
				RiskTier:    string(m.RiskTier),
				Regenerable: m.Regenerable,
			})
			addPath(m.Path)
		}

		for i, fp := range rep.AppFootprints {
			if i >= 10 {
				break
			}
			ctx.TopAppFootprints = append(ctx.TopAppFootprints, FootprintSummary{
				AppName:        fp.AppName,
				TotalBytes:     fp.TotalBytes,
				CleanableBytes: fp.CleanableBytes,
			})
			if fp.InstallPath != "" {
				addPath(fp.InstallPath)
			}
		}

		for _, p := range rep.Projects {
			if !p.Stale {
				continue
			}
			ctx.StaleProjects = append(ctx.StaleProjects, ProjectSummary{
				Name:              p.Name,
				Path:              p.Path,
				ProjectType:       p.ProjectType,
				InactiveDays:      p.InactiveDays,
				TotalArtifactSize: p.TotalArtifactSize,
			})
			addPath(p.Path)
		}
	}

	if mem, err := cb.provider.MemorySummary(30); err == nil {
		ctx.MemoryReclaimed30d = mem.TotalReclaimedBytes
		ctx.MemoryRejectedCount = mem.TotalRejectedCount
		ctx.MemoryTopApps = mem.TopRecurringApps
	}

	return ctx
}

// ToPromptJSON serializes the metadata snapshot (excluding internal KnownPaths index).
func (sc StructuredContext) ToPromptJSON() string {
	b, err := json.MarshalIndent(sc, "", "  ")
	if err != nil {
		return "{}"
	}
	return string(b)
}

func fmtBytes(b int64) string {
	if b <= 0 {
		return "0 B"
	}
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit && exp < 4; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGT"[exp])
}
