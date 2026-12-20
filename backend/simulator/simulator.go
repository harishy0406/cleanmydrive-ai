package simulator

import (
	"fmt"
	"path/filepath"
	"strings"

	"cleanmydrive-ai/backend/platform"
	"cleanmydrive-ai/backend/projects"
	"cleanmydrive-ai/backend/rules"
	"cleanmydrive-ai/backend/safety"
)

// RelocationAction models shifting a workload from its current drive to destDrive.
type RelocationAction struct {
	Label      string `json:"label"`
	SourcePath string `json:"source_path"`
	DestDrive  string `json:"dest_drive"`
	SizeBytes  int64  `json:"size_bytes"`
}

// SimulationRequest defines a deterministic What-If scenario (plan §4.3).
type SimulationRequest struct {
	ScenarioLabel    string                    `json:"scenario_label"`
	MinEvidenceScore int                       `json:"min_evidence_score"`
	RuleMatches      []rules.RuleMatch         `json:"rule_matches"`
	Projects         []projects.ProjectFinding `json:"projects"`
	Relocations      []RelocationAction        `json:"relocations"`
}

// DriveSimulation models before/after capacity for a single volume.
type DriveSimulation struct {
	DrivePath      string  `json:"drive_path"`
	VolumeLabel    string  `json:"volume_label"`
	TotalCapacity  uint64  `json:"total_capacity"`
	BeforeUsed     uint64  `json:"before_used"`
	BeforeFree     uint64  `json:"before_free"`
	BeforeUsedPct  float64 `json:"before_used_percent"`
	AfterUsed      uint64  `json:"after_used"`
	AfterFree      uint64  `json:"after_free"`
	AfterUsedPct   float64 `json:"after_used_percent"`
	RecoveredBytes uint64  `json:"recovered_bytes"`
	AddedBytes     uint64  `json:"added_bytes"`
}

// RiskBreakdown summarizes counts and byte totals by safety tier.
type RiskBreakdown struct {
	SafeCount      int    `json:"safe_count"`
	SafeBytes      uint64 `json:"safe_bytes"`
	ReviewCount    int    `json:"review_count"`
	ReviewBytes    uint64 `json:"review_bytes"`
	ProtectedCount int    `json:"protected_count"`
	ProtectedBytes uint64 `json:"protected_bytes"`
}

// ImpactNote describes the expected application effect and reversibility of a simulated item.
type ImpactNote struct {
	ActionType    string `json:"action_type"` // cleanup | project_prune | relocate
	RuleID        string `json:"rule_id"`
	RuleName      string `json:"rule_name"`
	AppName       string `json:"app_name"`
	SizeBytes     int64  `json:"size_bytes"`
	Reversibility string `json:"reversibility"`
	Impact        string `json:"impact"`
	EvidenceScore int    `json:"evidence_score"`
}

// SimulationResult is the deterministic output of a What-If Storage Simulation.
type SimulationResult struct {
	ScenarioLabel      string               `json:"scenario_label"`
	Drives             []DriveSimulation    `json:"drives"`
	EstimatedRecovered uint64               `json:"estimated_recovered_bytes"`
	ShiftedBytes       uint64               `json:"shifted_bytes"`
	ApprovedCount      int                  `json:"approved_count"`
	BlockedCount       int                  `json:"blocked_count"`
	BlockedBytes       uint64               `json:"blocked_bytes"`
	BlockedItems       []safety.BlockedItem `json:"blocked_items"`
	RiskBreakdown      RiskBreakdown        `json:"risk_breakdown"`
	Impacts            []ImpactNote         `json:"impacts"`
}

// Simulator computes deterministic storage outcomes using real drives, rule matches, and safety policies.
type Simulator struct {
	os     platform.OSAdapter
	safety *safety.Engine
}

// NewSimulator constructs a What-If Storage Simulator.
func NewSimulator(osAdapter platform.OSAdapter, safetyEngine *safety.Engine) *Simulator {
	return &Simulator{os: osAdapter, safety: safetyEngine}
}

