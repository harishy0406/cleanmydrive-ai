package safety

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"cleanmydrive-ai/backend/config"
	"cleanmydrive-ai/backend/platform"
	"cleanmydrive-ai/backend/rules"
)

// RiskTier mirrors the three deterministic safety classifications.
type RiskTier = rules.RiskTier

const (
	TierSafe      RiskTier = rules.RiskSafe
	TierReview    RiskTier = rules.RiskReview
	TierProtected RiskTier = rules.RiskProtected
)

// BlockedItem explains why a candidate path was rejected by the Safety Engine.
type BlockedItem struct {
	Path   string `json:"path"`
	RuleID string `json:"rule_id"`
	Reason string `json:"reason"`
}

// FilterResult separates approved cleanup candidates from Tier 3 protected paths.
type FilterResult struct {
	Approved []rules.RuleMatch `json:"approved"`
	Blocked  []BlockedItem     `json:"blocked"`
}

// FilterOptions tunes opt-in protections for explicit user actions.
type FilterOptions struct {
	AllowDownloads bool
	AllowAIModels  bool
}

var protectedDBExtensions = map[string]bool{
	".sqlite":  true,
	".sqlite3": true,
	".db":      true,
	".mdf":     true,
	".ldf":     true,
	".ibd":     true,
}

var protectedAIModelExtensions = map[string]bool{
	".gguf":        true,
	".safetensors": true,
	".ckpt":        true,
	".onnx":        true,
}

var protectedFileNames = map[string]bool{
	".env":            true,
	".env.local":      true,
	".env.production": true,
}

// Engine enforces Tier 3 automatic protection, path canonicalization, and symlink safety.
type Engine struct {
	os  platform.OSAdapter
	cfg *config.Manager
}

// NewEngine constructs a deterministic Safety Engine.
func NewEngine(osAdapter platform.OSAdapter, cfg *config.Manager) *Engine {
	return &Engine{os: osAdapter, cfg: cfg}
}

// FilterApproved validates every candidate path and strips any Tier 3 protected target.
// This hard invariant guarantees protected paths never reach CleanupExecutor.
func (e *Engine) FilterApproved(candidates []rules.RuleMatch) (FilterResult, error) {
	return e.FilterApprovedWithOptions(candidates, FilterOptions{})
}

// FilterApprovedWithOptions validates candidates using explicit opt-in flags.
func (e *Engine) FilterApprovedWithOptions(candidates []rules.RuleMatch, opts FilterOptions) (FilterResult, error) {
	dirs, err := e.os.GetUserDirectories()
	if err != nil {
		return FilterResult{}, fmt.Errorf("resolve user directories: %w", err)
	}

	var userProtected []string
	if e.cfg != nil {
		userProtected = e.cfg.Get().ProtectedPaths
	}

	var res FilterResult
	for _, c := range candidates {
		if c.RiskTier == TierProtected {
			res.Blocked = append(res.Blocked, BlockedItem{
				Path:   c.Path,
				RuleID: c.RuleID,
				Reason: "Classified as Tier 3 Protected",
			})
			continue
		}

		if blocked, reason := e.checkPathProtected(c.Path, dirs, userProtected, opts); blocked {
			res.Blocked = append(res.Blocked, BlockedItem{
				Path:   c.Path,
				RuleID: c.RuleID,
				Reason: reason,
			})
			continue
		}

		res.Approved = append(res.Approved, c)
	}
	return res, nil
}

// CheckPathProtected returns true and a reason if targetPath violates any Tier 3 protection rule.
func (e *Engine) CheckPathProtected(targetPath string, dirs platform.UserDirectories, userProtected []string) (bool, string) {
	return e.checkPathProtected(targetPath, dirs, userProtected, FilterOptions{})
}

