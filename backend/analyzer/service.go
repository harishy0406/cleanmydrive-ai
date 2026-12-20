package analyzer

import (
	"fmt"
	"log/slog"
	"sync"
	"time"

	"cleanmydrive-ai/backend/aimodels"
	"cleanmydrive-ai/backend/database"
	"cleanmydrive-ai/backend/footprints"
	"cleanmydrive-ai/backend/platform"
	"cleanmydrive-ai/backend/projects"
	"cleanmydrive-ai/backend/rules"
	rulespack "cleanmydrive-ai/rules"
)

// RuleSummary exposes a loaded rule's metadata and enabled state to the UI.
type RuleSummary struct {
	ID          string         `json:"id"`
	Version     string         `json:"version"`
	Name        string         `json:"name"`
	AppName     string         `json:"app_name"`
	Category    rules.Category `json:"category"`
	RiskTier    rules.RiskTier `json:"risk_tier"`
	Description string         `json:"description"`
	Regenerable bool           `json:"regenerable"`
	Enabled     bool           `json:"enabled"`
}

// DetectionReport bundles Phase 3 findings across rules, footprints, AI models, and projects.
type DetectionReport struct {
	GeneratedAt       string                    `json:"generated_at"`
	ScanID            string                    `json:"scan_id"`
	RuleMatches       []rules.RuleMatch         `json:"rule_matches"`
	RuleConflicts     []rules.RuleConflict      `json:"rule_conflicts"`
	AppFootprints     []footprints.AppFootprint `json:"app_footprints"`
	AIModels          aimodels.InventoryReport  `json:"ai_models"`
	Projects          []projects.ProjectFinding `json:"projects"`
	TotalCleanable    int64                     `json:"total_cleanable_bytes"`
	TotalProjectBytes int64                     `json:"total_project_artifact_bytes"`
}

// Service orchestrates declarative rule evaluation, App Footprint Detective,
// AI Model Storage Manager, and Project Lifecycle detection.
type Service struct {
	os         platform.OSAdapter
	db         *database.DB
	log        *slog.Logger
	matcher    *rules.Matcher
	footprints *footprints.Detective
	aiModels   *aimodels.Manager
	projects   *projects.Detector

	mu       sync.RWMutex
	rules    []rules.Rule
	disabled map[string]bool
	latest   *DetectionReport
}

// NewService initializes the analyzer and loads bundled YAML rule packs.
func NewService(osAdapter platform.OSAdapter, db *database.DB, log *slog.Logger) (*Service, error) {
	loaded, err := rules.LoadFromFS(rulespack.EmbeddedRules)
	if err != nil {
		return nil, fmt.Errorf("load embedded rules: %w", err)
	}
	winRules := rules.FilterForOS(loaded, "windows")

	return &Service{
		os:         osAdapter,
		db:         db,
		log:        log,
		matcher:    rules.NewMatcher(osAdapter),
		footprints: footprints.NewDetective(osAdapter, db),
		aiModels:   aimodels.NewManager(osAdapter, db),
		projects:   projects.NewDetector(osAdapter),
		rules:      winRules,
		disabled:   make(map[string]bool),
	}, nil
}

// GetRuleCatalog returns metadata for all loaded detection rules.
func (s *Service) GetRuleCatalog() []RuleSummary {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]RuleSummary, 0, len(s.rules))
	for _, r := range s.rules {
		enabled := r.Enabled && !s.disabled[r.ID]
		out = append(out, RuleSummary{
			ID:          r.ID,
			Version:     r.Version,
			Name:        r.Name,
			AppName:     r.AppName,
			Category:    r.Category,
			RiskTier:    r.RiskTier,
			Description: r.Description,
			Regenerable: r.Regenerable,
			Enabled:     enabled,
		})
	}
	return out
}

// SetRuleEnabled enables or disables an individual rule by ID.
func (s *Service) SetRuleEnabled(ruleID string, enabled bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	found := false
	for _, r := range s.rules {
		if r.ID == ruleID {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("rule %q not found", ruleID)
	}
	if enabled {
		delete(s.disabled, ruleID)
	} else {
		s.disabled[ruleID] = true
	}
	return nil
}

// RunDetection executes rules, app footprints, AI model inventory, and project artifact detection.
func (s *Service) RunDetection(scanID string) (*DetectionReport, error) {
	s.mu.RLock()
	activeRules := make([]rules.Rule, 0, len(s.rules))
	for _, r := range s.rules {
		if r.Enabled && !s.disabled[r.ID] {
			activeRules = append(activeRules, r)
		}
	}
	s.mu.RUnlock()

	matches, conflicts, err := s.matcher.Evaluate(activeRules)
	if err != nil {
		return nil, fmt.Errorf("evaluate rules: %w", err)
	}

	fps, err := s.footprints.Analyze(scanID, matches)
	if err != nil && s.log != nil {
		s.log.Warn("app footprint analysis partial error", "error", err)
	}

	aiInv, err := s.aiModels.Scan(scanID)
	if err != nil && s.log != nil {
		s.log.Warn("ai model scan partial error", "error", err)
	}

	projFindings, err := s.projects.Scan(30)
	if err != nil && s.log != nil {
		s.log.Warn("project lifecycle scan partial error", "error", err)
	}

	var totalCleanable, totalProj int64
	for _, m := range matches {
		totalCleanable += m.SizeBytes
	}
	for _, p := range projFindings {
		totalProj += p.TotalArtifactSize
	}

	report := &DetectionReport{
		GeneratedAt:       time.Now().UTC().Format(time.RFC3339),
		ScanID:            scanID,
		RuleMatches:       matches,
		RuleConflicts:     conflicts,
		AppFootprints:     fps,
		AIModels:          aiInv,
		Projects:          projFindings,
		TotalCleanable:    totalCleanable,
		TotalProjectBytes: totalProj,
	}

	s.mu.Lock()
	s.latest = report
	s.mu.Unlock()

	if s.log != nil {
		s.log.Info("detection completed",
			"rule_matches", len(matches),
			"footprints", len(fps),
			"ai_models", len(aiInv.Assets),
			"projects", len(projFindings),
		)
	}
	return report, nil
}

// GetLatestReport returns the most recent in-memory DetectionReport if available.
func (s *Service) GetLatestReport() *DetectionReport {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.latest
}

// GetMatchesByIDs resolves a list of match_ids against the latest detection report.
func (s *Service) GetMatchesByIDs(matchIDs []string) []rules.RuleMatch {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.latest == nil {
		return nil
	}
	wanted := make(map[string]bool, len(matchIDs))
	for _, id := range matchIDs {
		wanted[id] = true
	}
	var out []rules.RuleMatch
	for _, m := range s.latest.RuleMatches {
		if wanted[m.MatchID] {
			out = append(out, m)
		}
	}
	return out
}

// GetProjectsByIDs resolves a list of project_ids against the latest detection report.
func (s *Service) GetProjectsByIDs(projectIDs []string) []projects.ProjectFinding {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.latest == nil {
		return nil
	}
	wanted := make(map[string]bool, len(projectIDs))
	for _, id := range projectIDs {
		wanted[id] = true
	}
	var out []projects.ProjectFinding
	for _, p := range s.latest.Projects {
		if wanted[p.ProjectID] {
			out = append(out, p)
		}
	}
	return out
}