// Simulate calculates before/after drive usage for rule matches without modifying disk state.
func (s *Simulator) Simulate(candidates []rules.RuleMatch) (SimulationResult, error) {
	return s.SimulateScenario(SimulationRequest{
		ScenarioLabel: "Selected Cleanup Rules",
		RuleMatches:   candidates,
	})
}

// SimulateScenario evaluates rule cleanups, project artifact pruning, and cross-drive relocations.
func (s *Simulator) SimulateScenario(req SimulationRequest) (SimulationResult, error) {
	drives, err := s.os.ListDrives()
	if err != nil {
		return SimulationResult{}, err
	}

	recoveredByVol := make(map[string]uint64)
	addedByVol := make(map[string]uint64)
	var (
		totalRecovered uint64
		totalShifted   uint64
		blockedBytes   uint64
		approvedCount  int
		blockedItems   []safety.BlockedItem
		risk           RiskBreakdown
		impacts        []ImpactNote
	)

	// 1. Evaluate rule-based cleanup candidates.
	if len(req.RuleMatches) > 0 {
		filtered, err := s.safety.FilterApproved(req.RuleMatches)
		if err != nil {
			return SimulationResult{}, err
		}

		for _, b := range filtered.Blocked {
			blockedItems = append(blockedItems, b)
			risk.ProtectedCount++
			for _, c := range req.RuleMatches {
				if strings.EqualFold(c.Path, b.Path) && c.SizeBytes > 0 {
					sz := uint64(c.SizeBytes)
					blockedBytes += sz
					risk.ProtectedBytes += sz
					break
				}
			}
		}

		for _, m := range filtered.Approved {
			if m.SizeBytes <= 0 {
				continue
			}
			ev := safety.ComputeEvidenceScore(m, false)
			if req.MinEvidenceScore > 0 && ev.Score < req.MinEvidenceScore {
				continue
			}
			sz := uint64(m.SizeBytes)
			totalRecovered += sz
			approvedCount++
			vol := strings.ToUpper(filepath.VolumeName(m.Path))
			recoveredByVol[vol] += sz

			if m.RiskTier == rules.RiskSafe {
				risk.SafeCount++
				risk.SafeBytes += sz
			} else {
				risk.ReviewCount++
				risk.ReviewBytes += sz
			}

			rev := "Regenerable"
			if m.CleanupMethod == rules.MethodQuarantine && m.QuarantineSupported {
				rev = "Quarantine (Restorable)"
			} else if m.CleanupMethod == rules.MethodRecycleBin {
				rev = "Windows Recycle Bin"
			} else if m.CleanupMethod == rules.MethodSpecialized {
				rev = "Specialized Action"
			}

			impactMsg := m.Reason
			if len(m.Warnings) > 0 {
				impactMsg = m.Warnings[0]
			}
			impacts = append(impacts, ImpactNote{
				ActionType:    "cleanup",
				RuleID:        m.RuleID,
				RuleName:      m.RuleName,
				AppName:       m.AppName,
				SizeBytes:     m.SizeBytes,
				Reversibility: rev,
				Impact:        impactMsg,
				EvidenceScore: ev.Score,
			})
		}
	}

	// 2. Evaluate project regenerable artifact pruning.
	for _, p := range req.Projects {
		for _, a := range p.Artifacts {
			if a.SizeBytes <= 0 {
				continue
			}
			safe, reason := s.safety.IsArtifactSafe(a.Path)
			if !safe {
				blockedItems = append(blockedItems, safety.BlockedItem{
					Path:   a.Path,
					RuleID: "project-artifact",
					Reason: reason,
				})
				sz := uint64(a.SizeBytes)
				blockedBytes += sz
				risk.ProtectedCount++
				risk.ProtectedBytes += sz
				continue
			}

			sz := uint64(a.SizeBytes)
			totalRecovered += sz
			approvedCount++
			risk.ReviewCount++
			risk.ReviewBytes += sz

			vol := strings.ToUpper(filepath.VolumeName(a.Path))
			recoveredByVol[vol] += sz

			impacts = append(impacts, ImpactNote{
				ActionType:    "project_prune",
				RuleID:        "project-artifact",
				RuleName:      fmt.Sprintf("%s (%s)", p.Name, a.Name),
				AppName:       p.ProjectType,
				SizeBytes:     a.SizeBytes,
				Reversibility: "Quarantine / Regenerable",
				Impact:        "Dependencies or build output will regenerate on next install/build; .git and source remain protected.",
				EvidenceScore: 85,
			})
		}
	}

	// 3. Evaluate cross-drive relocation actions.
	for _, rel := range req.Relocations {
		if rel.SizeBytes <= 0 {
			continue
		}
		srcVol := strings.ToUpper(filepath.VolumeName(rel.SourcePath))
		dstVol := strings.ToUpper(filepath.VolumeName(rel.DestDrive))
		if srcVol == "" || dstVol == "" || srcVol == dstVol {
			continue
		}
		sz := uint64(rel.SizeBytes)
		recoveredByVol[srcVol] += sz
		addedByVol[dstVol] += sz
		totalShifted += sz
		approvedCount++
		risk.ReviewCount++
		risk.ReviewBytes += sz

		impacts = append(impacts, ImpactNote{
			ActionType:    "relocate",
			RuleID:        "relocation",
			RuleName:      rel.Label,
			AppName:       rel.Label,
			SizeBytes:     rel.SizeBytes,
			Reversibility: "Relocation Rollback",
			Impact:        fmt.Sprintf("Moves workload from %s to %s; verify target drive speed and free space.", srcVol, dstVol),
			EvidenceScore: 80,
		})
	}

	// 4. Compute per-drive before/after capacity.
	driveSims := make([]DriveSimulation, 0, len(drives))
	for _, d := range drives {
		vol := strings.ToUpper(filepath.VolumeName(d.DrivePath))
		rec := recoveredByVol[vol]
		add := addedByVol[vol]

		afterUsedSigned := int64(d.UsedBytes) - int64(rec) + int64(add)
		if afterUsedSigned < 0 {
			afterUsedSigned = 0
		}
		afterUsed := uint64(afterUsedSigned)
		if d.TotalCapacity > 0 && afterUsed > d.TotalCapacity {
			afterUsed = d.TotalCapacity
		}

		afterFree := uint64(0)
		if d.TotalCapacity >= afterUsed {
			afterFree = d.TotalCapacity - afterUsed
		}

		afterPct := 0.0
		if d.TotalCapacity > 0 {
			afterPct = (float64(afterUsed) / float64(d.TotalCapacity)) * 100.0
		}

		driveSims = append(driveSims, DriveSimulation{
			DrivePath:      d.DrivePath,
			VolumeLabel:    d.VolumeLabel,
			TotalCapacity:  d.TotalCapacity,
			BeforeUsed:     d.UsedBytes,
			BeforeFree:     d.AvailableBytes,
			BeforeUsedPct:  d.UsedPercent,
			AfterUsed:      afterUsed,
			AfterFree:      afterFree,
			AfterUsedPct:   afterPct,
			RecoveredBytes: rec,
			AddedBytes:     add,
		})
	}

	label := strings.TrimSpace(req.ScenarioLabel)
	if label == "" {
		label = "What-If Simulation"
	}

	return SimulationResult{
		ScenarioLabel:      label,
		Drives:             driveSims,
		EstimatedRecovered: totalRecovered,
		ShiftedBytes:       totalShifted,
		ApprovedCount:      approvedCount,
		BlockedCount:       len(blockedItems),
		BlockedBytes:       blockedBytes,
		BlockedItems:       blockedItems,
		RiskBreakdown:      risk,
		Impacts:            impacts,
	}, nil
}