// IsArtifactSafe checks a regenerable project artifact directory (e.g., node_modules, dist)
// allowing it to live beneath personal roots like Documents while still enforcing every other Tier 3 guard.
func (e *Engine) IsArtifactSafe(artifactPath string) (bool, string) {
	dirs, err := e.os.GetUserDirectories()
	if err != nil {
		return false, "could not resolve user directories"
	}
	var userProtected []string
	if e.cfg != nil {
		userProtected = e.cfg.Get().ProtectedPaths
	}

	cleaned := filepath.Clean(strings.TrimSpace(artifactPath))
	if cleaned == "" || isDriveOrRoot(cleaned) {
		return false, "drive or filesystem root is strictly protected"
	}
	if e.isReparseOrSymlink(cleaned) {
		return false, "reparse point / symbolic link cannot be deleted directly"
	}
	canonical := resolveCanonicalWithAncestors(cleaned)
	if isProtectedSystemPath(canonical, dirs) {
		return false, "system-critical Windows directory is protected"
	}
	if matchesUserProtected(canonical, userProtected) {
		return false, "matches user-defined protected directory"
	}
	if blocked, reason := containsProtectedArtifacts(canonical, false); blocked {
		return false, reason
	}
	return true, ""
}

func (e *Engine) checkPathProtected(
	targetPath string,
	dirs platform.UserDirectories,
	userProtected []string,
	opts FilterOptions,
) (bool, string) {
	trimmed := strings.TrimSpace(targetPath)
	if trimmed == "" {
		return true, "empty path"
	}

	cleaned := filepath.Clean(trimmed)

	// Reject drive roots (e.g., C:\, D:\) or UNC roots.
	if isDriveOrRoot(cleaned) {
		return true, "drive or filesystem root is strictly protected"
	}

	// Reject reparse points / symlinks directly.
	if e.isReparseOrSymlink(cleaned) {
		return true, "reparse point / junction or symbolic link cannot be deleted directly"
	}

	// Canonicalize symlinks in target and ancestors to prevent traversal escapes.
	canonical := resolveCanonicalWithAncestors(cleaned)

	if isProtectedSystemPath(canonical, dirs) {
		return true, "system-critical Windows directory is protected"
	}

	if blocked, reason := isPersonalDirectory(canonical, dirs, opts.AllowDownloads); blocked {
		return true, reason
	}

	if matchesUserProtected(canonical, userProtected) {
		return true, "matches user-defined protected directory"
	}

	// Check for .git / .hg / .svn markers, database files, .env files, or AI model weights.
	if blocked, reason := containsProtectedArtifacts(canonical, opts.AllowAIModels); blocked {
		return true, reason
	}

	return false, ""
}

func (e *Engine) isReparseOrSymlink(cleaned string) bool {
	if e.os != nil {
		if isRP, err := e.os.IsReparsePoint(cleaned); err == nil && isRP {
			return true
		}
	}
	if info, err := os.Lstat(cleaned); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return true
		}
	}
	return false
}

// resolveCanonicalWithAncestors resolves symlinks even when the leaf path does not yet exist.
func resolveCanonicalWithAncestors(cleaned string) string {
	if resolved, err := filepath.EvalSymlinks(cleaned); err == nil {
		return filepath.Clean(resolved)
	}
	var tail []string
	cur := cleaned
	for {
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		tail = append([]string{filepath.Base(cur)}, tail...)
		cur = parent
		if resolved, err := filepath.EvalSymlinks(cur); err == nil {
			out := filepath.Clean(resolved)
			for _, seg := range tail {
				out = filepath.Join(out, seg)
			}
			return out
		}
	}
	return cleaned
}

