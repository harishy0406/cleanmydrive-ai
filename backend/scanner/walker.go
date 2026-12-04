package scanner

import (
	"container/heap"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"cleanmydrive-ai/backend/platform"
)

// WalkResult holds the complete in-memory output of a filesystem walk.
type WalkResult struct {
	Nodes             []DirNode
	LargestFiles      []LargeFileEntry
	FilesScanned      int64
	DirsScanned       int64
	TotalBytes        int64
	InaccessibleCount int64
	DurationMs        int64
	Cancelled         bool
}

type rawDirNode struct {
	path           string
	parentPath     string
	name           string
	ownSizeBytes   int64
	ownFileCount   int64
	ownDirCount    int64
	lastModified   time.Time
	extensions     map[string]int64
	hasGitMarker   bool
	isReparsePoint bool
	incomplete     bool
	isEmptyLeaf    bool
	children       []string
}

type largeFileHeap []LargeFileEntry

func (h largeFileHeap) Len() int           { return len(h) }
func (h largeFileHeap) Less(i, j int) bool { return h[i].SizeBytes < h[j].SizeBytes }
func (h largeFileHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *largeFileHeap) Push(x any)        { *h = append(*h, x.(LargeFileEntry)) }
func (h *largeFileHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

// Walker traverses directories concurrently with reparse-point guards, exclusions,
// permission-error tolerance, and context cancellation.
type Walker struct {
	os platform.OSAdapter
}

// NewWalker creates a Walker backed by an OSAdapter.
func NewWalker(osAdapter platform.OSAdapter) *Walker {
	return &Walker{os: osAdapter}
}

// Walk scans all configured root directories and returns aggregated DirNodes and largest files.
func (w *Walker) Walk(ctx context.Context, opts WalkOptions) (WalkResult, error) {
	started := time.Now()
	concurrency := opts.Concurrency
	if concurrency < 1 {
		concurrency = 4
	}
	maxLarge := opts.MaxLargeFiles
	if maxLarge <= 0 {
		maxLarge = 100
	}
	progressEvery := opts.ProgressEvery
	if progressEvery <= 0 {
		progressEvery = 100 * time.Millisecond
	}

	exclusions := normalizeExclusions(opts.Exclusions)
	roots := cleanRoots(opts.Roots)

	var (
		mu         sync.Mutex
		nodesByKey = make(map[string]*rawDirNode, 1024)
		lfHeap     = &largeFileHeap{}
	)
	heap.Init(lfHeap)

	var (
		filesScanned      atomic.Int64
		dirsScanned       atomic.Int64
		bytesScanned      atomic.Int64
		inaccessibleCount atomic.Int64
		currentPathVal    atomic.Value
	)
	currentPathVal.Store("")

	// Dynamic work queue with WaitGroup tracking pending directories.
	type job struct {
		path       string
		parentPath string
	}
	var pendingWG sync.WaitGroup
	queueMu := sync.Mutex{}
	queue := make([]job, 0, 256)
	queueCond := sync.NewCond(&queueMu)
	closed := false

	enqueue := func(j job) {
		pendingWG.Add(1)
		queueMu.Lock()
		queue = append(queue, j)
		queueCond.Signal()
		queueMu.Unlock()
	}

	// Seed roots
	for _, r := range roots {
		if isExcluded(r, exclusions) {
			continue
		}
		if info, err := os.Lstat(r); err != nil || !info.IsDir() {
			inaccessibleCount.Add(1)
			continue
		}
		enqueue(job{path: r, parentPath: ""})
	}

	// Progress ticker goroutine
	stopProgress := make(chan struct{})
	if opts.OnProgress != nil {
		go func() {
			ticker := time.NewTicker(progressEvery)
			defer ticker.Stop()
			for {
				select {
				case <-stopProgress:
					return
				case <-ctx.Done():
					return
				case <-ticker.C:
					cur, _ := currentPathVal.Load().(string)
					opts.OnProgress(ScanProgress{
						ScanID:            opts.ScanID,
						CurrentPath:       cur,
						FilesScanned:      filesScanned.Load(),
						DirsScanned:       dirsScanned.Load(),
						BytesScanned:      bytesScanned.Load(),
						InaccessibleCount: inaccessibleCount.Load(),
						ElapsedMs:         time.Since(started).Milliseconds(),
					})
				}
			}
		}()
	}

	processDir := func(j job) {
		defer pendingWG.Done()
		if ctx.Err() != nil {
			return
		}

		currentPathVal.Store(j.path)
		dirsScanned.Add(1)

		node := &rawDirNode{
			path:       j.path,
			parentPath: j.parentPath,
			name:       dirDisplayName(j.path),
			extensions: make(map[string]int64),
		}

		if info, err := os.Lstat(j.path); err == nil {
			node.lastModified = info.ModTime()
		}

		// Guard against Windows junctions / symlinks at the directory itself.
		if isReparse := w.checkReparsePoint(j.path); isReparse {
			node.isReparsePoint = true
			mu.Lock()
			nodesByKey[pathKey(j.path)] = node
			mu.Unlock()
			return
		}

		entries, err := os.ReadDir(j.path)
		if err != nil {
			node.incomplete = true
			inaccessibleCount.Add(1)
			mu.Lock()
			nodesByKey[pathKey(j.path)] = node
			mu.Unlock()
			return
		}

		if len(entries) == 0 {
			node.isEmptyLeaf = true
		}

		var localLargeFiles []LargeFileEntry
		var childJobs []job

		for _, entry := range entries {
			if ctx.Err() != nil {
				node.incomplete = true
				break
			}

			name := entry.Name()
			fullPath := filepath.Join(j.path, name)

			if name == ".git" {
				node.hasGitMarker = true
			}

			if entry.Type()&os.ModeSymlink != 0 {
				// Never follow symlinks.
				continue
			}

			if entry.IsDir() {
				if isExcluded(fullPath, exclusions) {
					continue
				}
				if w.checkReparsePoint(fullPath) {
					// Record junction/reparse point without recursing.
					continue
				}
				node.ownDirCount++
				node.children = append(node.children, pathKey(fullPath))
				childJobs = append(childJobs, job{path: fullPath, parentPath: j.path})
				continue
			}

			info, err := entry.Info()
			if err != nil {
				node.incomplete = true
				inaccessibleCount.Add(1)
				continue
			}

			size := info.Size()
			node.ownSizeBytes += size
			node.ownFileCount++
			if info.ModTime().After(node.lastModified) {
				node.lastModified = info.ModTime()
			}

			ext := strings.ToLower(filepath.Ext(name))
			if ext == "" {
				ext = "(no ext)"
			}
			node.extensions[ext] += size

			filesScanned.Add(1)
			bytesScanned.Add(size)

			if size > 0 {
				localLargeFiles = append(localLargeFiles, LargeFileEntry{
					FileID:       makeID(opts.ScanID, fullPath),
					ScanID:       opts.ScanID,
					Path:         fullPath,
					Name:         name,
					SizeBytes:    size,
					Extension:    ext,
					LastModified: info.ModTime().UTC().Format(time.RFC3339),
				})
			}
		}

		mu.Lock()
		nodesByKey[pathKey(j.path)] = node
		for _, lf := range localLargeFiles {
			if lfHeap.Len() < maxLarge {
				heap.Push(lfHeap, lf)
			} else if (*lfHeap)[0].SizeBytes < lf.SizeBytes {
				heap.Pop(lfHeap)
				heap.Push(lfHeap, lf)
			}
		}
		mu.Unlock()

		for _, cj := range childJobs {
			if ctx.Err() != nil {
				break
			}
			enqueue(cj)
		}
	}

	var workersWG sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		workersWG.Add(1)
		go func() {
			defer workersWG.Done()
			for {
				queueMu.Lock()
				for len(queue) == 0 && !closed {
					queueCond.Wait()
				}
				if len(queue) == 0 && closed {
					queueMu.Unlock()
					return
				}
				j := queue[len(queue)-1]
				queue = queue[:len(queue)-1]
				queueMu.Unlock()

				processDir(j)
			}
		}()
	}

	// Wait for all enqueued directories to complete (or exit on cancellation).
	doneWait := make(chan struct{})
	go func() {
		pendingWG.Wait()
		close(doneWait)
	}()

	select {
	case <-doneWait:
	case <-ctx.Done():
		// Drain remaining queued jobs cleanly so pendingWG reaches 0.
		queueMu.Lock()
		drained := len(queue)
		queue = nil
		queueMu.Unlock()
		for i := 0; i < drained; i++ {
			pendingWG.Done()
		}
		<-doneWait
	}

	queueMu.Lock()
	closed = true
	queueCond.Broadcast()
	queueMu.Unlock()
	workersWG.Wait()
	close(stopProgress)

	cancelled := ctx.Err() != nil
	if opts.OnProgress != nil {
		cur, _ := currentPathVal.Load().(string)
		opts.OnProgress(ScanProgress{
			ScanID:            opts.ScanID,
			CurrentPath:       cur,
			FilesScanned:      filesScanned.Load(),
			DirsScanned:       dirsScanned.Load(),
			BytesScanned:      bytesScanned.Load(),
			InaccessibleCount: inaccessibleCount.Load(),
			ElapsedMs:         time.Since(started).Milliseconds(),
		})
	}

	dirNodes, rootTotalBytes := aggregateNodes(opts.ScanID, roots, nodesByKey)

	largest := make([]LargeFileEntry, lfHeap.Len())
	for i := len(largest) - 1; i >= 0; i-- {
		largest[i] = heap.Pop(lfHeap).(LargeFileEntry)
	}

	return WalkResult{
		Nodes:             dirNodes,
		LargestFiles:      largest,
		FilesScanned:      filesScanned.Load(),
		DirsScanned:       dirsScanned.Load(),
		TotalBytes:        rootTotalBytes,
		InaccessibleCount: inaccessibleCount.Load(),
		DurationMs:        time.Since(started).Milliseconds(),
		Cancelled:         cancelled,
	}, nil
}

