// SPDX-License-Identifier: Apache-2.0

package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func setupTestStore(t *testing.T) *Store {
	t.Helper()
	st := New(t.TempDir())
	_, err := st.EnsureCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func createTestModel(t *testing.T, st *Store, org, repo, file string, size int) {
	t.Helper()
	dir, err := st.EnsureModelDir(org, repo)
	if err != nil {
		t.Fatal(err)
	}
	data := make([]byte, size)
	if err := os.WriteFile(filepath.Join(dir, file), data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestListEmpty(t *testing.T) {
	st := setupTestStore(t)
	models, err := st.List()
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}
	if len(models) != 0 {
		t.Errorf("List() returned %d models, want 0", len(models))
	}
}

func TestListNonExistentDir(t *testing.T) {
	st := New("/nonexistent/path")
	models, err := st.List()
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}
	if models != nil {
		t.Errorf("List() = %v, want nil", models)
	}
}

func TestListModels(t *testing.T) {
	st := setupTestStore(t)
	createTestModel(t, st, "org1", "repo1", "model-q4.gguf", 1000)
	createTestModel(t, st, "org1", "repo1", "model-q8.gguf", 2000)
	createTestModel(t, st, "org2", "repo2", "other.gguf", 500)

	models, err := st.List()
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}
	if len(models) != 3 {
		t.Fatalf("List() returned %d models, want 3", len(models))
	}

	// Verify fields
	found := map[string]bool{}
	for _, m := range models {
		key := m.Org + "/" + m.Repo + "/" + m.File
		found[key] = true
		if m.Path == "" {
			t.Errorf("model %s has empty path", key)
		}
	}

	for _, want := range []string{"org1/repo1/model-q4.gguf", "org1/repo1/model-q8.gguf", "org2/repo2/other.gguf"} {
		if !found[want] {
			t.Errorf("missing model %s", want)
		}
	}
}

func TestListIgnoresNonGGUF(t *testing.T) {
	st := setupTestStore(t)
	createTestModel(t, st, "org", "repo", "model.gguf", 100)

	// Create a non-gguf file
	dir := filepath.Join(st.modelsDir, "org", "repo")
	os.WriteFile(filepath.Join(dir, "metadata.json"), []byte("{}"), 0o644)

	models, err := st.List()
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}
	if len(models) != 1 {
		t.Errorf("List() returned %d models, want 1 (should ignore non-gguf)", len(models))
	}
}

func TestListIgnoresPartFiles(t *testing.T) {
	st := setupTestStore(t)
	createTestModel(t, st, "org", "repo", "model.gguf", 100)

	// Create a .part file (in-progress download)
	dir := filepath.Join(st.modelsDir, "org", "repo")
	os.WriteFile(filepath.Join(dir, "model2.gguf.part"), []byte("partial"), 0o644)

	models, err := st.List()
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}
	if len(models) != 1 {
		t.Errorf("List() returned %d models, want 1 (should ignore .part files)", len(models))
	}
}

func TestEnsureModelDir(t *testing.T) {
	st := setupTestStore(t)
	dir, err := st.EnsureModelDir("myorg", "myrepo")
	if err != nil {
		t.Fatalf("EnsureModelDir() error: %v", err)
	}
	// TODO: check `dir` is a subdir of st.ModelsDir()
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("directory not created: %v", err)
	}
	if !info.IsDir() {
		t.Error("EnsureModelDir() created a file, not a directory")
	}
}

func TestEnsureModelDirIdempotent(t *testing.T) {
	st := setupTestStore(t)
	_, err := st.EnsureModelDir("org", "repo")
	if err != nil {
		t.Fatal(err)
	}
	_, err = st.EnsureModelDir("org", "repo")
	if err != nil {
		t.Fatalf("second EnsureModelDir() should not fail: %v", err)
	}
}

func TestEnsureCacheDir(t *testing.T) {
	st := setupTestStore(t)

	dir, err := st.EnsureCacheDir()
	if err != nil {
		t.Fatalf("%v", err)
	}

	info, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("cache directory not created: %v", err)
	}
	if !info.IsDir() {
		t.Error("cache path is not a directory")
	}
}

