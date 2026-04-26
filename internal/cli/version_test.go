// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ffromani/llair/internal/version"
)

func executeVersionCmd(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	rootCmd := NewRootCommand()
	var stdout, stderr bytes.Buffer
	rootCmd.SetOut(&stdout)
	rootCmd.SetErr(&stderr)
	rootCmd.SetArgs(append([]string{"version"}, args...))
	err := rootCmd.Execute()
	return stdout.String(), stderr.String(), err
}

func TestVersionOutput(t *testing.T) {
	stdout, _, err := executeVersionCmd(t)
	if err != nil {
		t.Fatalf("version error: %v", err)
	}
	if !strings.Contains(stdout, "llair version") {
		t.Errorf("stdout = %q, want it to contain 'llair version'", stdout)
	}
}

func TestVersionContainsCommit(t *testing.T) {
	// Version and GitCommit are package-level vars set by ldflags
	// In tests they have their default values
	stdout, _, err := executeVersionCmd(t)
	if err != nil {
		t.Fatalf("version error: %v", err)
	}
	if !strings.Contains(stdout, version.Version()) {
		t.Errorf("stdout = %q, should contain version %q", stdout, version.Version())
	}
	if !strings.Contains(stdout, version.GitCommit()) {
		t.Errorf("stdout = %q, should contain commit %q", stdout, version.GitCommit())
	}
}
