package rules

import (
	"crypto/ed25519"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

var validRuleIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9\-_]{1,63}$`)

// AllowedSpecializedActions enumerates the only audited Go handlers a rule may reference.
// Arbitrary shell commands in rules are strictly forbidden (SR-008).
var AllowedSpecializedActions = map[string]bool{
	"windows_update_cleanup": true,
	"docker_prune_preview":   true,
	"wsl_vhdx_inspect":       true,
	"recycle_bin_empty":      true,
}

// ValidateRule enforces schema, safety, and anti-traversal invariants on a Rule.
func ValidateRule(r Rule) error {
	if !validRuleIDPattern.MatchString(r.ID) {
		return fmt.Errorf("invalid rule id %q: must be lowercase alphanumeric with - or _", r.ID)
	}
	if strings.TrimSpace(r.Name) == "" {
		return fmt.Errorf("rule %s: name is required", r.ID)
	}

	switch r.Category {
	case CategoryWindows, CategoryBrowser, CategoryGaming, CategoryCreator, CategoryDeveloper, CategoryAIML:
	default:
		return fmt.Errorf("rule %s: invalid category %q", r.ID, r.Category)
	}

	switch r.RiskTier {
	case RiskSafe, RiskReview, RiskProtected:
	default:
		return fmt.Errorf("rule %s: invalid risk_tier %q", r.ID, r.RiskTier)
	}

	if len(r.OSTargets) == 0 {
		return fmt.Errorf("rule %s: os_targets must not be empty", r.ID)
	}

	switch r.PathDiscovery.Method {
	case "environment", "known_folder", "glob":
	default:
		return fmt.Errorf("rule %s: unsupported path_discovery.method %q", r.ID, r.PathDiscovery.Method)
	}

	if r.PathDiscovery.Method == "environment" && strings.TrimSpace(r.PathDiscovery.Variable) == "" {
		return fmt.Errorf("rule %s: path_discovery.variable is required for environment method", r.ID)
	}

	if err := validateRelativePath(r.PathDiscovery.RelativePath); err != nil {
		return fmt.Errorf("rule %s relative_path: %w", r.ID, err)
	}

	if len(r.TargetPatterns) == 0 {
		return fmt.Errorf("rule %s: target_patterns must not be empty", r.ID)
	}
	for _, pat := range r.TargetPatterns {
		if err := validateTargetPattern(pat); err != nil {
			return fmt.Errorf("rule %s target_pattern %q: %w", r.ID, pat, err)
		}
	}

	switch r.Cleanup.Method {
	case MethodRecycleBin, MethodQuarantine, MethodPermanent, MethodSpecialized:
	default:
		return fmt.Errorf("rule %s: invalid cleanup.method %q", r.ID, r.Cleanup.Method)
	}

	if r.Cleanup.Method == MethodSpecialized {
		if !AllowedSpecializedActions[r.Cleanup.SpecializedActionID] {
			return fmt.Errorf("rule %s: unapproved specialized_action_id %q", r.ID, r.Cleanup.SpecializedActionID)
		}
	}

	if strings.TrimSpace(r.Description) == "" || strings.TrimSpace(r.Reason) == "" {
		return fmt.Errorf("rule %s: description and reason are required", r.ID)
	}

	return nil
}

func validateRelativePath(rel string) error {
	trimmed := strings.TrimSpace(rel)
	if trimmed == "" {
		return nil
	}
	if filepath.IsAbs(trimmed) || strings.HasPrefix(trimmed, `\`) || strings.HasPrefix(trimmed, `/`) || strings.Contains(trimmed, ":") {
		return fmt.Errorf("must be a relative path without drive letters")
	}
	for _, seg := range strings.FieldsFunc(trimmed, func(r rune) bool { return r == '/' || r == '\\' }) {
		if seg == ".." {
			return fmt.Errorf("path traversal '..' is forbidden")
		}
	}
	return nil
}

func validateTargetPattern(pat string) error {
	trimmed := strings.TrimSpace(pat)
	if trimmed == "" || trimmed == "." || trimmed == "*" || trimmed == "**" || trimmed == `\` || trimmed == `/` {
		return fmt.Errorf("overly broad or empty pattern is forbidden")
	}
	if filepath.IsAbs(trimmed) || strings.Contains(trimmed, ":") {
		return fmt.Errorf("absolute pattern is forbidden")
	}
	for _, seg := range strings.FieldsFunc(trimmed, func(r rune) bool { return r == '/' || r == '\\' }) {
		if seg == ".." {
			return fmt.Errorf("path traversal '..' is forbidden")
		}
	}
	return nil
}

// VerifyManifestSignature verifies an Ed25519 detached signature for external rule packs (SR-008).
func VerifyManifestSignature(manifestBytes []byte, sigHex string, pubKey ed25519.PublicKey) error {
	if len(pubKey) != ed25519.PublicKeySize {
		return fmt.Errorf("invalid public key size")
	}
	sig, err := hex.DecodeString(strings.TrimSpace(sigHex))
	if err != nil {
		return fmt.Errorf("decode signature hex: %w", err)
	}
	if !ed25519.Verify(pubKey, manifestBytes, sig) {
		return fmt.Errorf("manifest signature verification failed")
	}
	return nil
}
