// SPDX-License-Identifier: Apache-2.0

package store

import (
	"encoding/json"
	"os"
	"testing"
	"time"
)

func TestSidecarPath(t *testing.T) {
	got := SidecarPath("/store/models/org/repo/model-q4.gguf")
	want := "/store/models/org/repo/model-q4.json"
	if got != want {
		t.Errorf("SidecarPath() = %q, want %q", got, want)
	}
}

func TestWriteAndReadSidecar(t *testing.T) {
	st := setupTestStore(t)
	createTestModel(t, st, "org", "repo", "model-q4.gguf", 1000)

	now := time.Now().UTC().Truncate(time.Second)
	meta := &ModelMetadata{
		Org:          "org",
		Repo:         "repo",
		File:         "model-q4.gguf",
		Size:         1000,
		SHA256:       "abc123def456",
		ETag:         "abc123def456",
		DownloadedAt: now,
	}

	if err := st.WriteSidecar(meta); err != nil {
		t.Fatalf("WriteSidecar() error: %v", err)
	}

	// Verify the file exists at expected path
	jsonPath := SidecarPath(st.FilePath("org", "repo", "model-q4.gguf"))
	if _, err := os.Stat(jsonPath); err != nil {
		t.Fatalf("sidecar file not created: %v", err)
	}

	// Read it back
	got, err := st.ReadSidecar("org", "repo", "model-q4.gguf")
	if err != nil {
		t.Fatalf("ReadSidecar() error: %v", err)
	}

	if got.Org != "org" {
		t.Errorf("Org = %q, want org", got.Org)
	}
	if got.Repo != "repo" {
		t.Errorf("Repo = %q, want repo", got.Repo)
	}
	if got.File != "model-q4.gguf" {
		t.Errorf("File = %q, want model-q4.gguf", got.File)
	}
	if got.Size != 1000 {
		t.Errorf("Size = %d, want 1000", got.Size)
	}
	if got.SHA256 != "abc123def456" {
		t.Errorf("SHA256 = %q, want abc123def456", got.SHA256)
	}
	if got.ETag != "abc123def456" {
		t.Errorf("ETag = %q, want abc123def456", got.ETag)
	}
	if got.DownloadedAt.Truncate(time.Second) != now {
		t.Errorf("DownloadedAt = %v, want %v", got.DownloadedAt, now)
	}
}

func TestWriteSidecarValidJSON(t *testing.T) {
	st := setupTestStore(t)
	createTestModel(t, st, "org", "repo", "model.gguf", 500)

	meta := &ModelMetadata{
		Org:          "org",
		Repo:         "repo",
		File:         "model.gguf",
		Size:         500,
		SHA256:       "deadbeef",
		DownloadedAt: time.Now().UTC(),
	}
	if err := st.WriteSidecar(meta); err != nil {
		t.Fatal(err)
	}

	// Read raw file and verify it's valid JSON
	jsonPath := SidecarPath(st.FilePath("org", "repo", "model.gguf"))
	data, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid(data) {
		t.Error("sidecar file is not valid JSON")
	}
}

func TestWriteSidecarEmptyETagOmitted(t *testing.T) {
	st := setupTestStore(t)
	createTestModel(t, st, "org", "repo", "model.gguf", 500)

	meta := &ModelMetadata{
		Org:          "org",
		Repo:         "repo",
		File:         "model.gguf",
		Size:         500,
		SHA256:       "deadbeef",
		DownloadedAt: time.Now().UTC(),
	}
	if err := st.WriteSidecar(meta); err != nil {
		t.Fatal(err)
	}

	jsonPath := SidecarPath(st.FilePath("org", "repo", "model.gguf"))
	data, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatal(err)
	}
	// ETag should be omitted when empty (omitempty tag)
	var raw map[string]interface{}
	json.Unmarshal(data, &raw)
	if _, ok := raw["etag"]; ok {
		t.Error("empty etag should be omitted from JSON (omitempty)")
	}
}

func TestReadSidecarNotFound(t *testing.T) {
	st := setupTestStore(t)

	_, err := st.ReadSidecar("org", "repo", "model.gguf")
	if err == nil {
		t.Error("ReadSidecar() should error for missing sidecar")
	}
}
