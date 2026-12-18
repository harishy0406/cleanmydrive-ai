package safety

import (
	"os"
	"path/filepath"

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

const evidenceDisclaimer = "Deterministic evidence score based on verified rule metadata, lock checks, and path validation—not a blanket guarantee."

// ComputeEvidenceScore evaluates deterministic signals for a RuleMatch and returns a 0-100 score.
func ComputeEvidenceScore(match rules.RuleMatch, hasFileLock bool) EvidenceReport {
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

// HasActiveFileLock performs a quick non-destructive write-open check on sample files in target.
func HasActiveFileLock(targetPath string) bool {
	info, err := os.Lstat(targetPath)
	if err != nil {
		return false
	}
	if !info.IsDir() {
		return isFileLocked(targetPath)
	}

	entries, err := os.ReadDir(targetPath)
	if err != nil {
		return true
	}
	checked := 0
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if isFileLocked(filepath.Join(targetPath, e.Name())) {
			return true
		}
		checked++
		if checked >= 10 {
			break
		}
	}
	return false
}

func isFileLocked(filePath string) bool {
	f, err := os.OpenFile(filePath, os.O_RDWR, 0)
	if err != nil {
		return os.IsPermission(err) || err != nil
	}
	_ = f.Close()
	return false
}