func TestEnsureCacheDirIdempotent(t *testing.T) {
	st := setupTestStore(t)
	_, err := st.EnsureCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	_, err = st.EnsureCacheDir()
	if err != nil {
		t.Fatalf("second EnsureCacheDir() should not fail: %v", err)
	}
}

func TestFilePath(t *testing.T) {
	st := New("/store/")
	got := st.FilePath("org", "repo", "model.gguf")
	want := "/store/models/org/repo/model.gguf"
	if got != want {
		t.Errorf("FilePath() = %q, want %q", got, want)
	}
}

func TestPartPath(t *testing.T) {
	st := New("/store")
	got := st.PartPath("org", "repo", "model.gguf")
	want := "/store/models/org/repo/model.gguf.part"
	if got != want {
		t.Errorf("PartPath() = %q, want %q", got, want)
	}
}

func TestResolveSingleFile(t *testing.T) {
	st := setupTestStore(t)
	createTestModel(t, st, "org", "repo", "model-q4.gguf", 1000)

	m, err := st.Resolve("org", "repo", "")
	if err != nil {
		t.Fatalf("Resolve() error: %v", err)
	}
	if m.File != "model-q4.gguf" {
		t.Errorf("File = %q, want model-q4.gguf", m.File)
	}
	if m.Size != 1000 {
		t.Errorf("Size = %d, want 1000", m.Size)
	}
}

func TestResolveWithHint(t *testing.T) {
	st := setupTestStore(t)
	createTestModel(t, st, "org", "repo", "model-q4.gguf", 1000)
	createTestModel(t, st, "org", "repo", "model-q8.gguf", 2000)

	m, err := st.Resolve("org", "repo", "q8")
	if err != nil {
		t.Fatalf("Resolve() error: %v", err)
	}
	if m.File != "model-q8.gguf" {
		t.Errorf("File = %q, want model-q8.gguf", m.File)
	}
}

func TestResolveMultipleNoHint(t *testing.T) {
	st := setupTestStore(t)
	createTestModel(t, st, "org", "repo", "model-q4.gguf", 1000)
	createTestModel(t, st, "org", "repo", "model-q8.gguf", 2000)

	_, err := st.Resolve("org", "repo", "")
	if err == nil {
		t.Error("Resolve() should error with multiple files and no hint")
	}
}

func TestResolveAmbiguousHint(t *testing.T) {
	st := setupTestStore(t)
	createTestModel(t, st, "org", "repo", "model-q4-v1.gguf", 1000)
	createTestModel(t, st, "org", "repo", "model-q4-v2.gguf", 2000)

	_, err := st.Resolve("org", "repo", "q4")
	if err == nil {
		t.Error("Resolve() should error with ambiguous hint")
	}
}

func TestResolveNotFound(t *testing.T) {
	st := setupTestStore(t)

	_, err := st.Resolve("org", "repo", "")
	if err == nil {
		t.Error("Resolve() should error for nonexistent repo")
	}
}

func TestResolveNoMatch(t *testing.T) {
	st := setupTestStore(t)
	createTestModel(t, st, "org", "repo", "model-q4.gguf", 1000)

	_, err := st.Resolve("org", "repo", "q8")
	if err == nil {
		t.Error("Resolve() should error when hint matches nothing")
	}
}

func TestRemoveSingleFile(t *testing.T) {
	st := setupTestStore(t)
	createTestModel(t, st, "org", "repo", "model-q4.gguf", 1000)
	createTestModel(t, st, "org", "repo", "model-q8.gguf", 2000)

	removed, freed, err := st.Remove("org", "repo", "q4")
	if err != nil {
		t.Fatalf("Remove() error: %v", err)
	}
	if len(removed) != 1 || removed[0] != "model-q4.gguf" {
		t.Errorf("removed = %v, want [model-q4.gguf]", removed)
	}
	if freed != 1000 {
		t.Errorf("freed = %d, want 1000", freed)
	}

	// q8 should still exist
	models, _ := st.List()
	if len(models) != 1 {
		t.Errorf("after remove: %d models, want 1", len(models))
	}
}

