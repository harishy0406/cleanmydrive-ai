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

var protectedDBExtensions = map[string]bool{
	".sqlite":  true,
	".sqlite3": true,
	".db":      true,
	".mdf":     true,
	".ldf":     true,
	".ibd":     true,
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

		if blocked, reason := e.CheckPathProtected(c.Path, dirs, userProtected); blocked {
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
	if e.os != nil {
		if isRP, err := e.os.IsReparsePoint(cleaned); err == nil && isRP {
			return true, "reparse point / junction cannot be deleted directly"
		}
	}
	if info, err := os.Lstat(cleaned); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return true, "symbolic link cannot be deleted directly"
		}
	}

	// Canonicalize symlinks in ancestor paths to prevent traversal escapes.
	canonical := cleaned
	if resolved, err := filepath.EvalSymlinks(cleaned); err == nil {
		canonical = filepath.Clean(resolved)
	}

	if isProtectedSystemPath(canonical, dirs) {
		return true, "system-critical Windows directory is protected"
	}

	if isPersonalDirectory(canonical, dirs) {
		return true, "personal user directory is protected (Tier 3)"
	}

	for _, up := range userProtected {
		normUp := strings.ToLower(filepath.Clean(up))
		normTarget := strings.ToLower(canonical)
		if normTarget == normUp || strings.HasPrefix(normTarget, normUp+string(filepath.Separator)) ||
			strings.HasPrefix(normUp, normTarget+string(filepath.Separator)) {
			return true, "matches user-defined protected directory"
		}
	}

	// Check for .git / .hg / .svn markers or database files inside the target.
	if containsProtectedArtifacts(canonical) {
		return true, "contains protected repository (.git/.hg/.svn) or database files"
	}

	return false, ""
}

func isDriveOrRoot(cleaned string) bool {
	if cleaned == `\` || cleaned == `/` || cleaned == "." {
		return true
	}
	vol := filepath.VolumeName(cleaned)
	if vol != "" && strings.EqualFold(cleaned, vol+`\`) || strings.EqualFold(cleaned, vol) {
		return true
	}
	return false
}

func isProtectedSystemPath(canonical string, dirs platform.UserDirectories) bool {
	norm := strings.ToLower(canonical)
	if dirs.WindowsDir != "" {
		winLow := strings.ToLower(filepath.Clean(dirs.WindowsDir))
		// Allow Windows\Temp or SoftwareDistribution\Download only if matched explicitly,
		// but block Windows root, System32, SysWOW64, WinSxS, Boot.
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

func isPersonalDirectory(canonical string, dirs platform.UserDirectories) bool {
	norm := strings.ToLower(canonical)
	for _, p := range []string{dirs.Documents, dirs.Pictures, dirs.Videos, dirs.Desktop} {
		if p == "" {
			continue
		}
		pLow := strings.ToLower(filepath.Clean(p))
		if norm == pLow || strings.HasPrefix(norm, pLow+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

func containsProtectedArtifacts(target string) bool {
	info, err := os.Lstat(target)
	if err != nil {
		return false
	}
	if !info.IsDir() {
		ext := strings.ToLower(filepath.Ext(target))
		return protectedDBExtensions[ext]
	}

	found := false
	_ = filepath.WalkDir(target, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		nameLow := strings.ToLower(d.Name())
		if d.IsDir() {
			if nameLow == ".git" || nameLow == ".hg" || nameLow == ".svn" {
				found = true
				return filepath.SkipAll
			}
			return nil
		}
		if protectedDBExtensions[strings.ToLower(filepath.Ext(nameLow))] {
			found = true
			return filepath.SkipAll
		}
		return nil
	})
	return found
}
