package wa

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/Jiksi/reed/apps/server/internal/config"
	"github.com/Jiksi/reed/apps/server/internal/mediastore"
	"github.com/Jiksi/reed/apps/server/internal/privacy"
	"github.com/Jiksi/reed/apps/server/internal/store"
)

type ManagerConfig struct {
	Store            *store.Store
	Hub              *EventHub
	Logger           *slog.Logger
	DefaultSessionDB string
	SessionsDir      string
	MediaDir         string
	MediaStore       *mediastore.Manager
	Privacy          config.PrivacyConfig
}

type managedAccount struct {
	svc    *Service
	filter *privacy.Filter
}

// Manager orchestrates multiple isolated, strictly read-only WhatsApp accounts.
type Manager struct {
	cfg     ManagerConfig
	syncMgr *SyncManager

	mu      sync.RWMutex
	entries map[string]*managedAccount
	runCtx  context.Context
}

func NewManager(cfg ManagerConfig) *Manager {
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}
	if strings.TrimSpace(cfg.DefaultSessionDB) == "" {
		cfg.DefaultSessionDB = "data/session.db"
	}
	if strings.TrimSpace(cfg.SessionsDir) == "" {
		cfg.SessionsDir = filepath.Join(filepath.Dir(cfg.DefaultSessionDB), "sessions")
	}

	m := &Manager{
		cfg:     cfg,
		entries: make(map[string]*managedAccount),
		runCtx:  context.Background(),
	}
	m.syncMgr = NewMultiSyncManager(m.ServiceFor, cfg.Store, cfg.Hub, cfg.Logger)
	return m
}

func (m *Manager) SyncManager() *SyncManager {
	return m.syncMgr
}

func (m *Manager) SessionDBPathFor(account store.Account) string {
	if strings.TrimSpace(account.SessionPath) != "" {
		return account.SessionPath
	}
	if account.ID == store.DefaultAccountID {
		return m.cfg.DefaultSessionDB
	}
	return filepath.Join(m.cfg.SessionsDir, SanitizePathSegment(account.ID)+".db")
}

func (m *Manager) SessionDisplayPathFor(account store.Account) string {
	p := m.SessionDBPathFor(account)
	return filepath.ToSlash(p)
}

func (m *Manager) StartAll(ctx context.Context) error {
	m.mu.Lock()
	m.runCtx = ctx
	m.mu.Unlock()

	if err := m.cfg.Store.EnsureDefaultAccount(ctx); err != nil {
		return err
	}
	accounts, err := m.cfg.Store.ListAccounts(ctx)
	if err != nil {
		return err
	}
	for _, acc := range accounts {
		entry, err := m.ensureManagedAccount(ctx, acc)
		if err != nil {
			m.cfg.Logger.Error("failed to initialize whatsapp account", "account_id", acc.ID, "name", acc.Name, "err", err)
			continue
		}
		if err := entry.svc.Start(ctx); err != nil {
			m.cfg.Logger.Error("failed to start whatsapp account", "account_id", acc.ID, "name", acc.Name, "err", err)
		}
	}
	return nil
}

func (m *Manager) ensureManagedAccount(ctx context.Context, acc store.Account) (*managedAccount, error) {
	m.mu.RLock()
	existing := m.entries[acc.ID]
	runCtx := m.runCtx
	m.mu.RUnlock()
	if existing != nil {
		return existing, nil
	}

	sessionPath := m.SessionDBPathFor(acc)
	svc, err := NewServiceForAccount(ctx, acc.ID, sessionPath, m.cfg.Logger)
	if err != nil {
		return nil, fmt.Errorf("init wa service for account %q: %w", acc.ID, err)
	}
	svc.SetEventHub(m.cfg.Hub)
	svc.SetStore(m.cfg.Store)

	allowedChats, err := m.cfg.Store.GetAllowedChatsForAccount(ctx, acc.ID)
	if err != nil {
		svc.Disconnect()
		return nil, fmt.Errorf("load allowed chats for account %q: %w", acc.ID, err)
	}
	chatEntries := make([]privacy.ChatEntry, 0, len(allowedChats))
	for _, c := range allowedChats {
		chatEntries = append(chatEntries, privacy.ChatEntry{JID: c.JID, Label: c.Label})
	}
	filter := privacy.NewFilter(
		m.cfg.Privacy.Mode,
		m.cfg.Privacy.AllowGroups,
		m.cfg.Privacy.AllowStatus,
		m.cfg.Privacy.AllowNewsletters,
		chatEntries,
		svc,
	)

	if runCtx == nil {
		runCtx = context.Background()
	}
	RegisterIngestionHandler(runCtx, svc, filter, m.cfg.Store, m.cfg.Logger, HandlerOptions{
		Hub:        m.cfg.Hub,
		SyncMgr:    m.syncMgr,
		MediaDir:   m.cfg.MediaDir,
		MediaStore: m.cfg.MediaStore,
	})

	snap := svc.Status()
	if snap.Phone != "" || snap.PushName != "" {
		_ = m.cfg.Store.UpdateAccountIdentity(ctx, acc.ID, snap.Phone, snap.PushName)
	}

	entry := &managedAccount{svc: svc, filter: filter}
	m.mu.Lock()
	if prev := m.entries[acc.ID]; prev != nil {
		m.mu.Unlock()
		svc.Disconnect()
		return prev, nil
	}
	m.entries[acc.ID] = entry
	m.mu.Unlock()
	return entry, nil
}

