package main

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server struct {
		Port string `yaml:"port"`
	} `yaml:"server"`
	Database struct {
		Path string `yaml:"path"`
	} `yaml:"database"`
	// Perla = the legacy Rails backend this client portal reads from (/api/client/*).
	Perla struct {
		BaseURL  string `yaml:"base_url"`  // e.g. https://perla.daloresoft.com
		APIToken string `yaml:"api_token"` // optional
	} `yaml:"perla"`
	// DemoMode serves built-in sample data instead of calling Perla (so the UI
	// renders with content offline). Also used automatically as a fallback when a
	// Perla call fails.
	DemoMode bool `yaml:"demo_mode"`
}

func loadConfig(path string) *Config {
	c := &Config{}
	if b, err := os.ReadFile(path); err == nil {
		_ = yaml.Unmarshal(b, c)
	}
	if c.Server.Port == "" {
		c.Server.Port = "3006"
	}
	if c.Database.Path == "" {
		c.Database.Path = "data/client-portal.db"
	}
	if c.Perla.BaseURL == "" {
		c.Perla.BaseURL = "https://perla.daloresoft.com"
		c.DemoMode = true // no real backend configured -> demo data
	}
	return c
}
