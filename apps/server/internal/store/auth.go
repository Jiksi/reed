package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

type PasskeyRecord struct {
	ID             string `json:"id"`
	Label          string `json:"label"`
	CredentialJSON string `json:"-"`
	CreatedAt      int64  `json:"created_at"`
	LastUsedAt     int64  `json:"last_used_at,omitempty"`
}

type AdminSession struct {
	TokenHash  string `json:"-"`
	PasskeyID  string `json:"passkey_id"`
	UserAgent  string `json:"user_agent"`
	IPAddr     string `json:"ip_addr"`
	CreatedAt  int64  `json:"created_at"`
	ExpiresAt  int64  `json:"expires_at"`
	LastSeenAt int64  `json:"last_seen_at"`
}

type AdminInvite struct {
	TokenHash string `json:"-"`
	Note      string `json:"note"`
	CreatedAt int64  `json:"created_at"`
	ExpiresAt int64  `json:"expires_at"`
	UsedAt    int64  `json:"used_at,omitempty"`
}

func (s *Store) ListPasskeys(ctx context.Context) ([]PasskeyRecord, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, label, credential_json, created_at, COALESCE(last_used_at, 0)
		FROM admin_passkeys
		ORDER BY created_at DESC, id ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("list passkeys: %w", err)
	}
	defer rows.Close()

	var out []PasskeyRecord
	for rows.Next() {
		var rec PasskeyRecord
		if err := rows.Scan(&rec.ID, &rec.Label, &rec.CredentialJSON, &rec.CreatedAt, &rec.LastUsedAt); err != nil {
			return nil, fmt.Errorf("scan passkey: %w", err)
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (s *Store) CountPasskeys(ctx context.Context) (int, error) {
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_passkeys`).Scan(&n); err != nil {
		return 0, fmt.Errorf("count passkeys: %w", err)
	}
	return n, nil
}

func (s *Store) CreatePasskey(ctx context.Context, id, label, credentialJSON string) (PasskeyRecord, error) {
	id = strings.TrimSpace(id)
	label = strings.TrimSpace(label)
	if id == "" {
		return PasskeyRecord{}, fmt.Errorf("passkey id is required")
	}
	if label == "" {
		label = "Passkey"
	}
	now := time.Now().Unix()
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO admin_passkeys (id, label, credential_json, created_at)
		VALUES (?, ?, ?, ?)
	`, id, label, credentialJSON, now); err != nil {
		return PasskeyRecord{}, fmt.Errorf("create passkey: %w", err)
	}
	return PasskeyRecord{
		ID:             id,
		Label:          label,
		CredentialJSON: credentialJSON,
		CreatedAt:      now,
	}, nil
}

func (s *Store) UpdatePasskeyCredential(ctx context.Context, id, credentialJSON string) error {
	now := time.Now().Unix()
	res, err := s.db.ExecContext(ctx, `
		UPDATE admin_passkeys
		SET credential_json = ?, last_used_at = ?
		WHERE id = ?
	`, credentialJSON, now, id)
	if err != nil {
		return fmt.Errorf("update passkey credential: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s *Store) RenamePasskey(ctx context.Context, id, label string) (bool, error) {
	label = strings.TrimSpace(label)
	if label == "" {
		return false, fmt.Errorf("label is required")
	}
	res, err := s.db.ExecContext(ctx, `UPDATE admin_passkeys SET label = ? WHERE id = ?`, label, id)
	if err != nil {
		return false, fmt.Errorf("rename passkey: %w", err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (s *Store) DeletePasskey(ctx context.Context, id string) (bool, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM admin_passkeys WHERE id = ?`, id)
	if err != nil {
		return false, fmt.Errorf("delete passkey: %w", err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (s *Store) CreateAdminSession(ctx context.Context, tokenHash, passkeyID, userAgent, ipAddr string, ttl time.Duration) (AdminSession, error) {
	now := time.Now().Unix()
	exp := now + int64(ttl.Seconds())
	if exp <= now {
		exp = now + int64((7 * 24 * time.Hour).Seconds())
	}
	_, _ = s.DeleteExpiredAdminSessions(ctx)
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO admin_sessions (token_hash, passkey_id, user_agent, ip_addr, created_at, expires_at, last_seen_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, tokenHash, passkeyID, userAgent, ipAddr, now, exp, now); err != nil {
		return AdminSession{}, fmt.Errorf("create admin session: %w", err)
	}
	return AdminSession{
		TokenHash:  tokenHash,
		PasskeyID:  passkeyID,
		UserAgent:  userAgent,
		IPAddr:     ipAddr,
		CreatedAt:  now,
		ExpiresAt:  exp,
		LastSeenAt: now,
	}, nil
}

func (s *Store) GetAdminSession(ctx context.Context, tokenHash string) (AdminSession, bool, error) {
	now := time.Now().Unix()
	var sess AdminSession
	err := s.db.QueryRowContext(ctx, `
		SELECT token_hash, COALESCE(passkey_id, ''), user_agent, ip_addr, created_at, expires_at, last_seen_at
		FROM admin_sessions
		WHERE token_hash = ? AND expires_at > ?
	`, tokenHash, now).Scan(
		&sess.TokenHash,
		&sess.PasskeyID,
		&sess.UserAgent,
		&sess.IPAddr,
		&sess.CreatedAt,
		&sess.ExpiresAt,
		&sess.LastSeenAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return AdminSession{}, false, nil
	}
	if err != nil {
		return AdminSession{}, false, fmt.Errorf("get admin session: %w", err)
	}
	return sess, true, nil
}

func (s *Store) TouchAdminSession(ctx context.Context, tokenHash string) error {
	now := time.Now().Unix()
	_, err := s.db.ExecContext(ctx, `UPDATE admin_sessions SET last_seen_at = ? WHERE token_hash = ?`, now, tokenHash)
	return err
}

func (s *Store) DeleteAdminSession(ctx context.Context, tokenHash string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM admin_sessions WHERE token_hash = ?`, tokenHash)
	return err
}

func (s *Store) DeleteAllAdminSessions(ctx context.Context) (int64, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM admin_sessions`)
	if err != nil {
		return 0, fmt.Errorf("delete all admin sessions: %w", err)
	}
	n, _ := res.RowsAffected()
	return n, nil
}

func (s *Store) DeleteExpiredAdminSessions(ctx context.Context) (int64, error) {
	now := time.Now().Unix()
	res, err := s.db.ExecContext(ctx, `DELETE FROM admin_sessions WHERE expires_at <= ?`, now)
	if err != nil {
		return 0, fmt.Errorf("delete expired admin sessions: %w", err)
	}
	n, _ := res.RowsAffected()
	return n, nil
}

func (s *Store) CreateAdminInvite(ctx context.Context, tokenHash, note string, ttl time.Duration) (AdminInvite, error) {
	now := time.Now().Unix()
	if ttl == 0 {
		ttl = 15 * time.Minute
	}
	exp := now + int64(ttl.Seconds())
	_, _ = s.db.ExecContext(ctx, `DELETE FROM admin_invites WHERE expires_at <= ? AND used_at IS NULL`, now)
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO admin_invites (token_hash, note, created_at, expires_at)
		VALUES (?, ?, ?, ?)
	`, tokenHash, strings.TrimSpace(note), now, exp); err != nil {
		return AdminInvite{}, fmt.Errorf("create admin invite: %w", err)
	}
	return AdminInvite{
		TokenHash: tokenHash,
		Note:      strings.TrimSpace(note),
		CreatedAt: now,
		ExpiresAt: exp,
	}, nil
}

func (s *Store) GetValidAdminInvite(ctx context.Context, tokenHash string) (AdminInvite, bool, error) {
	now := time.Now().Unix()
	var inv AdminInvite
	err := s.db.QueryRowContext(ctx, `
		SELECT token_hash, note, created_at, expires_at, COALESCE(used_at, 0)
		FROM admin_invites
		WHERE token_hash = ? AND used_at IS NULL AND expires_at > ?
	`, tokenHash, now).Scan(
		&inv.TokenHash,
		&inv.Note,
		&inv.CreatedAt,
		&inv.ExpiresAt,
		&inv.UsedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return AdminInvite{}, false, nil
	}
	if err != nil {
		return AdminInvite{}, false, fmt.Errorf("get admin invite: %w", err)
	}
	return inv, true, nil
}

func (s *Store) ConsumeAdminInvite(ctx context.Context, tokenHash string) (bool, error) {
	now := time.Now().Unix()
	res, err := s.db.ExecContext(ctx, `
		UPDATE admin_invites
		SET used_at = ?
		WHERE token_hash = ? AND used_at IS NULL AND expires_at > ?
	`, now, tokenHash, now)
	if err != nil {
		return false, fmt.Errorf("consume admin invite: %w", err)
	}
	n, _ := res.RowsAffected()
	return n == 1, nil
}
