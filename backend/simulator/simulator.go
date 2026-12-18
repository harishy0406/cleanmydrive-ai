package simulator

import (
	"path/filepath"
	"strings"

	"cleanmydrive-ai/backend/platform"
	"cleanmydrive-ai/backend/rules"
	"cleanmydrive-ai/backend/safety"
)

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
}

// ImpactNote describes the expected application effect and reversibility of a simulated item.
type ImpactNote struct {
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
	Drives               []DriveSimulation    `json:"drives"`
	EstimatedRecovered   uint64               `json:"estimated_recovered_bytes"`
	ApprovedCount        int                  `json:"approved_count"`
	BlockedCount         int                  `json:"blocked_count"`
	BlockedBytes         uint64               `json:"blocked_bytes"`
	BlockedItems         []safety.BlockedItem `json:"blocked_items"`
	Impacts              []ImpactNote         `json:"impacts"`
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

// Simulate calculates before/after drive usage and application impacts without modifying disk state.
func (s *Simulator) Simulate(candidates []rules.RuleMatch) (SimulationResult, error) {
	drives, err := s.os.ListDrives()
	if err != nil {
		return SimulationResult{}, err
	}

	filtered, err := s.safety.FilterApproved(candidates)
	if err != nil {
		return SimulationResult{}, err
	}

	recoveredByVol := make(map[string]uint64)
	var totalRecovered uint64
	impacts := make([]ImpactNote, 0, len(filtered.Approved))

	for _, m := range filtered.Approved {
		if m.SizeBytes <= 0 {
			continue
		}
		sz := uint64(m.SizeBytes)
		totalRecovered += sz
		vol := strings.ToUpper(filepath.VolumeName(m.Path))
		recoveredByVol[vol] += sz

		ev := safety.ComputeEvidenceScore(m, false)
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
			RuleID:        m.RuleID,
			RuleName:      m.RuleName,
			AppName:       m.AppName,
			SizeBytes:     m.SizeBytes,
			Reversibility: rev,
			Impact:        impactMsg,
			EvidenceScore: ev.Score,
		})
	}

	var blockedBytes uint64
	for _, b := range filtered.Blocked {
		for _, c := range candidates {
			if strings.EqualFold(c.Path, b.Path) && c.SizeBytes > 0 {
				blockedBytes += uint64(c.SizeBytes)
				break
			}
		}
	}

	driveSims := make([]DriveSimulation, 0, len(drives))
	for _, d := range drives {
		vol := strings.ToUpper(filepath.VolumeName(d.DrivePath))
		rec := recoveredByVol[vol]
		if rec > d.UsedBytes {
			rec = d.UsedBytes
		}
		afterUsed := d.UsedBytes - rec
		afterFree := d.AvailableBytes + rec
		if afterFree > d.TotalCapacity {
			afterFree = d.TotalCapacity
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
		})
	}

	return SimulationResult{
		Drives:             driveSims,
		EstimatedRecovered: totalRecovered,
		ApprovedCount:      len(filtered.Approved),
		BlockedCount:       len(filtered.Blocked),
		BlockedBytes:       blockedBytes,
		BlockedItems:       filtered.Blocked,
		Impacts:            impacts,
	}, nil
}