func (m *Manager) ServiceFor(accountID string) *Service {
	accountID = store.NormalizeAccountID(accountID)
	m.mu.RLock()
	entry := m.entries[accountID]
	m.mu.RUnlock()
	if entry == nil {
		return nil
	}
	return entry.svc
}

func (m *Manager) AddAccount(ctx context.Context, name, color string) (store.Account, StatusSnapshot, error) {
	acc, err := m.cfg.Store.CreateAccount(ctx, name, color)
	if err != nil {
		return store.Account{}, StatusSnapshot{}, err
	}
	entry, err := m.ensureManagedAccount(ctx, acc)
	if err != nil {
		_, _ = m.cfg.Store.DeleteAccount(ctx, acc.ID)
		return store.Account{}, StatusSnapshot{}, err
	}
	m.mu.RLock()
	runCtx := m.runCtx
	m.mu.RUnlock()
	if runCtx == nil {
		runCtx = context.Background()
	}
	_ = entry.svc.Start(runCtx)
	snap := entry.svc.Status()
	if m.cfg.Hub != nil {
		m.cfg.Hub.Publish("accounts_updated", map[string]any{"action": "created", "account_id": acc.ID})
	}
	return acc, snap, nil
}

func (m *Manager) RemoveAccount(ctx context.Context, accountID string) error {
	acc, err := m.cfg.Store.GetAccount(ctx, accountID)
	if err != nil {
		return err
	}

	// Ensure we don't delete the last remaining account before tearing down its session.
	all, err := m.cfg.Store.ListAccounts(ctx)
	if err != nil {
		return err
	}
	if len(all) <= 1 {
		return fmt.Errorf("%w: cannot remove the last remaining account", store.ErrInvalidInput)
	}

	m.syncMgr.CancelAccountJobs(ctx, acc.ID)

	m.mu.Lock()
	entry := m.entries[acc.ID]
	delete(m.entries, acc.ID)
	m.mu.Unlock()

	if entry != nil && entry.svc != nil {
		entry.svc.DestroySession(ctx)
	} else {
		dbPath := m.SessionDBPathFor(acc)
		for _, suffix := range []string{"", "-wal", "-shm"} {
			if dbPath != "" {
				_ = os.Remove(dbPath + suffix)
			}
		}
	}

	if _, err := m.cfg.Store.DeleteAccount(ctx, acc.ID); err != nil {
		return err
	}

	safeAcc := SanitizePathSegment(acc.ID)
	if m.cfg.MediaStore != nil {
		_ = m.cfg.MediaStore.DeleteAccountMedia(ctx, safeAcc)
	} else if m.cfg.MediaDir != "" {
		_ = os.RemoveAll(filepath.Join(m.cfg.MediaDir, safeAcc))
	}

	if m.cfg.Hub != nil {
		m.cfg.Hub.Publish("accounts_updated", map[string]any{"action": "removed", "account_id": acc.ID})
		m.cfg.Hub.Publish("whitelist_updated", map[string]any{"removed_account": acc.ID})
	}
	return nil
}