func TestRemoveRepo(t *testing.T) {
	st := setupTestStore(t)
	createTestModel(t, st, "org", "repo", "model-q4.gguf", 1000)
	createTestModel(t, st, "org", "repo", "model-q8.gguf", 2000)

	removed, freed, err := st.RemoveRepo("org", "repo")
	if err != nil {
		t.Fatalf("RemoveRepo() error: %v", err)
	}
	if len(removed) != 2 {
		t.Errorf("removed %d files, want 2", len(removed))
	}
	if freed != 3000 {
		t.Errorf("freed = %d, want 3000", freed)
	}

	// Directory should be gone
	dir := filepath.Join(st.modelsDir, "org", "repo")
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Error("repo directory should be removed")
	}

	// Org directory should also be cleaned up
	orgDir := filepath.Join(st.modelsDir, "org")
	if _, err := os.Stat(orgDir); !os.IsNotExist(err) {
		t.Error("empty org directory should be cleaned up")
	}
}

func TestRemoveNotFound(t *testing.T) {
	st := setupTestStore(t)

	_, _, err := st.Remove("org", "repo", "")
	if err == nil {
		t.Error("Remove() should error for nonexistent repo")
	}
}

func TestRemoveCleansUpSidecar(t *testing.T) {
	st := setupTestStore(t)
	createTestModel(t, st, "org", "repo", "model-q4.gguf", 1000)

	// Create a sidecar json
	dir := filepath.Join(st.modelsDir, "org", "repo")
	os.WriteFile(filepath.Join(dir, "model-q4.json"), []byte("{}"), 0o644)

	_, _, err := st.Remove("org", "repo", "q4")
	if err != nil {
		t.Fatalf("Remove() error: %v", err)
	}

	// Sidecar should be gone too
	jsonPath := filepath.Join(dir, "model-q4.json")
	if _, err := os.Stat(jsonPath); !os.IsNotExist(err) {
		t.Error("sidecar json should be removed")
	}
}

func TestRemovePreservesOtherOrgs(t *testing.T) {
	st := setupTestStore(t)
	createTestModel(t, st, "org1", "repo", "model.gguf", 1000)
	createTestModel(t, st, "org2", "repo", "model.gguf", 1000)

	_, _, err := st.Remove("org1", "repo", "")
	if err != nil {
		t.Fatal(err)
	}

	// org2 should still be intact
	models, _ := st.List()
	if len(models) != 1 {
		t.Errorf("got %d models, want 1 (org2 should be preserved)", len(models))
	}
}

func TestModelsDir(t *testing.T) {
	st := New("/tmp/test")
	if st.ModelsDir() != "/tmp/test/models" {
		t.Errorf("ModelsDir() = %q, want /tmp/test/models", st.ModelsDir())
	}
}

func TestRemoveCleansSidecar(t *testing.T) {
	st := setupTestStore(t)
	createTestModel(t, st, "org", "repo", "model-q4.gguf", 1000)

	meta := &ModelMetadata{
		Org: "org", Repo: "repo", File: "model-q4.gguf",
		Size: 1000, SHA256: "abc", DownloadedAt: time.Now().UTC(),
	}
	st.WriteSidecar(meta)

	// Verify sidecar exists
	jsonPath := SidecarPath(st.FilePath("org", "repo", "model-q4.gguf"))
	if _, err := os.Stat(jsonPath); err != nil {
		t.Fatalf("sidecar not created: %v", err)
	}

	// Remove the model
	_, _, err := st.Remove("org", "repo", "q4")
	if err != nil {
		t.Fatalf("Remove() error: %v", err)
	}

	// Sidecar should be gone
	if _, err := os.Stat(jsonPath); !os.IsNotExist(err) {
		t.Error("sidecar should be removed when model is deleted")
	}
}
