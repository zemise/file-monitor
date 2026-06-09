package server

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type persistedConfig struct {
	SourcePaths []string `json:"sourcePaths"`
	DestDir     string   `json:"destDir"`
}

func configPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	dir := filepath.Join(home, ".file-monitor")
	os.MkdirAll(dir, 0700)
	return filepath.Join(dir, "config.json")
}

func LoadConfig() ([]string, string) {
	p := configPath()
	if p == "" {
		return nil, ""
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, ""
	}
	var cfg persistedConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, ""
	}
	return cfg.SourcePaths, cfg.DestDir
}

func SaveConfig(sourcePaths []string, destDir string) {
	p := configPath()
	if p == "" {
		return
	}
	cfg := persistedConfig{SourcePaths: sourcePaths, DestDir: destDir}
	data, _ := json.MarshalIndent(cfg, "", "  ")
	os.WriteFile(p, data, 0600)
}
