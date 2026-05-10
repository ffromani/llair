// SPDX-License-Identifier: Apache-2.0

package store

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

// Entry is a single file reported by Usage in verbose mode.
type Entry struct {
	Path   string
	Size   int64
	Detail string // "active", "orphaned", "unknown", or ""
}

// Category groups a class of occupants of the store.
type Category struct {
	Count       int
	Size        int64
	Reclaimable int64
	Entries     []Entry
}

// Usage summarizes how much disk space the llair store is holding.
type Usage struct {
	// StorePath is an alias for store.ModelsDir()
	StorePath string
	// CachePath is an alias for store.CacheDir()
	CachePath string

	Models   Category
	APICache Category
	Partial  Category
	Orphans  Category

	FSFree  int64
	FSTotal int64
}

func (u Usage) TotalSize() int64 {
	return u.Models.Size + u.APICache.Size + u.Partial.Size + u.Orphans.Size
}

func (u Usage) TotalReclaimable() int64 {
	return u.Models.Reclaimable + u.APICache.Reclaimable + u.Partial.Reclaimable + u.Orphans.Reclaimable
}

// UsageOptions configures Usage collection.
type UsageOptions struct {
	// Filter restricts the scan to a single org or org/repo subtree
	// (e.g. "ggml-org" or "ggml-org/gemma-3-1b-it-GGUF"). Empty means
	// "everything". The filter applies to the Models/Partial/Orphans
	// categories; the API cache is always reported in full.
	Filter string
}

// Usage walks the store and reports disk usage by category.
// Errors from individual file reads are tolerated (skipped); only a
// fatal walk error is returned.
func (s *Store) Usage(opts UsageOptions) (Usage, error) {
	u := Usage{
		StorePath: s.ModelsDir(),
		CachePath: s.CacheDir(),
	}

	if err := collectModels(&u, opts); err != nil {
		return Usage{}, err
	}
	if err := collectCache(&u, opts); err != nil {
		return Usage{}, err
	}
	if err := collectFSStats(&u); err != nil {
		return Usage{}, err
	}
	return u, nil
}

func collectModels(u *Usage, opts UsageOptions) error {
	root := u.StorePath
	if _, err := os.Stat(root); os.IsNotExist(err) {
		return nil
	}

	// Two passes: gather raw files, then classify orphans by
	// cross-referencing .json sidecars against .gguf files in the
	// same directory.
	var (
		ggufPrefixes   = map[string]bool{} // "dir/basename-without-.gguf"
		modelEntries   []fileInfo
		partialEntries []fileInfo
		jsonCandidates []fileInfo
	)

	walkErr := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // skip unreadable entries
		}
		if d.IsDir() {
			return nil
		}
		if !matchesFilter(root, path, opts.Filter) {
			return nil
		}
		info, infoErr := d.Info()
		if infoErr != nil {
			return nil
		}
		name := d.Name()
		size := info.Size()
		dir := filepath.Dir(path)

		switch {
		case strings.HasSuffix(name, ".gguf.part.meta"):
			// Forward-compat with parallel-download resume files
			// (design §v0.4). Count as partial-adjacent; the
			// paired .part drives the lock probe.
			partialEntries = append(partialEntries, fileInfo{path, size, true})
		case strings.HasSuffix(name, ".gguf.part"):
			partialEntries = append(partialEntries, fileInfo{path, size, false})
		case strings.HasSuffix(name, ".gguf"):
			modelEntries = append(modelEntries, fileInfo{path, size, false})
			prefix := strings.TrimSuffix(name, ".gguf")
			ggufPrefixes[filepath.Join(dir, prefix)] = true
		case strings.HasSuffix(name, ".json"):
			jsonCandidates = append(jsonCandidates, fileInfo{path, size, false})
		}
		return nil
	})
	if walkErr != nil {
		return walkErr
	}

	// Models
	for _, m := range modelEntries {
		u.Models.Count++
		u.Models.Size += m.size
		u.Models.Entries = append(u.Models.Entries, Entry{Path: m.path, Size: m.size})
	}

	// Partial — probe flock to decide reclaimable
	for _, p := range partialEntries {
		probeTarget := p.path
		if p.isMeta {
			// .part.meta is reclaimable iff the paired .part is orphaned
			probeTarget = strings.TrimSuffix(p.path, ".meta")
		} else {
			u.Partial.Count++
		}
		u.Partial.Size += p.size

		active, known := ProbePartLock(probeTarget)
		detail := "orphaned"
		switch {
		case active:
			detail = "active"
		case !known:
			detail = "unknown"
		}
		if detail == "orphaned" {
			u.Partial.Reclaimable += p.size
		}
		u.Partial.Entries = append(u.Partial.Entries, Entry{
			Path: p.path, Size: p.size, Detail: detail,
		})
	}

	// Orphan sidecars
	for _, j := range jsonCandidates {
		name := filepath.Base(j.path)
		prefix := strings.TrimSuffix(name, ".json")
		key := filepath.Join(filepath.Dir(j.path), prefix)
		if ggufPrefixes[key] {
			continue
		}
		u.Orphans.Count++
		u.Orphans.Size += j.size
		u.Orphans.Reclaimable += j.size
		u.Orphans.Entries = append(u.Orphans.Entries, Entry{
			Path: j.path, Size: j.size, Detail: "orphaned",
		})
	}

	return nil
}

func collectCache(u *Usage, opts UsageOptions) error {
	dir := u.CachePath
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return nil
	}
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		info, infoErr := d.Info()
		if infoErr != nil {
			return nil
		}
		size := info.Size()
		u.APICache.Size += size
		u.APICache.Reclaimable += size
		u.APICache.Entries = append(u.APICache.Entries, Entry{Path: path, Size: size})
		return nil
	})

}

func collectFSStats(u *Usage) error {
	// Walk up to find an existing directory — the models dir may not
	// yet exist on a fresh install.
	dir := u.StorePath
	for {
		info, err := os.Stat(dir)
		if err == nil && info.IsDir() {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			// reached the /
			return nil
		}
		dir = parent
	}
	var stat unix.Statfs_t
	if err := unix.Statfs(dir, &stat); err != nil {
		return err
	}
	u.FSFree = int64(stat.Bavail) * int64(stat.Bsize)
	u.FSTotal = int64(stat.Blocks) * int64(stat.Bsize)
	return nil
}

func matchesFilter(root, path, filter string) bool {
	if filter == "" {
		return true
	}
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	rel = filepath.ToSlash(rel)
	filter = filepath.ToSlash(strings.Trim(filter, "/"))
	return rel == filter || strings.HasPrefix(rel, filter+"/")
}

type fileInfo struct {
	path   string
	size   int64
	isMeta bool
}
