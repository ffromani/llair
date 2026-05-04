// SPDX-License-Identifier: Apache-2.0

package huggingface

import (
	"testing"
)

func TestParseReference(t *testing.T) {
	tests := []struct {
		name       string
		ref        string
		defaultOrg string
		wantOrg    string
		wantRepo   string
		wantHint   string
	}{
		{
			name:       "bare repo",
			ref:        "gemma-3-1b-it-GGUF",
			defaultOrg: "ggml-org",
			wantOrg:    "ggml-org",
			wantRepo:   "gemma-3-1b-it-GGUF",
			wantHint:   "",
		},
		{
			name:       "org/repo",
			ref:        "TheBloke/Mistral-7B-GGUF",
			defaultOrg: "ggml-org",
			wantOrg:    "TheBloke",
			wantRepo:   "Mistral-7B-GGUF",
			wantHint:   "",
		},
		{
			name:       "repo:hint",
			ref:        "gemma-3-1b-it-GGUF:Q4_K_M",
			defaultOrg: "ggml-org",
			wantOrg:    "ggml-org",
			wantRepo:   "gemma-3-1b-it-GGUF",
			wantHint:   "Q4_K_M",
		},
		{
			name:       "org/repo:hint",
			ref:        "TheBloke/Mistral-7B-GGUF:q4_0",
			defaultOrg: "ggml-org",
			wantOrg:    "TheBloke",
			wantRepo:   "Mistral-7B-GGUF",
			wantHint:   "q4_0",
		},
		{
			name:       "repo:wildcard",
			ref:        "gemma-GGUF:*",
			defaultOrg: "ggml-org",
			wantOrg:    "ggml-org",
			wantRepo:   "gemma-GGUF",
			wantHint:   "*",
		},
		{
			name:       "different default org",
			ref:        "some-model",
			defaultOrg: "my-org",
			wantOrg:    "my-org",
			wantRepo:   "some-model",
			wantHint:   "",
		},
		{
			name:       "hint with dots",
			ref:        "repo:model-v1.2-Q4_K_M.gguf",
			defaultOrg: "org",
			wantOrg:    "org",
			wantRepo:   "repo",
			wantHint:   "model-v1.2-Q4_K_M.gguf",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			org, repo, hint := ParseReference(tt.ref, tt.defaultOrg)
			if org != tt.wantOrg {
				t.Errorf("org = %q, want %q", org, tt.wantOrg)
			}
			if repo != tt.wantRepo {
				t.Errorf("repo = %q, want %q", repo, tt.wantRepo)
			}
			if hint != tt.wantHint {
				t.Errorf("hint = %q, want %q", hint, tt.wantHint)
			}
		})
	}
}
