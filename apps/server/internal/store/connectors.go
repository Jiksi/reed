package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/Jiksi/reed/apps/server/internal/config"
)

var validConnectorMediaTypes = []string{"image", "video", "document", "audio"}

type CrateConnectorConfig struct {
	Enabled       bool     `json:"enabled"`
	BaseURL       string   `json:"base_url"`
	Bucket        string   `json:"bucket"`
	Token         string   `json:"token,omitempty"`
	HasToken      bool     `json:"has_token"`
	TokenHint     string   `json:"token_hint,omitempty"`
	Prefix        string   `json:"prefix"`
	FallbackLocal bool     `json:"fallback_local"`
	MediaTypes    []string `json:"media_types"`
	ClearToken    bool     `json:"clear_token,omitempty"`
}

func DefaultCrateConnectorConfig() CrateConnectorConfig {
	return CrateConnectorConfig{
		Enabled:       false,
		BaseURL:       "http://127.0.0.1:8788",
		Bucket:        "reed-media",
		Prefix:        "",
		FallbackLocal: false,
		MediaTypes:    append([]string(nil), validConnectorMediaTypes...),
	}
}

func (c CrateConnectorConfig) Sanitized() CrateConnectorConfig {
	out := c
	tok := strings.TrimSpace(c.Token)
	out.HasToken = tok != ""
	out.TokenHint = maskToken(tok)
	out.Token = ""
	out.ClearToken = false
	if len(out.MediaTypes) == 0 {
		out.MediaTypes = append([]string(nil), validConnectorMediaTypes...)
	}
	return out
}

func maskToken(tok string) string {
	if tok == "" {
		return ""
	}
	if len(tok) < 10 {
		return "****"
	}
	return tok[:4] + "…" + tok[len(tok)-4:]
}

func normalizeMediaTypes(in []string) []string {
	allowed := map[string]bool{
		"image":    true,
		"video":    true,
		"document": true,
		"audio":    true,
	}
	seen := make(map[string]bool)
	out := make([]string, 0, len(in))
	for _, raw := range in {
		t := strings.ToLower(strings.TrimSpace(raw))
		if !allowed[t] || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	if len(out) == 0 {
		return append([]string(nil), validConnectorMediaTypes...)
	}
	return out
}

func normalizePrefix(raw string) string {
	trimmed := strings.TrimSpace(strings.ReplaceAll(raw, "\\", "/"))
	trimmed = strings.Trim(trimmed, "/")
	if trimmed == "" {
		return ""
	}
	cleaned := path.Clean("/" + trimmed)
	cleaned = strings.Trim(cleaned, "/")
	if cleaned == "" || cleaned == "." {
		return ""
	}
	return cleaned + "/"
}

func (c CrateConnectorConfig) Normalize() CrateConnectorConfig {
	out := c
	out.BaseURL = strings.TrimRight(strings.TrimSpace(out.BaseURL), "/")
	if out.BaseURL == "" {
		out.BaseURL = "http://127.0.0.1:8788"
	}
	out.Bucket = strings.TrimSpace(out.Bucket)
	if out.Bucket == "" {
		out.Bucket = "reed-media"
	}
	out.Token = strings.TrimSpace(out.Token)
	out.Prefix = normalizePrefix(out.Prefix)
	out.MediaTypes = normalizeMediaTypes(out.MediaTypes)
	out.HasToken = out.Token != ""
	out.TokenHint = maskToken(out.Token)
	return out
}

func (s *Store) GetCrateConnector(ctx context.Context) (CrateConnectorConfig, error) {
	cfg := DefaultCrateConnectorConfig()
	rows, err := s.db.QueryContext(ctx, `SELECT key, value FROM settings WHERE key LIKE 'connector_crate_%'`)
	if err != nil {
		return cfg, fmt.Errorf("get crate connector settings: %w", err)
	}
	defer rows.Close()

	kv := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return cfg, err
		}
		kv[k] = v
	}
	if err := rows.Err(); err != nil {
		return cfg, err
	}

	if v, ok := kv["connector_crate_enabled"]; ok {
		cfg.Enabled = v == "true"
	}
	if v, ok := kv["connector_crate_base_url"]; ok && strings.TrimSpace(v) != "" {
		cfg.BaseURL = strings.TrimRight(strings.TrimSpace(v), "/")
	}
	if v, ok := kv["connector_crate_bucket"]; ok && strings.TrimSpace(v) != "" {
		cfg.Bucket = strings.TrimSpace(v)
	}
	if v, ok := kv["connector_crate_token"]; ok {
		cfg.Token = strings.TrimSpace(v)
	}
	if v, ok := kv["connector_crate_prefix"]; ok {
		cfg.Prefix = normalizePrefix(v)
	}
	if v, ok := kv["connector_crate_fallback_local"]; ok {
		cfg.FallbackLocal = v == "true"
	}
	if v, ok := kv["connector_crate_media_types"]; ok {
		var mts []string
		if err := json.Unmarshal([]byte(v), &mts); err == nil {
			cfg.MediaTypes = normalizeMediaTypes(mts)
		}
	}

	return cfg.Normalize(), nil
}

