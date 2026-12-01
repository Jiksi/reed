package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config holds the full wa-reader configuration loaded from YAML.
type Config struct {
	Server  ServerConfig  `yaml:"server"`
	Storage StorageConfig `yaml:"storage"`
	Privacy PrivacyConfig `yaml:"privacy"`
	Tokens  []TokenConfig `yaml:"tokens"`
	Audit   AuditConfig   `yaml:"audit"`
}

// ServerConfig configures the local HTTP API server.
type ServerConfig struct {
	Listen string `yaml:"listen"`
}

// StorageConfig configures SQLite database file paths.
type StorageConfig struct {
	MessagesDB string `yaml:"messages_db"`
	SessionDB  string `yaml:"session_db"`
}

// PrivacyConfig configures allowlist/denylist filtering and redaction.
type PrivacyConfig struct {
	Mode             string       `yaml:"mode"`
	AllowGroups      bool         `yaml:"allow_groups"`
	AllowStatus      bool         `yaml:"allow_status"`
	AllowNewsletters bool         `yaml:"allow_newsletters"`
	MaxAgeDays       int          `yaml:"max_age_days"`
	Chats            []ChatConfig `yaml:"chats"`
	Redact           RedactConfig `yaml:"redact"`
	MaxTextLen       int          `yaml:"max_text_len"`
}

// ChatConfig maps a WhatsApp JID to a human-readable label.
type ChatConfig struct {
	JID   string `yaml:"jid"`
	Label string `yaml:"label"`
}

// RedactConfig configures output redaction rules.
type RedactConfig struct {
	CardNumbers bool     `yaml:"card_numbers"`
	OTP         bool     `yaml:"otp"`
	Keywords    []string `yaml:"keywords"`
}

// TokenConfig defines a scoped API bearer token via its SHA-256 hash.
type TokenConfig struct {
	Name       string   `yaml:"name"`
	SHA256     string   `yaml:"sha256"`
	Chats      []string `yaml:"chats"`
	MaxAgeDays int      `yaml:"max_age_days"`
}

// AuditConfig configures API access audit logging.
type AuditConfig struct {
	Enabled       bool `yaml:"enabled"`
	RetentionDays int  `yaml:"retention_days"`
}

// Default returns a Config populated with safe default values.
func Default() *Config {
	return &Config{
		Server: ServerConfig{
			Listen: "127.0.0.1:8787",
		},
		Storage: StorageConfig{
			MessagesDB: "data/messages.db",
			SessionDB:  "data/session.db",
		},
		Privacy: PrivacyConfig{
			Mode:       "allowlist",
			MaxAgeDays: 90,
			MaxTextLen: 1000,
			Redact: RedactConfig{
				CardNumbers: true,
				OTP:         true,
			},
		},
		Audit: AuditConfig{
			Enabled:       true,
			RetentionDays: 180,
		},
	}
}

// Load reads and parses a YAML configuration file, applying defaults for omitted fields.
func Load(path string) (*Config, error) {
	cfg := Default()
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %q: %w", path, err)
	}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config %q: %w", path, err)
	}
	if cfg.Privacy.Mode == "" {
		cfg.Privacy.Mode = "allowlist"
	}
	if cfg.Privacy.MaxAgeDays <= 0 {
		cfg.Privacy.MaxAgeDays = 90
	}
	if cfg.Privacy.MaxTextLen <= 0 {
		cfg.Privacy.MaxTextLen = 1000
	}
	return cfg, nil
}

// Save writes cfg back to path as YAML.
func Save(path string, cfg *Config) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("write config %q: %w", path, err)
	}
	return nil
}
