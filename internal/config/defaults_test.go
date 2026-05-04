// SPDX-License-Identifier: Apache-2.0

package config

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestDefaultValues(t *testing.T) {
	// Clear env vars that might interfere
	for _, k := range []string{"LLAIR_HF_TOKEN", "HF_TOKEN"} {
		t.Setenv(k, "")
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	expected := DefaultConfig()
	if diff := cmp.Diff(cfg, expected); diff != "" {
		t.Fatalf("unexpected defaults: %s", diff)
	}
}
