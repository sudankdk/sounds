package configs

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	Workspace string `json:"workspace"`
}

func LoadConfig() (*Config, error) {

	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	cfg := &Config{
		Workspace: "./workspace",
	}

	cfgPath := filepath.Join(home, ".sounds", "config.json")
	if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
		return cfg, nil
	}
	f, err := os.Open(cfgPath)
	if err != nil {
		return cfg, nil // config optional
	}
	defer f.Close()

	if err := json.NewDecoder(f).Decode(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
