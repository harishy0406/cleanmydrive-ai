package twin

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"path/filepath"
	"strings"
	"time"

	"cleanmydrive-ai/backend/analyzer"
	"cleanmydrive-ai/backend/database"
	"cleanmydrive-ai/backend/platform"
)

// TwinNode represents an entity in the live Storage Digital Twin graph.
type TwinNode struct {
	NodeID    string            `json:"node_id"`
	NodeType  string            `json:"node_type"` // drive | app | cache | project | artifact | ai_model | ai_runtime
	Label     string            `json:"label"`
	Path      string            `json:"path"`
	SizeBytes int64             `json:"size_bytes"`
	Metadata  map[string]string `json:"metadata"`
	UpdatedAt string            `json:"updated_at"`
}

// TwinEdge represents a relationship connecting two Storage Digital Twin nodes.
type TwinEdge struct {
	EdgeID       string `json:"edge_id"`
	SourceNodeID string `json:"source_node_id"`
	TargetNodeID string `json:"target_node_id"`
	RelationType string `json:"relation_type"` // installed_on | owns_cache | hosts_project | stores_artifacts | stores_model | depends_on_model
}

// TwinGraph bundles the full live Storage Digital Twin topology.
type TwinGraph struct {
	Nodes     []TwinNode `json:"nodes"`
	Edges     []TwinEdge `json:"edges"`
	UpdatedAt string     `json:"updated_at"`
}

// Builder constructs and persists the live Storage Digital Twin graph in SQLite.
type Builder struct {
	os platform.OSAdapter
	db *database.DB
}

// NewBuilder constructs a Storage Digital Twin Builder.
func NewBuilder(osAdapter platform.OSAdapter, db *database.DB) *Builder {
	return &Builder{os: osAdapter, db: db}
}

