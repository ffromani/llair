// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func executeDfCmd(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	rootCmd := NewRootCommand()
	rootCmd.SetOut(&stdout)
	rootCmd.SetErr(&stderr)
	rootCmd.SetArgs(append([]string{"df"}, args...))
	err := rootCmd.Execute()
	return stdout.String(), stderr.String(), err
}

func TestDfEmpty(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LLAIR_PATH", dir)

	for _, tcase := range []struct {
		name       string
		args       []string
		wantStdout string
		wantStderr string
	}{
		{
			name: "empty",
		},
		{
			name:       "empty V=2",
			args:       []string{"-v", "2"},
			wantStdout: "Store:.*(empty)",
		},
		{
			name:       "empty V=4",
			args:       []string{"-v", "4"},
			wantStdout: "Store:.*(empty)",
		},
	} {
		t.Run(tcase.name, func(t *testing.T) {
			stdout, stderr, err := executeDfCmd(t, tcase.args...)
			if err != nil {
				t.Fatalf("df error: %v", err)
			}

			if tcase.wantStdout == "" && stdout != "" {
				t.Errorf("stdout should be empty, got %q", stdout)
			}
			if tcase.wantStderr == "" && stderr != "" {
				t.Errorf("stderr should be empty, got %q", stderr)
			}
			if ok, err := regexp.MatchString(tcase.wantStdout, stdout); !ok || err != nil {
				t.Errorf("stdout should include %q (err=%v)", tcase.wantStdout, err)
			}
			if ok, err := regexp.MatchString(tcase.wantStderr, stderr); !ok || err != nil {
				t.Errorf("stderr should include %q (err=%v)", tcase.wantStderr, err)
			}
		})
	}
}

func TestDfWithModels(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LLAIR_PATH", dir)

	// Create model files
	for _, tc := range []struct {
		org, repo, file string
		size            int
	}{
		{"org1", "repo1", "model-q4.gguf", 1000},
		{"org1", "repo1", "model-q8.gguf", 2000},
		{"org2", "repo2", "other.gguf", 500},
	} {
		modelDir := filepath.Join(dir, "models", tc.org, tc.repo)
		os.MkdirAll(modelDir, 0o755)
		os.WriteFile(filepath.Join(modelDir, tc.file), make([]byte, tc.size), 0o644)
	}

	for _, tcase := range []struct {
		name       string
		args       []string
		wantStdout string
		wantStderr string
	}{
		{
			name:       "default V",
			wantStdout: "org1/repo1.*\n.*org2/repo2",
		},
		{
			name:       "empty V=2",
			args:       []string{"-v", "2"},
			wantStdout: "org1/repo1.*\n.*org2/repo2",
		},
		{
			name:       "empty V=4",
			args:       []string{"-v", "4"},
			wantStdout: "org1/repo1.*\n.*org2/repo2.*\n.*Store:.* 3 models",
		},
	} {
		t.Run(tcase.name, func(t *testing.T) {
			stdout, stderr, err := executeDfCmd(t, tcase.args...)
			if err != nil {
				t.Fatalf("df error: %v", err)
			}

			if tcase.wantStdout == "" && stdout != "" {
				t.Errorf("stdout should be empty, got %q", stdout)
			}
			if tcase.wantStderr == "" && stderr != "" {
				t.Errorf("stderr should be empty, got %q", stderr)
			}
			if ok, err := regexp.MatchString(tcase.wantStdout, stdout); !ok || err != nil {
				t.Errorf("stdout should include %q (err=%v) got %q", tcase.wantStdout, err, stdout)
			}
			if ok, err := regexp.MatchString(tcase.wantStderr, stderr); !ok || err != nil {
				t.Errorf("stderr should include %q (err=%v) got %q", tcase.wantStderr, err, stderr)
			}
		})
	}
}

func TestDfShowsFileCount(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LLAIR_PATH", dir)

	modelDir := filepath.Join(dir, "models", "org", "repo")
	os.MkdirAll(modelDir, 0o755)
	os.WriteFile(filepath.Join(modelDir, "a.gguf"), make([]byte, 100), 0o644)
	os.WriteFile(filepath.Join(modelDir, "b.gguf"), make([]byte, 200), 0o644)

	stdout, _, err := executeDfCmd(t)
	if err != nil {
		t.Fatalf("df error: %v", err)
	}

	// Should show 2 files for org/repo
	if !strings.Contains(stdout, "2") {
		t.Errorf("stdout should show file count 2, got %q", stdout)
	}
}

func TestDfUnsupportedFormat(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LLAIR_PATH", dir)

	_, _, err := executeDfCmd(t, "--format", "json")
	if err == nil {
		t.Error("df --format json should error")
	}
}