func matchesUserProtected(canonical string, userProtected []string) bool {
	normTarget := strings.ToLower(canonical)
	for _, up := range userProtected {
		normUp := strings.ToLower(filepath.Clean(up))
		if normUp == "" {
			continue
		}
		if normTarget == normUp ||
			strings.HasPrefix(normTarget, normUp+string(filepath.Separator)) ||
			strings.HasPrefix(normUp, normTarget+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

func isDriveOrRoot(cleaned string) bool {
	if cleaned == `\` || cleaned == `/` || cleaned == "." {
		return true
	}
	vol := filepath.VolumeName(cleaned)
	if vol != "" && (strings.EqualFold(cleaned, vol+`\`) || strings.EqualFold(cleaned, vol)) {
		return true
	}
	return false
}

func isProtectedSystemPath(canonical string, dirs platform.UserDirectories) bool {
	norm := strings.ToLower(canonical)
	if dirs.WindowsDir != "" {
		winLow := strings.ToLower(filepath.Clean(dirs.WindowsDir))
		if norm == winLow {
			return true
		}
		for _, sub := range []string{"system32", "syswow64", "winsxs", "boot", "servicing"} {
			p := filepath.Join(winLow, sub)
			if norm == p || strings.HasPrefix(norm, p+string(filepath.Separator)) {
				return true
			}
		}
	}
	if dirs.UserProfile != "" && strings.EqualFold(norm, filepath.Clean(dirs.UserProfile)) {
		return true
	}
	if dirs.LocalAppData != "" && strings.EqualFold(norm, filepath.Clean(dirs.LocalAppData)) {
		return true
	}
	if dirs.AppData != "" && strings.EqualFold(norm, filepath.Clean(dirs.AppData)) {
		return true
	}
	for _, pf := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)")} {
		if pf != "" {
			pfLow := strings.ToLower(filepath.Clean(pf))
			if norm == pfLow || strings.HasPrefix(norm, pfLow+string(filepath.Separator)) {
				return true
			}
		}
	}
	return false
}

func isPersonalDirectory(canonical string, dirs platform.UserDirectories, allowDownloads bool) (bool, string) {
	norm := strings.ToLower(canonical)
	protected := []struct {
		label string
		path  string
	}{
		{"Documents", dirs.Documents},
		{"Pictures", dirs.Pictures},
		{"Videos", dirs.Videos},
		{"Desktop", dirs.Desktop},
	}
	if dirs.UserProfile != "" {
		protected = append(protected, struct {
			label string
			path  string
		}{"Music", filepath.Join(dirs.UserProfile, "Music")})
	}
	if !allowDownloads {
		protected = append(protected, struct {
			label string
			path  string
		}{"Downloads", dirs.Downloads})
	}

	for _, item := range protected {
		if item.path == "" {
			continue
		}
		pLow := strings.ToLower(filepath.Clean(item.path))
		if norm == pLow || strings.HasPrefix(norm, pLow+string(filepath.Separator)) {
			return true, fmt.Sprintf("personal user directory (%s) is protected (Tier 3)", item.label)
		}
	}
	return false, ""
}

func containsProtectedArtifacts(target string, allowAIModels bool) (bool, string) {
	info, err := os.Lstat(target)
	if err != nil {
		return false, ""
	}
	if !info.IsDir() {
		nameLow := strings.ToLower(filepath.Base(target))
		ext := strings.ToLower(filepath.Ext(nameLow))
		if protectedFileNames[nameLow] {
			return true, "contains protected environment configuration (.env)"
		}
		if protectedDBExtensions[ext] {
			return true, "contains protected database file"
		}
		if !allowAIModels && protectedAIModelExtensions[ext] {
			return true, "contains protected AI model weights (review dependencies explicitly)"
		}
		return false, ""
	}

	var reason string
	_ = filepath.WalkDir(target, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		nameLow := strings.ToLower(d.Name())
		if d.IsDir() {
			if nameLow == ".git" || nameLow == ".hg" || nameLow == ".svn" {
				reason = "contains protected repository (.git/.hg/.svn)"
				return filepath.SkipAll
			}
			return nil
		}
		if protectedFileNames[nameLow] {
			reason = "contains protected environment configuration (.env)"
			return filepath.SkipAll
		}
		ext := strings.ToLower(filepath.Ext(nameLow))
		if protectedDBExtensions[ext] {
			reason = "contains protected database files"
			return filepath.SkipAll
		}
		if !allowAIModels && protectedAIModelExtensions[ext] {
			reason = "contains protected AI model weights (review dependencies explicitly)"
			return filepath.SkipAll
		}
		return nil
	})
	return reason != "", reason
}
