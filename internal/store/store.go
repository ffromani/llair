// SPDX-License-Identifier: Apache-2.0

package store

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	modelsSubDir = "models"
	cacheSubDir  = "cache"
)

type Model struct {
	Org      string
	Repo     string
	File     string
	Size     int64
	Modified time.Time
	Path     string
}

type Store struct {
	basePath  string
	modelsDir string
	cacheDir  string
}

func New(basePath string) *Store {
	return &Store{
		basePath: basePath,
	}
}

func (s *Store) ModelsDir() string {
	return filepath.Join(s.basePath, modelsSubDir)
}

func (s *Store) CacheDir() string {
	return filepath.Join(s.basePath, cacheSubDir, "huggingface")
}

// EnsureCacheDir creates the API response cache directory if it does not exist.
func (s *Store) EnsureCacheDir() (string, error) {
	cacheDir := s.CacheDir()
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return "", fmt.Errorf("creating cache directory: %w", err)
	}
	return cacheDir, nil
}

// EnsureModelDir creates the target directory for a model file.
func (s *Store) EnsureModelDir(org, repo string) (string, error) {
	dir := filepath.Join(s.ModelsDir(), org, repo)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("creating model directory: %w", err)
	}
	return dir, nil
}

// FilePath returns the expected local path for a model file.
func (s *Store) FilePath(org, repo, file string) string {
	return filepath.Join(s.ModelsDir(), org, repo, file)
}

// PartPath returns the .part path used during download.
func (s *Store) PartPath(org, repo, file string) string {
	return s.FilePath(org, repo, file) + ".part"
}

// List returns all GGUF models in the store.
func (s *Store) List() ([]Model, error) {
	modelsDir := s.ModelsDir()

	var models []Model

	orgs, err := os.ReadDir(modelsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	for _, org := range orgs {
		if !org.IsDir() {
			continue
		}
		repos, err := os.ReadDir(filepath.Join(modelsDir, org.Name()))
		if err != nil {
			continue
		}
		for _, repo := range repos {
			if !repo.IsDir() {
				continue
			}
			files, err := os.ReadDir(filepath.Join(modelsDir, org.Name(), repo.Name()))
			if err != nil {
				continue
			}
			for _, f := range files {
				if f.IsDir() || !strings.HasSuffix(f.Name(), ".gguf") {
					continue
				}
				info, err := f.Info()
				if err != nil {
					continue
				}
				models = append(models, Model{
					Org:      org.Name(),
					Repo:     repo.Name(),
					File:     f.Name(),
					Size:     info.Size(),
					Modified: info.ModTime(),
					Path:     filepath.Join(modelsDir, org.Name(), repo.Name(), f.Name()),
				})
			}
		}
	}
	return models, nil
}

// Resolve finds a single model matching a reference.
// Reference format: [org/]repo[:filename_hint]
func (s *Store) Resolve(org, repo, fileHint string) (Model, error) {
	dir := filepath.Join(s.ModelsDir(), org, repo)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return Model{}, fmt.Errorf("model not found locally: %s/%s", org, repo)
		}
		return Model{}, err
	}

	var matches []os.DirEntry
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".gguf") {
			continue
		}
		if fileHint == "" || strings.Contains(e.Name(), fileHint) {
			matches = append(matches, e)
		}
	}

	switch len(matches) {
	case 0:
		return Model{}, fmt.Errorf("no GGUF files matching %q in %s/%s", fileHint, org, repo)
	case 1:
		info, _ := matches[0].Info()
		p := filepath.Join(dir, matches[0].Name())
		return Model{
			Org: org, Repo: repo, File: matches[0].Name(),
			Size: info.Size(), Modified: info.ModTime(), Path: p,
		}, nil
	default:
		if fileHint == "" {
			return Model{}, fmt.Errorf("multiple GGUF files in %s/%s — specify a filename hint", org, repo)
		}
		return Model{}, fmt.Errorf("ambiguous hint %q matches %d files in %s/%s", fileHint, len(matches), org, repo)
	}
}

// Remove deletes a specific model file.
func (s *Store) Remove(org, repo, fileHint string) (removed []string, freed int64, err error) {
	m, err := s.Resolve(org, repo, fileHint)
	if err != nil {
		return nil, 0, err
	}
	if err := os.Remove(m.Path); err != nil {
		return nil, 0, err
	}
	// Also remove sidecar metadata if present
	jsonPath := strings.TrimSuffix(m.Path, ".gguf") + ".json"
	os.Remove(jsonPath) // ignore error

	s.cleanEmptyRepo(org, repo)
	s.cleanEmptyOrg(org)
	return []string{m.File}, m.Size, nil
}

// RemoveRepo removes the entire repo
func (s *Store) RemoveRepo(org, repo string) (removed []string, freed int64, err error) {
	dir := filepath.Join(s.ModelsDir(), org, repo)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, 0, fmt.Errorf("not found: %s/%s", org, repo)
		}
		return nil, 0, err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".gguf") {
			continue
		}
		info, _ := e.Info()
		freed += info.Size()
		removed = append(removed, e.Name())
	}
	if err := os.RemoveAll(dir); err != nil {
		return nil, 0, err
	}
	// Clean up empty org dir
	s.cleanEmptyOrg(org)
	return removed, freed, nil
}

func (s *Store) cleanEmptyRepo(org, repo string) {
	dir := filepath.Join(s.ModelsDir(), org, repo)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	if len(entries) == 0 {
		os.Remove(dir)
	}
}

func (s *Store) cleanEmptyOrg(org string) {
	dir := filepath.Join(s.ModelsDir(), org)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	if len(entries) == 0 {
		os.Remove(dir)
	}
}
