// SPDX-License-Identifier: Apache-2.0

package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ModelMetadata is the sidecar JSON written alongside each downloaded .gguf file.
type ModelMetadata struct {
	Org          string    `json:"org"`
	Repo         string    `json:"repo"`
	File         string    `json:"file"`
	Size         int64     `json:"size"`
	SHA256       string    `json:"sha256"`
	ETag         string    `json:"etag,omitempty"`
	DownloadedAt time.Time `json:"downloaded_at"`
}

// SidecarPath returns the .json sidecar path for a given .gguf file path.
func SidecarPath(ggufPath string) string {
	return strings.TrimSuffix(ggufPath, ".gguf") + ".json"
}

// WriteSidecar writes a metadata sidecar JSON file alongside a model file.
func (s *Store) WriteSidecar(meta *ModelMetadata) error {
	ggufPath := s.FilePath(meta.Org, meta.Repo, meta.File)
	jsonPath := SidecarPath(ggufPath)

	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to create the sidecar content: %w", err)
	}
	data = append(data, '\n')

	tmpFile, err := os.CreateTemp(filepath.Dir(s.ModelsDir()), "sidecar-*.json")
	if err != nil {
		return fmt.Errorf("failed to create temporary sidecar: %w", err)
	}
	defer func() {
		// avoid file descriptor leakage or undeterministic closure
		// note we ignore the error; this is intentional because in the happy
		// path we will have a double close(), which is however harmless.
		_ = tmpFile.Close()
		if err != nil {
			_ = os.Remove(tmpFile.Name())
		}
	}()

	if _, err := tmpFile.Write(data); err != nil {
		return fmt.Errorf("failed to write to temporary sidecar: %w", err)
	}

	if err := tmpFile.Sync(); err != nil {
		return fmt.Errorf("failed to sync temporary sidecar: %w", err)
	}

	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("failed to close temporary sidecar: %w", err)
	}

	if err := os.Rename(tmpFile.Name(), jsonPath); err != nil {
		return fmt.Errorf("failed to rename temporary CDI spec: %w", err)
	}

	return nil
}

// ReadSidecar reads the metadata sidecar JSON for a model file.
func (s *Store) ReadSidecar(org, repo, file string) (*ModelMetadata, error) {
	ggufPath := s.FilePath(org, repo, file)
	jsonPath := SidecarPath(ggufPath)

	data, err := os.ReadFile(jsonPath)
	if err != nil {
		return nil, err
	}

	var meta ModelMetadata
	if err := json.Unmarshal(data, &meta); err != nil {
		return nil, err
	}
	return &meta, nil
}
