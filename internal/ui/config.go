package ui

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type axonConfig struct {
	Theme string `json:"theme"`
}

func configPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.Getenv("HOME")
	}
	return filepath.Join(dir, "axoncli", "config.json")
}

func loadConfig() axonConfig {
	data, err := os.ReadFile(configPath())
	if err != nil {
		return axonConfig{Theme: ThemeAxon.Name}
	}
	var cfg axonConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return axonConfig{Theme: ThemeAxon.Name}
	}
	return cfg
}

func saveConfig(cfg axonConfig) {
	path := configPath()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return
	}
	data, err := json.Marshal(cfg)
	if err != nil {
		return
	}
	_ = os.WriteFile(path, data, 0644)
}