func (w *Walker) checkReparsePoint(path string) bool {
	if w.os != nil {
		isRP, err := w.os.IsReparsePoint(path)
		if err == nil && isRP {
			return true
		}
	}
	info, err := os.Lstat(path)
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeSymlink != 0
}

type aggStats struct {
	sizeBytes   int64
	fileCount   int64
	dirCount    int64
	emptyDirs   int64
	incomplete  bool
	latestMod   time.Time
	extensions  map[string]int64
}

func aggregateNodes(scanID string, roots []string, nodesByKey map[string]*rawDirNode) ([]DirNode, int64) {
	memo := make(map[string]aggStats, len(nodesByKey))
	visiting := make(map[string]bool)

	var compute func(key string) aggStats
	compute = func(key string) aggStats {
		if st, ok := memo[key]; ok {
			return st
		}
		raw, ok := nodesByKey[key]
		if !ok || visiting[key] {
			return aggStats{}
		}
		visiting[key] = true
		defer delete(visiting, key)

		st := aggStats{
			sizeBytes:  raw.ownSizeBytes,
			fileCount:  raw.ownFileCount,
			dirCount:   raw.ownDirCount,
			incomplete: raw.incomplete,
			latestMod:  raw.lastModified,
			extensions: make(map[string]int64, len(raw.extensions)),
		}
		if raw.isEmptyLeaf {
			st.emptyDirs = 1
		}
		for k, v := range raw.extensions {
			st.extensions[k] += v
		}

		for _, childKey := range raw.children {
			cst := compute(childKey)
			st.sizeBytes += cst.sizeBytes
			st.fileCount += cst.fileCount
			st.dirCount += cst.dirCount
			st.emptyDirs += cst.emptyDirs
			if cst.incomplete {
				st.incomplete = true
			}
			if cst.latestMod.After(st.latestMod) {
				st.latestMod = cst.latestMod
			}
			for ext, sz := range cst.extensions {
				st.extensions[ext] += sz
			}
		}

		memo[key] = st
		return st
	}

	for key := range nodesByKey {
		compute(key)
	}

	var totalRootBytes int64
	rootSet := make(map[string]bool, len(roots))
	for _, r := range roots {
		rk := pathKey(r)
		rootSet[rk] = true
		if st, ok := memo[rk]; ok {
			totalRootBytes += st.sizeBytes
		}
	}

	out := make([]DirNode, 0, len(nodesByKey))
	for key, raw := range nodesByKey {
		st := memo[key]
		status := StatusMeasured
		if st.incomplete {
			status = StatusIncomplete
		}
		modStr := ""
		if !st.latestMod.IsZero() {
			modStr = st.latestMod.UTC().Format(time.RFC3339)
		}
		out = append(out, DirNode{
			ResultID:       makeID(scanID, raw.path),
			ScanID:         scanID,
			ParentPath:     raw.parentPath,
			Path:           raw.path,
			Name:           raw.name,
			SizeBytes:      st.sizeBytes,
			OwnSizeBytes:   raw.ownSizeBytes,
			FileCount:      st.fileCount,
			DirCount:       st.dirCount,
			LastModified:   modStr,
			Extensions:     topExtensions(st.extensions, 15),
			EmptyDirsCount: st.emptyDirs,
			HasGitMarker:   raw.hasGitMarker,
			IsReparsePoint: raw.isReparsePoint,
			ScanStatus:     status,
		})
	}

	sort.Slice(out, func(i, j int) bool {
		return out[i].SizeBytes > out[j].SizeBytes
	})
	return out, totalRootBytes
}

