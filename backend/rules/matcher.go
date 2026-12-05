package rules

import (
	"crypto/sha1"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"cleanmydrive-ai/backend/platform"
)

// Matcher evaluates declarative rules against dynamically discovered host directories.
type Matcher struct {
	os platform.OSAdapter
}

// NewMatcher constructs a Matcher using the provided OSAdapter.
func NewMatcher(osAdapter platform.OSAdapter) *Matcher {
	return &Matcher{os: osAdapter}
}

// Evaluate runs all enabled rules and returns deduplicated matches plus any detected conflicts.
func (m *Matcher) Evaluate(rulesList []Rule) ([]RuleMatch, []RuleConflict, error) {
	dirs, err := m.os.GetUserDirectories()
	if err != nil {
		return nil, nil, err
	}

	runningProcs := m.getRunningProcessSet()
	byPath := make(map[string]RuleMatch)
	var conflicts []RuleConflict

	for _, r := range rulesList {
		if !r.Enabled {
			continue
		}

		baseDirs := m.resolveBaseDirs(r.PathDiscovery, dirs)
		if len(baseDirs) == 0 {
			continue
		}

		activeProc := isAnyProcessRunning(r.Conditions.ProcessNames, runningProcs)

		for _, base := range baseDirs {
			candidates := m.findTargets(base, r.TargetPatterns, r.ExcludePatterns, r.Conditions.TargetIsDirectory)
			for _, target := range candidates {
				if m.isReparse(target) {
					continue
				}

				sizeBytes, fileCount, latestMod, err := measureTarget(target)
				if err != nil || fileCount == 0 && sizeBytes == 0 {
					continue
				}

				if r.Conditions.MinSizeBytes > 0 && sizeBytes < r.Conditions.MinSizeBytes {
					continue
				}
				if r.Conditions.MinAgeDays > 0 && !latestMod.IsZero() {
					cutoff := time.Now().AddDate(0, 0, -r.Conditions.MinAgeDays)
					if latestMod.After(cutoff) {
						continue
					}
				}

				warnings := append([]string(nil), r.Warnings...)
				if activeProc && r.Conditions.ExcludeActiveProfiles {
					warnings = append(warnings, "Target application appears to be running; close it before cleaning.")
				}

				match := RuleMatch{
					MatchID:               matchID(r.ID, target),
					RuleID:                r.ID,
					RuleName:              r.Name,
					AppName:               r.AppName,
					Category:              r.Category,
					RiskTier:              r.RiskTier,
					Path:                  target,
					SizeBytes:             sizeBytes,
					FileCount:             fileCount,
					LastModified:          latestMod.UTC().Format(time.RFC3339),
					CleanupMethod:         r.Cleanup.Method,
					QuarantineSupported:   r.Cleanup.QuarantineSupported,
					RequiresElevation:     r.Cleanup.RequiresElevation,
					ActiveProcessDetected: activeProc,
					Description:           strings.TrimSpace(r.Description),
					Reason:                strings.TrimSpace(r.Reason),
					Regenerable:           r.Regenerable,
					Warnings:              warnings,
					RecommendedProcedure:  strings.TrimSpace(r.RecommendedProcedure),
				}

				key := strings.ToLower(filepath.Clean(target))
				if existing, exists := byPath[key]; exists {
					// Stricter risk tier wins on conflict (protected > review > safe).
					if riskRank(match.RiskTier) > riskRank(existing.RiskTier) {
						conflicts = append(conflicts, RuleConflict{
							Path:        target,
							WinningRule: match.RuleID,
							SkippedRule: existing.RuleID,
							Reason:      "stricter risk tier takes precedence",
						})
						byPath[key] = match
					} else {
						conflicts = append(conflicts, RuleConflict{
							Path:        target,
							WinningRule: existing.RuleID,
							SkippedRule: match.RuleID,
							Reason:      "existing rule retained on equal or stricter risk tier",
						})
					}
					continue
				}
				byPath[key] = match
			}
		}
	}

	matches := make([]RuleMatch, 0, len(byPath))
	for _, m := range byPath {
		matches = append(matches, m)
	}
	sort.Slice(matches, func(i, j int) bool {
		return matches[i].SizeBytes > matches[j].SizeBytes
	})
	return matches, conflicts, nil
}

func (m *Matcher) resolveBaseDirs(pd PathDiscovery, dirs platform.UserDirectories) []string {
	var root string
	switch pd.Method {
	case "environment":
		root = lookupEnvVar(pd.Variable, dirs)
	case "known_folder":
		root = lookupKnownFolder(pd.Variable, dirs)
	case "glob":
		root = lookupEnvVar(pd.Variable, dirs)
	}
	if root == "" {
		return nil
	}

	joined := root
	if pd.RelativePath != "" {
		joined = filepath.Join(root, filepath.FromSlash(pd.RelativePath))
	}

	if strings.ContainsAny(joined, "*?") {
		matches, err := filepath.Glob(joined)
		if err != nil {
			return nil
		}
		return matches
	}

	if info, err := os.Stat(joined); err == nil && info.IsDir() {
		return []string{filepath.Clean(joined)}
	}
	return nil
}

