package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	CurrentContext string             `json:"current_context"`
	Contexts       map[string]Context `json:"contexts"`
}

type Context struct {
	DB string `json:"db"`
}

func getConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".pwm", "config.json")
}

func LoadConfig() (*Config, error) {
	path := getConfigPath()
	_, err := os.Stat(path)
	if os.IsNotExist(err) {
		return &Config{Contexts: make(map[string]Context)}, nil
	}

	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	err = json.Unmarshal(file, &cfg)
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}

func SaveConfig(cfg *Config) error {
	path := getConfigPath()
	os.MkdirAll(filepath.Dir(path), 0700)

	data, err := json.MarshalIndent(cfg, "", " ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0600)
}

func GetCurrentDB() (string, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return "", err
	}
	if cfg.CurrentContext == "" {
		return "", fmt.Errorf("no conext selected, use `pwn config use NAME`")
	}
	ctx, ok := cfg.Contexts[cfg.CurrentContext]
	if !ok {
		return "", fmt.Errorf("context %s not found", cfg.CurrentContext)
	}
	return ctx.DB, nil
}
