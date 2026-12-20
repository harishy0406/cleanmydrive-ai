package safety

import (
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"cleanmydrive-ai/backend/rules"
)

// EvidenceReport provides a transparent deterministic confidence assessment (Idea 5).
type EvidenceReport struct {
	Score        int      `json:"score"`
	Level        string   `json:"level"` // High | Moderate | Low
	ChecksPassed []string `json:"checks_passed"`
	ChecksFailed []string `json:"checks_failed"`
	Disclaimer   string   `json:"disclaimer"`
}

const evidenceDisclaimer = "Deterministic evidence score based on verified rule metadata, lock checks, age, and path validation—not a blanket guarantee."

// ComputeEvidenceScore evaluates deterministic signals for a RuleMatch and returns a 0-100 score.
func ComputeEvidenceScore(match rules.RuleMatch, hasFileLock bool) EvidenceReport {
	return ComputeEvidenceScoreAt(match, hasFileLock, time.Now())
}

// ComputeEvidenceScoreAt allows deterministic testing against a fixed clock reference.
func ComputeEvidenceScoreAt(match rules.RuleMatch, hasFileLock bool, now time.Time) EvidenceReport {
	score := 0
	var passed, failed []string

	if match.RuleID != "" {
		score += 30
		passed = append(passed, "Matched verified bundled detection rule")
	} else {
		failed = append(failed, "No verified detection rule attached")
	}

	if match.Regenerable {
		score += 25
		passed = append(passed, "Known regenerable cache or build artifact")
	} else {
		score += 5
		failed = append(failed, "Artifact is not automatically regenerable")
	}

	if !hasFileLock {
		score += 15
		passed = append(passed, "No active file locks detected")
	} else {
		score -= 20
		failed = append(failed, "Active file lock detected on target")
	}

	if !match.ActiveProcessDetected {
		score += 15
		passed = append(passed, "Parent application process is not running")
	} else {
		score -= 15
		failed = append(failed, "Associated application is currently running")
	}

	if match.Path != "" && filepath.IsAbs(match.Path) && match.SizeBytes > 0 {
		score += 15
		passed = append(passed, "Target path validated with non-zero measured size")
	} else {
		failed = append(failed, "Target path or size metadata incomplete")
	}

	// Deduct if target was modified within the last 24 hours (may still be actively used).
	if match.LastModified != "" {
		if modTime, err := time.Parse(time.RFC3339, match.LastModified); err == nil {
			if now.Sub(modTime) < 24*time.Hour && now.Sub(modTime) >= 0 {
				score -= 10
				failed = append(failed, "Modified within the last 24 hours")
			} else {
				passed = append(passed, "Not modified within the last 24 hours")
			}
		}
	}

	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}

	level := "Low"
	if score >= 80 {
		level = "High"
	} else if score >= 50 {
		level = "Moderate"
	}

	return EvidenceReport{
		Score:        score,
		Level:        level,
		ChecksPassed: passed,
		ChecksFailed: failed,
		Disclaimer:   evidenceDisclaimer,
	}
}

// HasActiveFileLock performs a quick non-destructive write-open check across up to 20 sample files
// up to two directory levels deep.
func HasActiveFileLock(targetPath string) bool {
	info, err := os.Lstat(targetPath)
	if err != nil {
		return false
	}
	if !info.IsDir() {
		return isFileLocked(targetPath)
	}

	baseDepth := pathDepth(targetPath)
	checked := 0
	locked := false
	_ = filepath.WalkDir(targetPath, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			locked = true
			return filepath.SkipAll
		}
		if d.IsDir() {
			if pathDepth(p)-baseDepth >= 2 {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if isFileLocked(p) {
			locked = true
			return filepath.SkipAll
		}
		checked++
		if checked >= 20 {
			return filepath.SkipAll
		}
		return nil
	})
	return locked
}

func pathDepth(p string) int {
	cleaned := filepath.Clean(p)
	count := 0
	for _, r := range cleaned {
		if r == filepath.Separator {
			count++
		}
	}
	return count
}

func isFileLocked(filePath string) bool {
	f, err := os.OpenFile(filePath, os.O_RDWR, 0)
	if err != nil {
		return true
	}
	_ = f.Close()
	return false
}
