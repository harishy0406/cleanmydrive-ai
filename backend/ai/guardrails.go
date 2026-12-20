package ai

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"
)

// FolderExplanation is the structured JSON response for known folder explanations (FR-013).
type FolderExplanation struct {
	Path        string `json:"path"`
	Explanation string `json:"explanation"`
	WhyItExists string `json:"why_it_exists"`
	Regenerable bool   `json:"regenerable"`
	RiskNote    string `json:"risk_note"`
	Confidence  string `json:"confidence"` // high | medium | low | insufficient_information
}

// UnknownFolderInvestigation is the structured JSON response for unidentified folders (FR-016).
type UnknownFolderInvestigation struct {
	Path               string   `json:"path"`
	ProbablePurpose    string   `json:"probable_purpose"`
	Confidence         string   `json:"confidence"` // high | medium | low | insufficient_information
	InvestigationSteps []string `json:"investigation_steps"`
	SafetyNote         string   `json:"safety_note"`
	Mode               string   `json:"mode"` // local_llm | deterministic_offline
}

// CitationCheck separates grounded paths verified against scan data from ungrounded claims.
type CitationCheck struct {
	VerifiedPaths   []string `json:"verified_paths"`
	UngroundedPaths []string `json:"ungrounded_paths"`
}

var windowsPathRe = regexp.MustCompile(`[A-Za-z]:\\(?:[^\s"'` + "`" + `,;()\[\]{}<>]+(?:\s+[^\s"'` + "`" + `,;()\[\]{}<>\\]+)*)?`)

// ValidateCitedPaths checks whether any Windows path referenced in text exists in knownPaths.
func ValidateCitedPaths(text string, knownPaths []string) CitationCheck {
	known := make(map[string]string, len(knownPaths))
	for _, p := range knownPaths {
		norm := strings.ToLower(strings.TrimRight(filepath.Clean(p), `\/`))
		known[norm] = p
	}

	rawMatches := windowsPathRe.FindAllString(text, -1)
	seen := make(map[string]bool)
	var check CitationCheck

	for _, raw := range rawMatches {
		cleaned := strings.TrimRight(raw, `.,;:!?)'"]`)
		norm := strings.ToLower(strings.TrimRight(filepath.Clean(cleaned), `\/`))
		if seen[norm] || len(norm) < 2 {
			continue
		}
		seen[norm] = true

		if orig, ok := known[norm]; ok {
			check.VerifiedPaths = append(check.VerifiedPaths, orig)
		} else {
			check.UngroundedPaths = append(check.UngroundedPaths, cleaned)
		}
	}
	return check
}

// SanitizeJSONResponse strips markdown code fences around JSON emitted by small LLMs.
func SanitizeJSONResponse(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if strings.HasPrefix(trimmed, "```") {
		if idx := strings.Index(trimmed, "\n"); idx != -1 {
			trimmed = trimmed[idx+1:]
		}
		trimmed = strings.TrimSuffix(trimmed, "```")
		trimmed = strings.TrimSpace(trimmed)
	}
	// If extra prose wraps the JSON object, extract from first '{' to last '}'.
	start := strings.Index(trimmed, "{")
	end := strings.LastIndex(trimmed, "}")
	if start != -1 && end > start {
		return trimmed[start : end+1]
	}
	return trimmed
}

// ParseInvestigationJSON unmarshals and normalizes an UnknownFolderInvestigation response.
func ParseInvestigationJSON(raw, path string) (UnknownFolderInvestigation, error) {
	cleaned := SanitizeJSONResponse(raw)
	var inv UnknownFolderInvestigation
	if err := json.Unmarshal([]byte(cleaned), &inv); err != nil {
		return UnknownFolderInvestigation{}, err
	}
	if inv.Path == "" {
		inv.Path = path
	}
	switch strings.ToLower(inv.Confidence) {
	case "high", "medium", "low", "insufficient_information":
		inv.Confidence = strings.ToLower(inv.Confidence)
	default:
		inv.Confidence = "insufficient_information"
	}
	return inv, nil
}
