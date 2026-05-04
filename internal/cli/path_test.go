// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// executePathCmd runs `llair path <args...>` via cobra and returns stdout, stderr, and error.
func executePathCmd(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	rootCmd := NewRootCommand()
	var stdout, stderr bytes.Buffer
	rootCmd.SetOut(&stdout)
	rootCmd.SetErr(&stderr)
	rootCmd.SetArgs(append([]string{"path"}, args...))
	err := rootCmd.Execute()
	return stdout.String(), stderr.String(), err
}

func TestPathStore(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LLAIR_PATH", dir)

	stdout, _, err := executePathCmd(t, "@store")
	if err != nil {
		t.Fatalf("path @store error: %v", err)
	}

	got := strings.TrimSpace(stdout)
	want := filepath.Join(dir, "models")
	if got != want {
		t.Errorf("path @store = %q, want %q", got, want)
	}
}

func TestPathModel(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LLAIR_PATH", dir)

	// Create a model file in the store
	modelDir := filepath.Join(dir, "models", "ggml-org", "test-repo")
	if err := os.MkdirAll(modelDir, 0o755); err != nil {
		t.Fatal(err)
	}
	modelFile := filepath.Join(modelDir, "model-Q4_K_M.gguf")
	if err := os.WriteFile(modelFile, []byte("fake"), 0o644); err != nil {
		t.Fatal(err)
	}

	stdout, _, err := executePathCmd(t, "test-repo:Q4_K_M")
	if err != nil {
		t.Fatalf("path error: %v", err)
	}

	got := strings.TrimSpace(stdout)
	if got != modelFile {
		t.Errorf("path = %q, want %q", got, modelFile)
	}
}

func TestPathModelNotFound(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LLAIR_PATH", dir)

	_, _, err := executePathCmd(t, "nonexistent:hint")
	if err == nil {
		t.Error("path should error for nonexistent model")
	}
}

func TestPathNoArgs(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LLAIR_PATH", dir)

	_, _, err := executePathCmd(t /* no args */)
	if err == nil {
		t.Error("path with no args should error")
	}
}

func TestMagicPathStoreConstant(t *testing.T) {
	// Verify the magic constant starts with @ to guarantee no clash with model names
	if !strings.HasPrefix(magicPathStore, "@") {
		t.Errorf("magicPathStore = %q, should start with '@'", magicPathStore)
	}
}
