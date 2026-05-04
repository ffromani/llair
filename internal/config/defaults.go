// SPDX-License-Identifier: Apache-2.0

package config

import (
	"os"
	"path/filepath"
)

const (
	defaultSystemConfPath = "/etc/llair"
	defaultConfFileName   = "config.toml"
)

func SetDefaults(cfg *Config) {
	cfg.Storage.Path = defaultStorePath()
	cfg.HuggingFace.APIURL = "https://huggingface.co"
	cfg.HuggingFace.Organization = "ggml-org"
	cfg.Download.Connections = 4
	cfg.Download.Resume = true
	cfg.Run.Binary = "llama-cli"
}

func DefaultConfig() *Config {
	var cfg Config
	SetDefaults(&cfg)
	return &cfg
}

func SystemConfigPath() string {
	return filepath.Join(defaultSystemConfPath, defaultConfFileName)
}

func UserConfigPath() string {
	return filepath.Join(defaultConfigDir(), defaultConfFileName)
}

func defaultStorePath() string {
	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		return filepath.Join(xdg, "llair")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "llair")
}

func defaultConfigDir() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "llair")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "llair")
}