func (s *Store) SaveCrateConnector(ctx context.Context, cfg CrateConnectorConfig) (CrateConnectorConfig, error) {
	token := strings.TrimSpace(cfg.Token)
	if cfg.ClearToken {
		token = ""
	} else if token == "" {
		existing, err := s.GetCrateConnector(ctx)
		if err == nil {
			token = existing.Token
		}
	}

	norm := cfg
	norm.Token = token
	norm.ClearToken = false
	norm = norm.Normalize()

	mtJSON, err := json.Marshal(norm.MediaTypes)
	if err != nil {
		return CrateConnectorConfig{}, err
	}

	entries := map[string]string{
		"connector_crate_configured":     "true",
		"connector_crate_enabled":        fmt.Sprintf("%t", norm.Enabled),
		"connector_crate_base_url":       norm.BaseURL,
		"connector_crate_bucket":         norm.Bucket,
		"connector_crate_token":          norm.Token,
		"connector_crate_prefix":         norm.Prefix,
		"connector_crate_fallback_local": fmt.Sprintf("%t", norm.FallbackLocal),
		"connector_crate_media_types":    string(mtJSON),
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return CrateConnectorConfig{}, fmt.Errorf("begin save crate connector tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	for k, v := range entries {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO settings (key, value) VALUES (?, ?)
			ON CONFLICT(key) DO UPDATE SET value = excluded.value
		`, k, v); err != nil {
			return CrateConnectorConfig{}, fmt.Errorf("save setting %q: %w", k, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return CrateConnectorConfig{}, fmt.Errorf("commit crate connector tx: %w", err)
	}
	return norm, nil
}

func (s *Store) SeedConnectorsFromConfigIfUnset(ctx context.Context, cfg *config.Config) error {
	if cfg == nil {
		return nil
	}
	c := cfg.Connectors.Crate
	if !c.Enabled && strings.TrimSpace(c.BaseURL) == "" && strings.TrimSpace(c.Token) == "" {
		return nil
	}

	var configured string
	err := s.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = 'connector_crate_configured'`).Scan(&configured)
	if err == nil && configured == "true" {
		return nil
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("check connector_crate_configured: %w", err)
	}

	_, err = s.SaveCrateConnector(ctx, CrateConnectorConfig{
		Enabled:       c.Enabled,
		BaseURL:       c.BaseURL,
		Bucket:        c.Bucket,
		Token:         c.Token,
		Prefix:        c.Prefix,
		FallbackLocal: c.FallbackLocal,
		MediaTypes:    c.MediaTypes,
	})
	return err
}

func (s *Store) CountMediaEnabledChats(ctx context.Context) (int, error) {
	var cnt int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM allowed_chats WHERE COALESCE(download_media, 0) != 0`).Scan(&cnt)
	if err != nil {
		return 0, fmt.Errorf("count media enabled chats: %w", err)
	}
	return cnt, nil
}
