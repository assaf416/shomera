package main

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server struct {
		Port          string `yaml:"port"`
		PublicBaseURL string `yaml:"public_base_url"`
	} `yaml:"server"`
	Database struct {
		Path string `yaml:"path"`
	} `yaml:"database"`
	SMTP struct {
		Host      string `yaml:"host"`
		Port      int    `yaml:"port"`
		Username  string `yaml:"username"`
		Password  string `yaml:"password"`
		FromEmail string `yaml:"from_email"`
		FromName  string `yaml:"from_name"`
		STARTTLS  bool   `yaml:"starttls"`
	} `yaml:"smtp"`
	SMS struct {
		Provider     string `yaml:"provider"`
		Endpoint     string `yaml:"endpoint"`
		Username     string `yaml:"username"`
		Token        string `yaml:"token"`
		Sender       string `yaml:"sender"`
		MessageParam string `yaml:"message_param"`
	} `yaml:"sms"`
	SendEnabled bool `yaml:"send_enabled"`
	Webhook     struct {
		URL    string `yaml:"url"`
		Secret string `yaml:"secret"`
	} `yaml:"webhook"`
	// Perla = the legacy Rails app doc-manager pushes generated records to (outbound API).
	Perla struct {
		BaseURL  string `yaml:"base_url"`  // e.g. http://localhost:3000 (empty = dry-run, log only)
		APIToken string `yaml:"api_token"` // optional bearer/api token
	} `yaml:"perla"`
}

func loadConfig(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var c Config
	if err := yaml.Unmarshal(b, &c); err != nil {
		return nil, err
	}
	if c.Server.Port == "" {
		c.Server.Port = "3005"
	}
	if c.Database.Path == "" {
		c.Database.Path = "data/doc-manager.db"
	}
	return &c, nil
}