func topExtensions(m map[string]int64, limit int) map[string]int64 {
	if len(m) <= limit {
		return m
	}
	type kv struct {
		k string
		v int64
	}
	pairs := make([]kv, 0, len(m))
	for k, v := range m {
		pairs = append(pairs, kv{k, v})
	}
	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].v > pairs[j].v
	})
	out := make(map[string]int64, limit)
	for i := 0; i < limit; i++ {
		out[pairs[i].k] = pairs[i].v
	}
	return out
}

func normalizeExclusions(paths []string) []string {
	out := make([]string, 0, len(paths))
	for _, p := range paths {
		trimmed := strings.TrimSpace(p)
		if trimmed == "" {
			continue
		}
		out = append(out, strings.ToLower(filepath.Clean(trimmed)))
	}
	return out
}

func isExcluded(path string, exclusions []string) bool {
	if len(exclusions) == 0 {
		return false
	}
	norm := strings.ToLower(filepath.Clean(path))
	for _, ex := range exclusions {
		if norm == ex || strings.HasPrefix(norm, ex+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

func cleanRoots(roots []string) []string {
	seen := make(map[string]bool, len(roots))
	out := make([]string, 0, len(roots))
	for _, r := range roots {
		trimmed := strings.TrimSpace(r)
		if trimmed == "" {
			continue
		}
		cleaned := filepath.Clean(trimmed)
		key := pathKey(cleaned)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, cleaned)
	}
	return out
}

func pathKey(p string) string {
	return strings.ToLower(filepath.Clean(p))
}

func dirDisplayName(p string) string {
	cleaned := filepath.Clean(p)
	base := filepath.Base(cleaned)
	if base == "." || base == string(filepath.Separator) || base == "" {
		return cleaned
	}
	return base
}

func makeID(scanID, path string) string {
	h := sha1.Sum([]byte(scanID + "|" + strings.ToLower(filepath.Clean(path))))
	return hex.EncodeToString(h[:12])
}
