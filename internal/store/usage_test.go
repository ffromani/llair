// SPDX-License-Identifier: Apache-2.0

package store

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, path string, size int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestUsageEmpty(t *testing.T) {
	st := setupTestStore(t)
	u, err := st.Usage(UsageOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if u.Models.Count != 0 || u.Models.Size != 0 {
		t.Errorf("models = %+v, want zero", u.Models)
	}
	if u.Partial.Count != 0 || u.Orphans.Count != 0 {
		t.Errorf("partial/orphans should be zero, got %+v / %+v", u.Partial, u.Orphans)
	}
}

func TestUsageCountsModels(t *testing.T) {
	st := setupTestStore(t)
	createTestModel(t, st, "org1", "repo1", "a.gguf", 100)
	createTestModel(t, st, "org1", "repo1", "b.gguf", 200)
	createTestModel(t, st, "org2", "repo2", "c.gguf", 300)

	u, err := st.Usage(UsageOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if u.Models.Count != 3 {
		t.Errorf("Models.Count = %d, want 3", u.Models.Count)
	}
	if u.Models.Size != 600 {
		t.Errorf("Models.Size = %d, want 600", u.Models.Size)
	}
	if u.Models.Reclaimable != 0 {
		t.Errorf("Models.Reclaimable = %d, want 0", u.Models.Reclaimable)
	}
}

func TestUsagePairedSidecarIsNotOrphan(t *testing.T) {
	st := setupTestStore(t)
	createTestModel(t, st, "org", "repo", "model.gguf", 100)
	writeFile(t, filepath.Join(st.ModelsDir(), "org", "repo", "model.json"), 42)

	u, err := st.Usage(UsageOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if u.Orphans.Count != 0 {
		t.Errorf("Orphans.Count = %d, want 0 (paired sidecar is not an orphan)", u.Orphans.Count)
	}
}

func TestUsageOrphanedSidecar(t *testing.T) {
	st := setupTestStore(t)
	writeFile(t, filepath.Join(st.ModelsDir(), "org", "repo", "ghost.json"), 42)

	u, err := st.Usage(UsageOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if u.Orphans.Count != 1 {
		t.Errorf("Orphans.Count = %d, want 1", u.Orphans.Count)
	}
	if u.Orphans.Reclaimable != 42 {
		t.Errorf("Orphans.Reclaimable = %d, want 42", u.Orphans.Reclaimable)
	}
}

func TestUsageOrphanedPartialIsReclaimable(t *testing.T) {
	st := setupTestStore(t)
	writeFile(t, filepath.Join(st.ModelsDir(), "org", "repo", "foo.gguf.part"), 1000)

	u, err := st.Usage(UsageOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if u.Partial.Count != 1 {
		t.Errorf("Partial.Count = %d, want 1", u.Partial.Count)
	}
	if u.Partial.Size != 1000 {
		t.Errorf("Partial.Size = %d, want 1000", u.Partial.Size)
	}
	if u.Partial.Reclaimable != 1000 {
		t.Errorf("Partial.Reclaimable = %d, want 1000 (no one holds the lock)", u.Partial.Reclaimable)
	}
}

func TestUsageActivePartialIsNotReclaimable(t *testing.T) {
	st := setupTestStore(t)
	partPath := filepath.Join(st.ModelsDir(), "org", "repo", "foo.gguf.part")
	writeFile(t, partPath, 1000)

	holder, err := os.OpenFile(partPath, os.O_RDWR, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Close()
	if err := TryLock(holder); err != nil {
		t.Fatal(err)
	}

	u, err := st.Usage(UsageOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if u.Partial.Count != 1 {
		t.Errorf("Partial.Count = %d, want 1", u.Partial.Count)
	}
	if u.Partial.Reclaimable != 0 {
		t.Errorf("Partial.Reclaimable = %d, want 0 (lock is held → active)", u.Partial.Reclaimable)
	}
	if len(u.Partial.Entries) != 1 || u.Partial.Entries[0].Detail != "active" {
		t.Errorf("expected one active partial entry, got %+v", u.Partial.Entries)
	}
}

func TestUsageCacheDir(t *testing.T) {
	st := setupTestStore(t)
	cache := st.CacheDir()
	writeFile(t, filepath.Join(cache, "a"), 100)
	writeFile(t, filepath.Join(cache, "sub", "b"), 200)

	u, err := st.Usage(UsageOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if u.APICache.Size != 300 {
		t.Errorf("APICache.Size = %d, want 300", u.APICache.Size)
	}
	if u.APICache.Reclaimable != 300 {
		t.Errorf("APICache.Reclaimable = %d, want 300", u.APICache.Reclaimable)
	}
}

func TestUsageFilterByOrg(t *testing.T) {
	st := setupTestStore(t)
	createTestModel(t, st, "keep", "r", "a.gguf", 100)
	createTestModel(t, st, "drop", "r", "b.gguf", 200)

	u, err := st.Usage(UsageOptions{Filter: "keep"})
	if err != nil {
		t.Fatal(err)
	}
	if u.Models.Count != 1 || u.Models.Size != 100 {
		t.Errorf("filter=keep: got count=%d size=%d, want 1/100", u.Models.Count, u.Models.Size)
	}
}

func TestUsageFilterByOrgRepo(t *testing.T) {
	st := setupTestStore(t)
	createTestModel(t, st, "o", "keep", "a.gguf", 100)
	createTestModel(t, st, "o", "drop", "b.gguf", 200)

	u, err := st.Usage(UsageOptions{Filter: "o/keep"})
	if err != nil {
		t.Fatal(err)
	}
	if u.Models.Count != 1 || u.Models.Size != 100 {
		t.Errorf("filter=o/keep: got count=%d size=%d, want 1/100", u.Models.Count, u.Models.Size)
	}
}

func TestUsageVerboseEntries(t *testing.T) {
	st := setupTestStore(t)
	createTestModel(t, st, "org", "repo", "a.gguf", 100)
	createTestModel(t, st, "org", "repo", "b.gguf", 200)

	u, err := st.Usage(UsageOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(u.Models.Entries) != 2 {
		t.Errorf("got %d model entries, want 2", len(u.Models.Entries))
	}
}

func TestUsagePopulatesStorePath(t *testing.T) {
	st := setupTestStore(t)
	u, err := st.Usage(UsageOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if u.StorePath != st.ModelsDir() {
		t.Errorf("StorePath = %q, want %q", u.StorePath, st.ModelsDir())
	}
}

func TestUsageReportsFilesystemStats(t *testing.T) {
	st := setupTestStore(t)
	u, err := st.Usage(UsageOptions{})
	if err != nil {
		t.Fatal(err)
	}
	// t.TempDir() lives on a real filesystem — stats should be non-zero.
	if u.FSTotal <= 0 {
		t.Errorf("FSTotal = %d, want > 0", u.FSTotal)
	}
}
