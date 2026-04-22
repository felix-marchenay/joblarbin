package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	Candidate    CandidateConfig    `json:"candidate"`
	Sources      SourcesConfig      `json:"sources"`
	Notification NotificationConfig `json:"notification"`
	SMTP         SMTPConfig         `json:"smtp"`
	Claude       ClaudeConfig       `json:"claude"`
	Database     DatabaseConfig     `json:"database"`
}

type CandidateConfig struct {
	Name              string `json:"name"`
	Email             string `json:"email"`
	PreferencesPrompt string `json:"preferences_prompt"`
}

type SourcesConfig struct {
	ScrapeInterval string `json:"scrape_interval"`
}

type NotificationConfig struct {
	SendInterval string `json:"send_interval"`
	MinScore     int    `json:"min_score"`
}

type SMTPConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type ClaudeConfig struct {
	APIKey string `json:"api_key"`
	Model  string `json:"model"`
}

type DatabaseConfig struct {
	DSN string `json:"dsn"`
}

func Load(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var cfg Config
	if err := json.NewDecoder(f).Decode(&cfg); err != nil {
		return nil, err
	}

	if v := os.Getenv("DATABASE_DSN"); v != "" {
		cfg.Database.DSN = v
	}
	if v := os.Getenv("CLAUDE_API_KEY"); v != "" {
		cfg.Claude.APIKey = v
	}
	if v := os.Getenv("SMTP_PASSWORD"); v != "" {
		cfg.SMTP.Password = v
	}

	return &cfg, nil
}
