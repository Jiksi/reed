package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type SyncJob struct {
	ID              int64  `json:"id"`
	AccountID       string `json:"account_id"`
	AccountName     string `json:"account_name,omitempty"`
	ChatJID         string `json:"chat_jid"`
	ChatLabel       string `json:"chat_label,omitempty"`
	Status          string `json:"status"`
	RequestedChunks int    `json:"requested_chunks"`
	CompletedChunks int    `json:"completed_chunks"`
	MessagesAdded   int    `json:"messages_added"`
	OldestTS        int64  `json:"oldest_ts,omitempty"`
	ErrorMsg        string `json:"error_msg,omitempty"`
	StartedAt       int64  `json:"started_at"`
	UpdatedAt       int64  `json:"updated_at"`
}

func (s *Store) CreateSyncJob(ctx context.Context, chatJID string, requestedChunks int, status string) (SyncJob, error) {
	return s.CreateSyncJobForAccount(ctx, DefaultAccountID, chatJID, requestedChunks, status)
}

func (s *Store) CreateSyncJobForAccount(ctx context.Context, accountID, chatJID string, requestedChunks int, status string) (SyncJob, error) {
	accountID = NormalizeAccountID(accountID)
	now := time.Now().Unix()
	if status == "" {
		status = "running"
	}
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO sync_jobs (account_id, chat_jid, status, requested_chunks, completed_chunks, messages_added, started_at, updated_at)
		VALUES (?, ?, ?, ?, 0, 0, ?, ?)
	`, accountID, chatJID, status, requestedChunks, now, now)
	if err != nil {
		return SyncJob{}, fmt.Errorf("create sync job: %w", err)
	}
	id, _ := res.LastInsertId()
	var accName string
	_ = s.db.QueryRowContext(ctx, `SELECT name FROM accounts WHERE id = ?`, accountID).Scan(&accName)
	return SyncJob{
		ID:              id,
		AccountID:       accountID,
		AccountName:     accName,
		ChatJID:         chatJID,
		Status:          status,
		RequestedChunks: requestedChunks,
		StartedAt:       now,
		UpdatedAt:       now,
	}, nil
}

func (s *Store) UpdateSyncJob(ctx context.Context, jobID int64, status string, completedChunks, messagesAdded int, oldestTS int64) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE sync_jobs
		SET status = ?, completed_chunks = ?, messages_added = ?, oldest_ts = ?, updated_at = ?
		WHERE id = ?
	`, status, completedChunks, messagesAdded, oldestTS, time.Now().Unix(), jobID)
	if err != nil {
		return fmt.Errorf("update sync job %d: %w", jobID, err)
	}
	return nil
}

func (s *Store) FinishSyncJob(ctx context.Context, jobID int64, status string, completedChunks, messagesAdded int, oldestTS int64, errMsg string) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE sync_jobs
		SET status = ?, completed_chunks = ?, messages_added = ?, oldest_ts = ?, error_msg = NULLIF(?, ''), updated_at = ?
		WHERE id = ?
	`, status, completedChunks, messagesAdded, oldestTS, errMsg, time.Now().Unix(), jobID)
	if err != nil {
		return fmt.Errorf("finish sync job %d: %w", jobID, err)
	}
	return nil
}

func (s *Store) ListSyncJobs(ctx context.Context, limit int) ([]SyncJob, error) {
	return s.ListSyncJobsByAccount(ctx, "", limit)
}

func (s *Store) ListSyncJobsByAccount(ctx context.Context, accountID string, limit int) ([]SyncJob, error) {
	limit = clampLimit(limit, 30, 100)
	where := ""
	var args []any
	if acc := strings.TrimSpace(accountID); acc != "" && !strings.EqualFold(acc, "all") {
		where = ` WHERE j.account_id = ?`
		args = append(args, acc)
	}
	args = append(args, limit)

	rows, err := s.db.QueryContext(ctx, `
		SELECT j.id, j.account_id, COALESCE(acc.name, j.account_id), j.chat_jid, COALESCE(a.label, d.name, j.chat_jid), j.status,
		       j.requested_chunks, j.completed_chunks, j.messages_added,
		       COALESCE(j.oldest_ts, 0), COALESCE(j.error_msg, ''), j.started_at, j.updated_at
		FROM sync_jobs j
		LEFT JOIN accounts acc ON acc.id = j.account_id
		LEFT JOIN allowed_chats a ON a.account_id = j.account_id AND a.jid = j.chat_jid
		LEFT JOIN chat_directory d ON d.account_id = j.account_id AND d.jid = j.chat_jid`+where+`
		ORDER BY j.id DESC
		LIMIT ?
	`, args...)
	if err != nil {
		return nil, fmt.Errorf("list sync jobs: %w", err)
	}
	defer rows.Close()

	var out []SyncJob
	for rows.Next() {
		var j SyncJob
		var errMsg sql.NullString
		if err := rows.Scan(
			&j.ID, &j.AccountID, &j.AccountName, &j.ChatJID, &j.ChatLabel, &j.Status,
			&j.RequestedChunks, &j.CompletedChunks, &j.MessagesAdded,
			&j.OldestTS, &errMsg, &j.StartedAt, &j.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan sync job: %w", err)
		}
		j.ErrorMsg = errMsg.String
		out = append(out, j)
	}
	return out, rows.Err()
}

func (s *Store) MarkInterruptedJobsFailed(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE sync_jobs
		SET status = 'failed', error_msg = 'interrupted by service restart', updated_at = ?
		WHERE status IN ('queued', 'running')
	`, time.Now().Unix())
	return err
}