// Build constructs the graph from discovered drives and latest detection report and persists it.
func (b *Builder) Build(report *analyzer.DetectionReport) (TwinGraph, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	nodesByID := make(map[string]TwinNode)
	edgesByID := make(map[string]TwinEdge)

	addNode := func(n TwinNode) string {
		if n.Metadata == nil {
			n.Metadata = map[string]string{}
		}
		n.UpdatedAt = now
		nodesByID[n.NodeID] = n
		return n.NodeID
	}

	addEdge := func(src, dst, rel string) {
		if src == "" || dst == "" {
			return
		}
		eid := hashID("e", src+"|"+dst+"|"+rel)
		edgesByID[eid] = TwinEdge{
			EdgeID:       eid,
			SourceNodeID: src,
			TargetNodeID: dst,
			RelationType: rel,
		}
	}

	driveNodeByVol := make(map[string]string)
	if b.os != nil {
		if drives, err := b.os.ListDrives(); err == nil {
			for _, d := range drives {
				id := hashID("drv", d.DrivePath)
				label := d.DrivePath
				if d.VolumeLabel != "" {
					label = d.DrivePath + " (" + d.VolumeLabel + ")"
				}
				addNode(TwinNode{
					NodeID:    id,
					NodeType:  "drive",
					Label:     label,
					Path:      d.DrivePath,
					SizeBytes: int64(d.UsedBytes),
					Metadata: map[string]string{
						"filesystem": d.FilesystemType,
						"free_bytes": int64Str(int64(d.AvailableBytes)),
					},
				})
				vol := strings.ToUpper(filepath.VolumeName(d.DrivePath))
				driveNodeByVol[vol] = id
			}
		}
	}

	findDriveNode := func(p string) string {
		vol := strings.ToUpper(filepath.VolumeName(p))
		return driveNodeByVol[vol]
	}

	if report != nil {
		// Apps -> Components/Caches
		for i, fp := range report.AppFootprints {
			if i >= 12 {
				break
			}
			appNodeID := hashID("app", fp.AppID)
			addNode(TwinNode{
				NodeID:    appNodeID,
				NodeType:  "app",
				Label:     fp.AppName,
				Path:      fp.InstallPath,
				SizeBytes: fp.TotalBytes,
				Metadata: map[string]string{
					"cleanable_bytes": int64Str(fp.CleanableBytes),
				},
			})

			// Link app to drive of install path or first component.
			hostPath := fp.InstallPath
			if hostPath == "" && len(fp.Components) > 0 {
				hostPath = fp.Components[0].Path
			}
			if drvID := findDriveNode(hostPath); drvID != "" {
				addEdge(drvID, appNodeID, "installed_on")
			}

			for j, comp := range fp.Components {
				if j >= 4 {
					break
				}
				cid := hashID("cmp", comp.Path+"|"+comp.Label)
				addNode(TwinNode{
					NodeID:    cid,
					NodeType:  "cache",
					Label:     comp.Label,
					Path:      comp.Path,
					SizeBytes: comp.SizeBytes,
					Metadata: map[string]string{
						"risk_tier": comp.RiskTier,
						"kind":      string(comp.Kind),
					},
				})
				addEdge(appNodeID, cid, "owns_cache")
			}
		}

		// Projects -> Regenerable Artifacts
		for i, proj := range report.Projects {
			if i >= 10 {
				break
			}
			pid := hashID("proj", proj.Path)
			addNode(TwinNode{
				NodeID:    pid,
				NodeType:  "project",
				Label:     proj.Name,
				Path:      proj.Path,
				SizeBytes: proj.TotalArtifactSize,
				Metadata: map[string]string{
					"type":          proj.ProjectType,
					"inactive_days": int64Str(int64(proj.InactiveDays)),
				},
			})
			if drvID := findDriveNode(proj.Path); drvID != "" {
				addEdge(drvID, pid, "hosts_project")
			}
			for j, art := range proj.Artifacts {
				if j >= 3 {
					break
				}
				aid := hashID("art", art.Path)
				addNode(TwinNode{
					NodeID:    aid,
					NodeType:  "artifact",
					Label:     art.Name,
					Path:      art.Path,
					SizeBytes: art.SizeBytes,
					Metadata:  map[string]string{"kind": art.Kind},
				})
				addEdge(pid, aid, "stores_artifacts")
			}
		}

		// AI Models -> Dependent Runtimes
		for i, m := range report.AIModels.Assets {
			if i >= 10 {
				break
			}
			mid := hashID("mdl", m.Path)
			addNode(TwinNode{
				NodeID:    mid,
				NodeType:  "ai_model",
				Label:     m.ModelName,
				Path:      m.Path,
				SizeBytes: m.SizeBytes,
				Metadata:  map[string]string{"runtime": m.Runtime},
			})
			if drvID := findDriveNode(m.Path); drvID != "" {
				addEdge(drvID, mid, "stores_model")
			}
			for _, app := range m.DependentApps {
				rid := hashID("rt", app)
				addNode(TwinNode{
					NodeID:   rid,
					NodeType: "ai_runtime",
					Label:    app,
					Metadata: map[string]string{"role": "runtime"},
				})
				addEdge(rid, mid, "depends_on_model")
			}
		}
	}

	graph := TwinGraph{
		Nodes:     make([]TwinNode, 0, len(nodesByID)),
		Edges:     make([]TwinEdge, 0, len(edgesByID)),
		UpdatedAt: now,
	}
	for _, n := range nodesByID {
		graph.Nodes = append(graph.Nodes, n)
	}
	for _, e := range edgesByID {
		graph.Edges = append(graph.Edges, e)
	}

	if b.db != nil {
		_ = b.persist(graph)
	}
	return graph, nil
}

func (b *Builder) persist(graph TwinGraph) error {
	tx, err := b.db.SQL().Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	_, _ = tx.Exec(`DELETE FROM twin_edges`)
	_, _ = tx.Exec(`DELETE FROM twin_nodes`)

	nodeStmt, err := tx.Prepare(`
		INSERT INTO twin_nodes (node_id, node_type, label, path, size_bytes, metadata_json, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer nodeStmt.Close()

	for _, n := range graph.Nodes {
		metaJSON, _ := json.Marshal(n.Metadata)
		if _, err := nodeStmt.Exec(n.NodeID, n.NodeType, n.Label, n.Path, n.SizeBytes, string(metaJSON), n.UpdatedAt); err != nil {
			return err
		}
	}

	edgeStmt, err := tx.Prepare(`
		INSERT INTO twin_edges (edge_id, source_node_id, target_node_id, relation_type)
		VALUES (?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer edgeStmt.Close()

	for _, e := range graph.Edges {
		if _, err := edgeStmt.Exec(e.EdgeID, e.SourceNodeID, e.TargetNodeID, e.RelationType); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func hashID(prefix, key string) string {
	h := sha1.Sum([]byte(prefix + "|" + strings.ToLower(key)))
	return prefix + "_" + hex.EncodeToString(h[:8])
}

func int64Str(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
