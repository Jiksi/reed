package store

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// AppSettings holds global privacy, redaction, retention, and media settings persisted in SQLite.
type AppSettings struct {
	MaxAgeDays          int      `json:"max_age_days"`
	MaxTextLen          int      `json:"max_text_len"`
	RedactCardNumbers   bool     `json:"redact_card_numbers"`
	RedactOTP           bool     `json:"redact_otp"`
	RedactKeywords      []string `json:"redact_keywords"`
	DownloadMediaGlobal bool     `json:"download_media_global"`
	MediaMaxMB          int      `json:"media_max_mb"`
	AuditEnabled              bool     `json:"audit_enabled"`
	AuditRetentionDays        int      `json:"audit_retention_days"`
	AutoWhitelistGroupMembers bool     `json:"auto_whitelist_group_members"`
	Paused                    bool     `json:"paused"`
}

// DefaultAppSettings returns safe defaults matching v1 config.yaml behavior.
func DefaultAppSettings() AppSettings {
	return AppSettings{
		MaxAgeDays:          90,
		MaxTextLen:          1000,
		RedactCardNumbers:   true,
		RedactOTP:           true,
		RedactKeywords:      []string{"password", "pin", "cvv", "kode verifikasi"},
		DownloadMediaGlobal: false,
		MediaMaxMB:          20,
		AuditEnabled:        true,
		AuditRetentionDays:  180,
		Paused:              false,
	}
}

// GetAppSettings loads settings from SQLite with safe defaults for missing keys.
func (s *Store) GetAppSettings(ctx context.Context) (AppSettings, error) {
	cfg := DefaultAppSettings()
	rows, err := s.db.QueryContext(ctx, `SELECT key, value FROM settings`)
	if err != nil {
		return cfg, fmt.Errorf("get settings: %w", err)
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

	if v, ok := kv["max_age_days"]; ok {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.MaxAgeDays = n
		}
	}
	if v, ok := kv["max_text_len"]; ok {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.MaxTextLen = n
		}
	}
	if v, ok := kv["redact_card_numbers"]; ok {
		cfg.RedactCardNumbers = v == "true"
	}
	if v, ok := kv["redact_otp"]; ok {
		cfg.RedactOTP = v == "true"
	}
	if v, ok := kv["redact_keywords"]; ok {
		var kws []string
		if err := json.Unmarshal([]byte(v), &kws); err == nil {
			cfg.RedactKeywords = kws
		}
	}
	if v, ok := kv["download_media_global"]; ok {
		cfg.DownloadMediaGlobal = v == "true"
	}
	if v, ok := kv["media_max_mb"]; ok {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.MediaMaxMB = n
		}
	}
	if v, ok := kv["audit_enabled"]; ok {
		cfg.AuditEnabled = v == "true"
	}
	if v, ok := kv["audit_retention_days"]; ok {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			cfg.AuditRetentionDays = n
		}
	}
	if v, ok := kv["auto_whitelist_group_members"]; ok {
		cfg.AutoWhitelistGroupMembers = v == "true"
	}
	if v, ok := kv["paused"]; ok {
		cfg.Paused = v == "true"
	}
	if cfg.RedactKeywords == nil {
		cfg.RedactKeywords = []string{}
	}
	return cfg, nil
}

// SaveAppSettings persists all editable settings keys into SQLite.
func (s *Store) SaveAppSettings(ctx context.Context, cfg AppSettings) error {
	if cfg.MaxTextLen <= 0 {
		cfg.MaxTextLen = 1000
	}
	if cfg.MediaMaxMB <= 0 {
		cfg.MediaMaxMB = 20
	}
	cleanKw := make([]string, 0, len(cfg.RedactKeywords))
	seen := make(map[string]struct{})
	for _, kw := range cfg.RedactKeywords {
		trimmed := strings.TrimSpace(kw)
		if trimmed == "" {
			continue
		}
		low := strings.ToLower(trimmed)
		if _, ok := seen[low]; ok {
			continue
		}
		seen[low] = struct{}{}
		cleanKw = append(cleanKw, trimmed)
	}
	kwJSON, err := json.Marshal(cleanKw)
	if err != nil {
		return err
	}

	entries := map[string]string{
		"max_age_days":          strconv.Itoa(cfg.MaxAgeDays),
		"max_text_len":          strconv.Itoa(cfg.MaxTextLen),
		"redact_card_numbers":   strconv.FormatBool(cfg.RedactCardNumbers),
		"redact_otp":            strconv.FormatBool(cfg.RedactOTP),
		"redact_keywords":       string(kwJSON),
		"download_media_global": strconv.FormatBool(cfg.DownloadMediaGlobal),
		"media_max_mb":          strconv.Itoa(cfg.MediaMaxMB),
		"audit_enabled":                strconv.FormatBool(cfg.AuditEnabled),
		"audit_retention_days":         strconv.Itoa(cfg.AuditRetentionDays),
		"auto_whitelist_group_members": strconv.FormatBool(cfg.AutoWhitelistGroupMembers),
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin save settings tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	for k, v := range entries {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO settings (key, value) VALUES (?, ?)
			ON CONFLICT(key) DO UPDATE SET value = excluded.value
		`, k, v); err != nil {
			return fmt.Errorf("save setting %q: %w", k, err)
		}
	}
	return tx.Commit()
}
