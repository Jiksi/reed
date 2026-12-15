package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// SyncJob tracks an on-demand history backfill operation for a WhatsApp chat.
type SyncJob struct {
	ID              int64  `json:"id"`
	ChatJID         string `json:"chat_jid"`
	ChatLabel       string `json:"chat_label,omitempty"`
	Status          string `json:"status"` // queued | running | completed | cancelled | failed
	RequestedChunks int    `json:"requested_chunks"`
	CompletedChunks int    `json:"completed_chunks"`
	MessagesAdded   int    `json:"messages_added"`
	OldestTS        int64  `json:"oldest_ts,omitempty"`
	ErrorMsg        string `json:"error_msg,omitempty"`
	StartedAt       int64  `json:"started_at"`
	UpdatedAt       int64  `json:"updated_at"`
}

// CreateSyncJob inserts a new sync_jobs record.
func (s *Store) CreateSyncJob(ctx context.Context, chatJID string, requestedChunks int, status string) (SyncJob, error) {
	now := time.Now().Unix()
	if status == "" {
		status = "running"
	}
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO sync_jobs (chat_jid, status, requested_chunks, completed_chunks, messages_added, started_at, updated_at)
		VALUES (?, ?, ?, 0, 0, ?, ?)
	`, chatJID, status, requestedChunks, now, now)
	if err != nil {
		return SyncJob{}, fmt.Errorf("create sync job: %w", err)
	}
	id, _ := res.LastInsertId()
	return SyncJob{
		ID:              id,
		ChatJID:         chatJID,
		Status:          status,
		RequestedChunks: requestedChunks,
		StartedAt:       now,
		UpdatedAt:       now,
	}, nil
}

// UpdateSyncJob updates progress fields for a sync job.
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

// FinishSyncJob marks a sync job with its terminal status and optional error message.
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

// ListSyncJobs returns recent sync jobs enriched with chat labels.
func (s *Store) ListSyncJobs(ctx context.Context, limit int) ([]SyncJob, error) {
	limit = clampLimit(limit, 30, 100)
	rows, err := s.db.QueryContext(ctx, `
		SELECT j.id, j.chat_jid, COALESCE(a.label, d.name, j.chat_jid), j.status,
		       j.requested_chunks, j.completed_chunks, j.messages_added,
		       COALESCE(j.oldest_ts, 0), COALESCE(j.error_msg, ''), j.started_at, j.updated_at
		FROM sync_jobs j
		LEFT JOIN allowed_chats a ON a.jid = j.chat_jid
		LEFT JOIN chat_directory d ON d.jid = j.chat_jid
		ORDER BY j.id DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("list sync jobs: %w", err)
	}
	defer rows.Close()

	var out []SyncJob
	for rows.Next() {
		var j SyncJob
		var errMsg sql.NullString
		if err := rows.Scan(
			&j.ID, &j.ChatJID, &j.ChatLabel, &j.Status,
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

// MarkInterruptedJobsFailed marks any leftover running/queued jobs from a previous run as failed.
func (s *Store) MarkInterruptedJobsFailed(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE sync_jobs
		SET status = 'failed', error_msg = 'interrupted by service restart', updated_at = ?
		WHERE status IN ('queued', 'running')
	`, time.Now().Unix())
	return err
}