func (m *Manager) ReloadFilter(ctx context.Context, accountID string) error {
	if strings.TrimSpace(accountID) == "" || strings.EqualFold(strings.TrimSpace(accountID), "all") {
		m.mu.RLock()
		ids := make([]string, 0, len(m.entries))
		for id := range m.entries {
			ids = append(ids, id)
		}
		m.mu.RUnlock()
		for _, id := range ids {
			if err := m.ReloadFilter(ctx, id); err != nil {
				return err
			}
		}
		return nil
	}

	accountID = store.NormalizeAccountID(accountID)
	m.mu.RLock()
	entry := m.entries[accountID]
	m.mu.RUnlock()
	if entry == nil || entry.filter == nil {
		return nil
	}
	allowed, err := m.cfg.Store.GetAllowedChatsForAccount(ctx, accountID)
	if err != nil {
		return err
	}
	chatEntries := make([]privacy.ChatEntry, 0, len(allowed))
	for _, a := range allowed {
		chatEntries = append(chatEntries, privacy.ChatEntry{JID: a.JID, Label: a.Label})
	}
	entry.filter.UpdateChats(chatEntries)
	return nil
}

func (m *Manager) AccountStatus(accountID string) StatusSnapshot {
	accountID = store.NormalizeAccountID(accountID)
	if svc := m.ServiceFor(accountID); svc != nil {
		return svc.Status()
	}
	return StatusSnapshot{
		AccountID: accountID,
		State:     "disconnected",
	}
}

func (m *Manager) AllStatuses() map[string]StatusSnapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make(map[string]StatusSnapshot, len(m.entries))
	for id, entry := range m.entries {
		if entry != nil && entry.svc != nil {
			out[id] = entry.svc.Status()
		}
	}
	return out
}

func (m *Manager) ConnectedCounts() (connected int, total int) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	total = len(m.entries)
	for _, entry := range m.entries {
		if entry != nil && entry.svc != nil && entry.svc.IsConnected() {
			connected++
		}
	}
	return connected, total
}

func (m *Manager) ReconnectAccount(ctx context.Context, accountID string) (StatusSnapshot, error) {
	acc, err := m.cfg.Store.GetAccount(ctx, accountID)
	if err != nil {
		return StatusSnapshot{}, err
	}
	entry, err := m.ensureManagedAccount(ctx, acc)
	if err != nil {
		return StatusSnapshot{}, err
	}
	if err := entry.svc.Reconnect(context.Background()); err != nil {
		return StatusSnapshot{}, err
	}
	return entry.svc.Status(), nil
}

func (m *Manager) LogoutAccount(ctx context.Context, accountID string) (StatusSnapshot, error) {
	acc, err := m.cfg.Store.GetAccount(ctx, accountID)
	if err != nil {
		return StatusSnapshot{}, err
	}
	m.syncMgr.CancelAccountJobs(ctx, acc.ID)
	svc := m.ServiceFor(acc.ID)
	if svc == nil {
		return StatusSnapshot{AccountID: acc.ID, State: "logged_out"}, nil
	}
	if err := svc.Logout(ctx); err != nil {
		return StatusSnapshot{}, err
	}
	return svc.Status(), nil
}

func (m *Manager) ResetSessionAccount(ctx context.Context, accountID string) (StatusSnapshot, error) {
	acc, err := m.cfg.Store.GetAccount(ctx, accountID)
	if err != nil {
		return StatusSnapshot{}, err
	}
	m.syncMgr.CancelAccountJobs(ctx, acc.ID)
	entry, err := m.ensureManagedAccount(ctx, acc)
	if err != nil {
		return StatusSnapshot{}, err
	}
	if err := entry.svc.ResetSession(ctx); err != nil {
		return StatusSnapshot{}, err
	}
	return entry.svc.Status(), nil
}

func (m *Manager) RefreshDirectoryAccount(ctx context.Context, accountID string) (int, error) {
	if strings.TrimSpace(accountID) == "" || strings.EqualFold(strings.TrimSpace(accountID), "all") {
		m.mu.RLock()
		svcs := make([]*Service, 0, len(m.entries))
		for _, e := range m.entries {
			if e != nil && e.svc != nil && e.svc.IsConnected() {
				svcs = append(svcs, e.svc)
			}
		}
		m.mu.RUnlock()
		if len(svcs) == 0 {
			return 0, fmt.Errorf("whatsapp is not connected")
		}
		total := 0
		var lastErr error
		for _, svc := range svcs {
			n, err := svc.RefreshDirectory(ctx, m.cfg.Store)
			if err != nil {
				lastErr = err
				continue
			}
			total += n
		}
		if total == 0 && lastErr != nil {
			return 0, lastErr
		}
		return total, nil
	}

	acc, err := m.cfg.Store.GetAccount(ctx, accountID)
	if err != nil {
		return 0, err
	}
	svc := m.ServiceFor(acc.ID)
	if svc == nil {
		return 0, fmt.Errorf("whatsapp service is not active for account %q", acc.ID)
	}
	return svc.RefreshDirectory(ctx, m.cfg.Store)
}