func (m *Matcher) findTargets(base string, patterns, excludes []string, dirOnly bool) []string {
	seen := make(map[string]bool)
	var out []string

	for _, pat := range patterns {
		fullPat := filepath.Join(base, filepath.FromSlash(pat))
		matches, err := filepath.Glob(fullPat)
		if err != nil {
			continue
		}
		for _, candidate := range matches {
			cleaned := filepath.Clean(candidate)
			if isExcludedByRule(cleaned, excludes) {
				continue
			}
			info, err := os.Lstat(cleaned)
			if err != nil {
				continue
			}
			if dirOnly && !info.IsDir() {
				continue
			}
			key := strings.ToLower(cleaned)
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, cleaned)
		}
	}
	return out
}

func (m *Matcher) isReparse(path string) bool {
	if m.os == nil {
		return false
	}
	ok, err := m.os.IsReparsePoint(path)
	return err == nil && ok
}

func (m *Matcher) getRunningProcessSet() map[string]bool {
	set := make(map[string]bool)
	if m.os == nil {
		return set
	}
	procs, err := m.os.ListRunningProcesses()
	if err != nil {
		return set
	}
	for _, p := range procs {
		set[strings.ToLower(p.Name)] = true
	}
	return set
}

func isAnyProcessRunning(names []string, running map[string]bool) bool {
	for _, n := range names {
		if running[strings.ToLower(n)] {
			return true
		}
	}
	return false
}

func isExcludedByRule(path string, excludes []string) bool {
	segments := strings.FieldsFunc(strings.ToLower(filepath.Clean(path)), func(r rune) bool {
		return r == '/' || r == '\\'
	})
	for _, ex := range excludes {
		exLow := strings.ToLower(strings.TrimSpace(ex))
		if exLow == "" {
			continue
		}
		for _, seg := range segments {
			if seg == exLow {
				return true
			}
		}
	}
	return false
}

func measureTarget(target string) (int64, int64, time.Time, error) {
	info, err := os.Lstat(target)
	if err != nil {
		return 0, 0, time.Time{}, err
	}
	if !info.IsDir() {
		return info.Size(), 1, info.ModTime(), nil
	}

	var totalSize, count int64
	latest := info.ModTime()
	_ = filepath.WalkDir(target, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		fi, err := d.Info()
		if err != nil {
			return nil
		}
		totalSize += fi.Size()
		count++
		if fi.ModTime().After(latest) {
			latest = fi.ModTime()
		}
		return nil
	})
	return totalSize, count, latest, nil
}

func lookupEnvVar(name string, dirs platform.UserDirectories) string {
	switch strings.ToUpper(strings.TrimSpace(name)) {
	case "USERPROFILE":
		if dirs.UserProfile != "" {
			return dirs.UserProfile
		}
	case "LOCALAPPDATA":
		if dirs.LocalAppData != "" {
			return dirs.LocalAppData
		}
	case "APPDATA":
		if dirs.AppData != "" {
			return dirs.AppData
		}
	case "PROGRAMDATA":
		if dirs.ProgramData != "" {
			return dirs.ProgramData
		}
	case "TEMP":
		if dirs.Temp != "" {
			return dirs.Temp
		}
	case "TMP":
		if dirs.Tmp != "" {
			return dirs.Tmp
		}
	case "SYSTEMDRIVE":
		if dirs.SystemDrive != "" {
			return dirs.SystemDrive
		}
	case "SYSTEMROOT", "WINDIR":
		if dirs.WindowsDir != "" {
			return dirs.WindowsDir
		}
	}
	return os.Getenv(name)
}

func lookupKnownFolder(name string, dirs platform.UserDirectories) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "downloads":
		return dirs.Downloads
	case "documents":
		return dirs.Documents
	case "desktop":
		return dirs.Desktop
	case "pictures":
		return dirs.Pictures
	case "videos":
		return dirs.Videos
	default:
		return ""
	}
}

func riskRank(t RiskTier) int {
	switch t {
	case RiskProtected:
		return 3
	case RiskReview:
		return 2
	case RiskSafe:
		return 1
	default:
		return 0
	}
}

func matchID(ruleID, path string) string {
	h := sha1.Sum([]byte(ruleID + "|" + strings.ToLower(filepath.Clean(path))))
	return hex.EncodeToString(h[:12])
}
