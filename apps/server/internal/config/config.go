package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server     ServerConfig     `yaml:"server"`
	Auth       AuthConfig       `yaml:"auth,omitempty"`
	Storage    StorageConfig    `yaml:"storage"`
	Privacy    PrivacyConfig    `yaml:"privacy"`
	Tokens     []TokenConfig    `yaml:"tokens"`
	Audit      AuditConfig      `yaml:"audit"`
	Connectors ConnectorsConfig `yaml:"connectors"`
}

type ConnectorsConfig struct {
	Crate CrateConnectorFileConfig `yaml:"crate"`
}

type CrateConnectorFileConfig struct {
	Enabled       bool     `yaml:"enabled"`
	BaseURL       string   `yaml:"base_url"`
	Bucket        string   `yaml:"bucket"`
	Token         string   `yaml:"token"`
	Prefix        string   `yaml:"prefix"`
	FallbackLocal bool     `yaml:"fallback_local"`
	MediaTypes    []string `yaml:"media_types"`
}

type ServerConfig struct {
	Listen    string `yaml:"listen"`
	PublicURL string `yaml:"public_url,omitempty"`
}

type AuthConfig struct {
	RequirePasskey  *bool `yaml:"require_passkey,omitempty"`
	SessionTTLHours int   `yaml:"session_ttl_hours,omitempty"`
}

func (a AuthConfig) IsPasskeyRequired() bool {
	if a.RequirePasskey == nil {
		return true
	}
	return *a.RequirePasskey
}

func (a AuthConfig) EffectiveSessionTTL() time.Duration {
	if a.SessionTTLHours > 0 {
		return time.Duration(a.SessionTTLHours) * time.Hour
	}
	return 168 * time.Hour
}

type StorageConfig struct {
	MessagesDB string `yaml:"messages_db"`
	SessionDB  string `yaml:"session_db"`
}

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

type ChatConfig struct {
	JID   string `yaml:"jid"`
	Label string `yaml:"label"`
}

type RedactConfig struct {
	CardNumbers bool     `yaml:"card_numbers"`
	OTP         bool     `yaml:"otp"`
	Keywords    []string `yaml:"keywords"`
}

type TokenConfig struct {
	Name       string   `yaml:"name"`
	SHA256     string   `yaml:"sha256"`
	Chats      []string `yaml:"chats"`
	Groups     []string `yaml:"groups,omitempty"`
	Accounts   []string `yaml:"accounts,omitempty"`
	MaxAgeDays int      `yaml:"max_age_days"`
}

type AuditConfig struct {
	Enabled       bool `yaml:"enabled"`
	RetentionDays int  `yaml:"retention_days"`
}

func Default() *Config {
	reqPasskey := true
	return &Config{
		Server: ServerConfig{
			Listen: "127.0.0.1:8787",
		},
		Auth: AuthConfig{
			RequirePasskey:  &reqPasskey,
			SessionTTLHours: 168,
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

func Load(path string) (*Config, error) {
	cfg := Default()
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %q: %w", path, err)
	}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config %q: %w", path, err)
	}
	if envPublicURL := strings.TrimSpace(os.Getenv("REED_PUBLIC_URL")); envPublicURL != "" {
		cfg.Server.PublicURL = envPublicURL
	}
	cfg.Server.PublicURL = strings.TrimRight(strings.TrimSpace(cfg.Server.PublicURL), "/")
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