func (m *Manager) GetGroupMembersAccount(ctx context.Context, accountID, groupJID string) ([]GroupMemberInfo, error) {
	svc := m.ServiceFor(accountID)
	if svc == nil {
		return nil, fmt.Errorf("whatsapp is not connected")
	}
	return svc.GetGroupMembers(ctx, groupJID)
}

func (m *Manager) SetAccountPaused(ctx context.Context, accountID string, paused bool) error {
	acc, err := m.cfg.Store.GetAccount(ctx, accountID)
	if err != nil {
		return err
	}
	if err := m.cfg.Store.SetAccountPaused(ctx, acc.ID, paused); err != nil {
		return err
	}
	if paused {
		m.syncMgr.CancelAccountJobs(ctx, acc.ID)
	}
	if m.cfg.Hub != nil {
		m.cfg.Hub.Publish("accounts_updated", map[string]any{"action": "paused", "account_id": acc.ID, "paused": paused})
	}
	return nil
}

func (m *Manager) ResetAllSessions(ctx context.Context) error {
	m.mu.Lock()
	entries := make(map[string]*managedAccount, len(m.entries))
	for k, v := range m.entries {
		entries[k] = v
	}
	m.entries = make(map[string]*managedAccount)
	m.mu.Unlock()

	for id, entry := range entries {
		m.syncMgr.CancelAccountJobs(ctx, id)
		if entry != nil && entry.svc != nil {
			entry.svc.DestroySession(ctx)
		}
	}
	if m.cfg.SessionsDir != "" {
		_ = os.RemoveAll(m.cfg.SessionsDir)
	}
	// Recreate fresh default session after store ResetAllData runs (or right now).
	if err := m.cfg.Store.EnsureDefaultAccount(ctx); err != nil {
		return err
	}
	defAcc, err := m.cfg.Store.GetAccount(ctx, store.DefaultAccountID)
	if err != nil {
		return err
	}
	entry, err := m.ensureManagedAccount(ctx, defAcc)
	if err != nil {
		return err
	}
	return entry.svc.Start(context.Background())
}

func (m *Manager) DisconnectAll() {
	m.mu.Lock()
	entries := make([]*managedAccount, 0, len(m.entries))
	for _, e := range m.entries {
		entries = append(entries, e)
	}
	m.mu.Unlock()

	for _, e := range entries {
		if e != nil && e.svc != nil {
			e.svc.Disconnect()
		}
	}
}

// Backward-compatible WAStatusProvider / WAController methods (operate on primary/default account).

func (m *Manager) IsConnected() bool {
	connected, _ := m.ConnectedCounts()
	return connected > 0
}

func (m *Manager) Status() StatusSnapshot {
	if svc := m.ServiceFor(store.DefaultAccountID); svc != nil {
		return svc.Status()
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, e := range m.entries {
		if e != nil && e.svc != nil {
			return e.svc.Status()
		}
	}
	return StatusSnapshot{AccountID: store.DefaultAccountID, State: "disconnected"}
}

func (m *Manager) Reconnect(ctx context.Context) error {
	_, err := m.ReconnectAccount(ctx, store.DefaultAccountID)
	return err
}

func (m *Manager) Logout(ctx context.Context) error {
	_, err := m.LogoutAccount(ctx, store.DefaultAccountID)
	return err
}

func (m *Manager) ResetSession(ctx context.Context) error {
	_, err := m.ResetSessionAccount(ctx, store.DefaultAccountID)
	return err
}

func (m *Manager) RefreshDirectory(ctx context.Context, _ *store.Store) (int, error) {
	return m.RefreshDirectoryAccount(ctx, "")
}

func (m *Manager) GetGroupMembers(ctx context.Context, groupJID string) ([]GroupMemberInfo, error) {
	return m.GetGroupMembersAccount(ctx, store.DefaultAccountID, groupJID)
}
