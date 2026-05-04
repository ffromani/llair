// SPDX-License-Identifier: Apache-2.0

package config

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

type Config struct {
	Storage     StorageConfig     `toml:"storage"`
	HuggingFace HuggingFaceConfig `toml:"huggingface"`
	Download    DownloadConfig    `toml:"download"`
	Run         RunConfig         `toml:"run"`
}

type StorageConfig struct {
	Path string `toml:"path"`
}

type HuggingFaceConfig struct {
	Token        string `toml:"token"`
	APIURL       string `toml:"api_url"`
	Organization string `toml:"organization"`
}

type DownloadConfig struct {
	Connections int  `toml:"connections"`
	Resume      bool `toml:"resume"`
}

type RunConfig struct {
	Binary string `toml:"binary"`
}

func Load() (*Config, error) {
	cfg := DefaultConfig()
	// Layer 1: system config
	FromFile(SystemConfigPath(), cfg)
	// Layer 2: user config
	FromFile(UserConfigPath(), cfg)
	// Layer 3: environment variables
	applyEnv(cfg)
	return cfg, nil
}

func FromFile(path string, cfg *Config) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	// Unmarshal into a separate struct and merge non-zero values.
	var overlay Config
	if err := toml.Unmarshal(data, &overlay); err != nil {
		return
	}
	merge(cfg, &overlay)
}

func merge(base, overlay *Config) {
	if overlay.Storage.Path != "" {
		base.Storage.Path = overlay.Storage.Path
	}
	if overlay.HuggingFace.Organization != "" {
		base.HuggingFace.Organization = overlay.HuggingFace.Organization
	}
	if overlay.HuggingFace.Token != "" {
		base.HuggingFace.Token = overlay.HuggingFace.Token
	}
	if overlay.HuggingFace.APIURL != "" {
		base.HuggingFace.APIURL = overlay.HuggingFace.APIURL
	}
	if overlay.Download.Connections != 0 {
		base.Download.Connections = overlay.Download.Connections
	}
	if overlay.Run.Binary != "" {
		base.Run.Binary = overlay.Run.Binary
	}
}

func applyEnv(cfg *Config) {
	if val, ok := os.LookupEnv("LLAIR_PATH"); ok && val != "" {
		cfg.Storage.Path = val
	}
	if val, ok := os.LookupEnv("LLAIR_HF_TOKEN"); ok && val != "" {
		cfg.HuggingFace.Token = val
	} else if val, ok := os.LookupEnv("HF_TOKEN"); ok && val != "" {
		cfg.HuggingFace.Token = val
	} else if cfg.HuggingFace.Token == "" {
		// Fall back to the cached token written by `huggingface-cli login`.
		cfg.HuggingFace.Token = readHFCachedToken()
	}
}

// readHFCachedToken reads the token stored by `huggingface-cli login`
// at $XDG_CACHE_HOME/huggingface/token (defaults to ~/.cache/huggingface/token).
// Returns "" if the file is missing or unreadable.
//
// Both iris.c and huggingface_hub read this cached token as a fallback
// when no explicit token is configured. This avoids requiring users to
// configure the same token in multiple tools after running
// `huggingface-cli login`.
// Ref: iris.c hf.c (cached token path); huggingface_hub utils/_token.py.
func readHFCachedToken() string {
	// XDG_CACHE_HOME / huggingface / token, falling back to ~/.cache
	cacheDir := os.Getenv("XDG_CACHE_HOME")
	if cacheDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		cacheDir = filepath.Join(home, ".cache")
	}
	data, err := os.ReadFile(filepath.Join(cacheDir, "huggingface", "token"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}
