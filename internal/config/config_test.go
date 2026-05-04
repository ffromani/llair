// SPDX-License-Identifier: Apache-2.0

package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEnvOverrides(t *testing.T) {
	t.Setenv("LLAIR_HF_TOKEN", "hf_testtoken")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if cfg.HuggingFace.Token != "hf_testtoken" {
		t.Errorf("Token = %q, want hf_testtoken", cfg.HuggingFace.Token)
	}
}

func TestHFTokenFallback(t *testing.T) {
	t.Setenv("LLAIR_HF_TOKEN", "")
	t.Setenv("HF_TOKEN", "hf_fallback")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if cfg.HuggingFace.Token != "hf_fallback" {
		t.Errorf("Token = %q, want hf_fallback (from HF_TOKEN fallback)", cfg.HuggingFace.Token)
	}
}

func TestHFTokenLlairTakesPrecedence(t *testing.T) {
	t.Setenv("LLAIR_HF_TOKEN", "hf_llair")
	t.Setenv("HF_TOKEN", "hf_fallback")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if cfg.HuggingFace.Token != "hf_llair" {
		t.Errorf("Token = %q, want hf_llair (LLAIR_HF_TOKEN should take precedence)", cfg.HuggingFace.Token)
	}
}

func TestFromFileOverrides(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.toml")

	content := `
[huggingface]
organization = "file-org"

[download]
connections = 16
`
	if err := os.WriteFile(configPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := DefaultConfig()

	FromFile(configPath, cfg)

	if cfg.HuggingFace.Organization != "file-org" {
		t.Errorf("Organization = %q, want %q", cfg.HuggingFace.Organization, "file-org")
	}
	if cfg.Download.Connections != 16 {
		t.Errorf("Connections = %d, want %d", cfg.Download.Connections, 16)
	}
	// Resume should remain unchanged (not in file)
	if !cfg.Download.Resume {
		t.Error("Resume was overwritten, should remain true")
	}
}

func TestFromFileMissing(t *testing.T) {
	cfg := DefaultConfig()
	cfg.HuggingFace.Organization = "original"

	// Should not error, just no-op
	FromFile("/nonexistent/path/config.toml", cfg)

	if cfg.HuggingFace.Organization != "original" {
		t.Errorf("Organization changed to %q, should remain original", cfg.HuggingFace.Organization)
	}
}

func TestFromFileInvalidTOML(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.toml")

	if err := os.WriteFile(configPath, []byte("this is not valid toml {{{"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := DefaultConfig()
	cfg.HuggingFace.Organization = "original"

	// Should not error, just no-op on invalid TOML
	FromFile(configPath, cfg)

	if cfg.HuggingFace.Organization != "original" {
		t.Errorf("Organization changed to %q on invalid TOML, should remain original", cfg.HuggingFace.Organization)
	}
}

func TestStoragePath(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Storage.Path = "/tmp/llair-test"
	want := "/tmp/llair-test"
	if got := cfg.Storage.Path; got != want {
		t.Errorf("storage path = %q, want %q", got, want)
	}
}

func TestHFCachedTokenFallback(t *testing.T) {
	// Clear all token sources
	t.Setenv("LLAIR_HF_TOKEN", "")
	t.Setenv("HF_TOKEN", "")

	// Create a fake HF token cache
	cacheDir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cacheDir)

	hfDir := filepath.Join(cacheDir, "huggingface")
	os.MkdirAll(hfDir, 0o755)
	os.WriteFile(filepath.Join(hfDir, "token"), []byte("hf_cached_token\n"), 0o644)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if cfg.HuggingFace.Token != "hf_cached_token" {
		t.Errorf("Token = %q, want hf_cached_token (from ~/.cache/huggingface/token)", cfg.HuggingFace.Token)
	}
}

func TestHFCachedTokenNotUsedWhenEnvSet(t *testing.T) {
	t.Setenv("LLAIR_HF_TOKEN", "hf_env_token")

	// Create a fake HF token cache that should NOT be used
	cacheDir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cacheDir)

	hfDir := filepath.Join(cacheDir, "huggingface")
	os.MkdirAll(hfDir, 0o755)
	os.WriteFile(filepath.Join(hfDir, "token"), []byte("hf_cached_token\n"), 0o644)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if cfg.HuggingFace.Token != "hf_env_token" {
		t.Errorf("Token = %q, want hf_env_token (env should take precedence over cache)", cfg.HuggingFace.Token)
	}
}
