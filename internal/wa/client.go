package wa

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Jiksi/reed/internal/store"
	"github.com/mdp/qrterminal/v3"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/appstate"
	wastore "go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	_ "modernc.org/sqlite"
)

// StatusSnapshot describes the live WhatsApp connection state for the Web UI.
type StatusSnapshot struct {
	State       string `json:"state"` // disconnected | connecting | qr_pending | connected | logged_out | error
	QRCode      string `json:"qr_code,omitempty"`
	Phone       string `json:"phone,omitempty"`
	PushName    string `json:"push_name,omitempty"`
	LastError   string `json:"last_error,omitempty"`
	ConnectedAt int64  `json:"connected_at,omitempty"`
}

// Service manages the read-only WhatsApp client lifecycle and session store.
type Service struct {
	Client        *whatsmeow.Client
	Container     *sqlstore.Container
	sessionDBPath string
	log           *slog.Logger
	hub           *EventHub
	store         *store.Store

	mu          sync.RWMutex
	status      StatusSnapshot
	connCancel  context.CancelFunc
	connectLoop bool
	handlers    []whatsmeow.EventHandler
	needsReset  bool
}

func openSessionContainer(ctx context.Context, sessionDBPath string) (*sqlstore.Container, *wastore.Device, error) {
	dir := filepath.Dir(sessionDBPath)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, nil, fmt.Errorf("create session dir %q: %w", dir, err)
	}

	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)", filepath.ToSlash(sessionDBPath))
	container, err := sqlstore.New(ctx, "sqlite", dsn, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("open session store: %w", err)
	}

	if err := os.Chmod(sessionDBPath, 0o600); err != nil && !os.IsNotExist(err) {
		_ = container.Close()
		return nil, nil, fmt.Errorf("chmod session db: %w", err)
	}

	deviceStore, err := container.GetFirstDevice(ctx)
	if err != nil {
		_ = container.Close()
		return nil, nil, fmt.Errorf("get first device: %w", err)
	}
	return container, deviceStore, nil
}

// NewService initializes the SQLite session store and creates a whatsmeow client.
// It never logs message contents and never calls any send or mutation methods.
func NewService(ctx context.Context, sessionDBPath string, logger *slog.Logger) (*Service, error) {
	if logger == nil {
		logger = slog.Default()
	}

	wastore.DeviceProps.Os = new("reed")
	wastore.DeviceProps.RequireFullSync = new(true)
	if wastore.DeviceProps.HistorySyncConfig != nil {
		wastore.DeviceProps.HistorySyncConfig.OnDemandReady = new(true)
		wastore.DeviceProps.HistorySyncConfig.CompleteOnDemandReady = new(true)
	}

	container, deviceStore, err := openSessionContainer(ctx, sessionDBPath)
	if err != nil {
		return nil, err
	}

	client := whatsmeow.NewClient(deviceStore, nil)
	client.EnableAutoReconnect = true
	client.AutoTrustIdentity = true

	var phone, pushName string
	if deviceStore.ID != nil {
		phone = deviceStore.ID.User
		pushName = deviceStore.PushName
	}

	svc := &Service{
		Client:        client,
		Container:     container,
		sessionDBPath: sessionDBPath,
		log:           logger,
		status: StatusSnapshot{
			State:    "disconnected",
			Phone:    phone,
			PushName: pushName,
		},
	}
	client.AddEventHandler(svc.handleConnectionEvents)
	return svc, nil
}

// AddEventHandler registers an event handler that persists across device resets.
func (s *Service) AddEventHandler(h whatsmeow.EventHandler) {
	if h == nil {
		return
	}
	s.mu.Lock()
	s.handlers = append(s.handlers, h)
	client := s.Client
	s.mu.Unlock()
	if client != nil {
		client.AddEventHandler(h)
	}
}

// GetPNForLID resolves a WhatsApp LID to a phone-number JID via the active device store.
func (s *Service) GetPNForLID(ctx context.Context, lid types.JID) (types.JID, error) {
	client := s.activeClient()
	if client == nil || client.Store == nil || client.Store.LIDs == nil {
		return types.JID{}, fmt.Errorf("lid store unavailable")
	}
	return client.Store.LIDs.GetPNForLID(ctx, lid)
}

// GetLIDForPN resolves a phone-number JID to a WhatsApp LID via the active device store.
func (s *Service) GetLIDForPN(ctx context.Context, pn types.JID) (types.JID, error) {
	client := s.activeClient()
	if client == nil || client.Store == nil || client.Store.LIDs == nil {
		return types.JID{}, fmt.Errorf("lid store unavailable")
	}
	return client.Store.LIDs.GetLIDForPN(ctx, pn)
}

func (s *Service) activeClient() *whatsmeow.Client {
	s.mu.RLock()
	client := s.Client
	s.mu.RUnlock()
	return client
}

func (s *Service) resetClient(ctx context.Context) error {
	oldClient := s.activeClient()
	if oldClient != nil {
		oldClient.Disconnect()
	}

	s.mu.RLock()
	container := s.Container
	s.mu.RUnlock()
	if container == nil {
		return fmt.Errorf("session container unavailable")
	}

	deviceStore, err := container.GetFirstDevice(ctx)
	if err != nil {
		return fmt.Errorf("recreate device store: %w", err)
	}

	client := whatsmeow.NewClient(deviceStore, nil)
	client.EnableAutoReconnect = true
	client.AutoTrustIdentity = true
	client.AddEventHandler(s.handleConnectionEvents)

	s.mu.Lock()
	for _, h := range s.handlers {
		client.AddEventHandler(h)
	}
	s.Client = client
	s.needsReset = false
	s.mu.Unlock()
	return nil
}

// SetEventHub attaches an SSE EventHub for live status broadcasts.
func (s *Service) SetEventHub(hub *EventHub) {
	s.mu.Lock()
	s.hub = hub
	s.mu.Unlock()
}

// SetStore attaches the messages store for automatic directory discovery.
func (s *Service) SetStore(st *store.Store) {
	s.mu.Lock()
	s.store = st
	s.mu.Unlock()
}

// Status returns a thread-safe snapshot of the current WhatsApp connection state.
func (s *Service) Status() StatusSnapshot {
	s.mu.RLock()
	snap := s.status
	client := s.Client
	s.mu.RUnlock()

	loggedIn := client != nil && client.IsConnected() && client.IsLoggedIn()
	if loggedIn {
		if snap.State != "connected" {
			snap.State = "connected"
		}
		snap.QRCode = ""
	} else if snap.State == "connected" {
		if snap.QRCode != "" {
			snap.State = "qr_pending"
		} else {
			snap.State = "disconnected"
		}
	}
	if client != nil && client.Store != nil && client.Store.ID != nil {
		if snap.Phone == "" {
			snap.Phone = client.Store.ID.User
		}
		if snap.PushName == "" {
			snap.PushName = client.Store.PushName
		}
	}
	return snap
}

func (s *Service) updateStatus(fn func(*StatusSnapshot)) {
	s.mu.Lock()
	fn(&s.status)
	snap := s.status
	hub := s.hub
	s.mu.Unlock()

	if hub != nil {
		hub.Publish("wa_status", snap)
	}
}

// Start begins WhatsApp connection / QR pairing asynchronously so the Web UI is immediately accessible.
func (s *Service) Start(ctx context.Context) error {
	s.mu.Lock()
	if s.connectLoop {
		s.mu.Unlock()
		return nil
	}
	loopCtx, cancel := context.WithCancel(ctx)
	s.connCancel = cancel
	s.connectLoop = true
	s.mu.Unlock()

	go func() {
		defer func() {
			s.mu.Lock()
			s.connectLoop = false
			s.mu.Unlock()
		}()
		if err := s.connectWithBackoff(loopCtx, false); err != nil && loopCtx.Err() == nil {
			s.log.Error("whatsapp connect error", "err", err)
			s.updateStatus(func(st *StatusSnapshot) {
				st.State = "error"
				st.LastError = err.Error()
			})
		}
	}()
	return nil
}

// Connect establishes the WhatsApp connection synchronously, showing a terminal QR code if not yet paired.
func (s *Service) Connect(ctx context.Context) error {
	return s.connectWithBackoff(ctx, true)
}

func isTransientNetworkErr(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	for _, needle := range []string{
		"lookup ",
		"temporary",
		"timeout",
		"timed out",
		"eof",
		"reset by peer",
		"connection refused",
		"no such host",
		"try again",
	} {
		if strings.Contains(msg, needle) {
			return true
		}
	}
	return false
}

func (s *Service) connectWithBackoff(ctx context.Context, printTerminal bool) error {
	backoffs := []time.Duration{3 * time.Second, 6 * time.Second}
	for attempt := 0; ; attempt++ {
		err := s.connectInternalWithRetry(ctx, printTerminal, true)
		if err == nil || ctx.Err() != nil {
			return err
		}
		if !isTransientNetworkErr(err) || attempt >= len(backoffs) {
			return err
		}
		wait := backoffs[attempt]
		s.log.Warn("transient whatsapp network error; retrying", "attempt", attempt+1, "wait", wait.String(), "err", err)
		s.updateStatus(func(st *StatusSnapshot) {
			st.State = "connecting"
			st.LastError = fmt.Sprintf("retrying after transient error: %v", err)
		})
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
			_ = s.resetClient(ctx)
		}
	}
}

func (s *Service) connectInternalWithRetry(ctx context.Context, printTerminal, allowResetRetry bool) error {
	s.mu.RLock()
	needsReset := s.needsReset || s.Client == nil || s.Client.Store == nil || s.Client.Store.Deleted
	s.mu.RUnlock()

	if needsReset {
		if err := s.resetClient(ctx); err != nil {
			return err
		}
	}

	client := s.activeClient()
	if client.Store.ID == nil {
		s.updateStatus(func(st *StatusSnapshot) {
			st.State = "connecting"
			st.QRCode = ""
			st.LastError = ""
		})

		qrChan, err := client.GetQRChannel(ctx)
		if err != nil {
			return fmt.Errorf("get qr channel: %w", err)
		}
		if err := client.Connect(); err != nil {
			if allowResetRetry && strings.Contains(strings.ToLower(err.Error()), "deleted device") {
				s.log.Warn("detected deleted device; recreating fresh WhatsApp client")
				if resetErr := s.resetClient(ctx); resetErr == nil {
					return s.connectInternalWithRetry(ctx, printTerminal, false)
				}
			}
			return fmt.Errorf("connect for qr login: %w", err)
		}

		s.log.Info("no existing WhatsApp session; scan QR code in Web UI or terminal")
		for evt := range qrChan {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if evt.Event == "code" {
				s.updateStatus(func(st *StatusSnapshot) {
					st.State = "qr_pending"
					st.QRCode = evt.Code
					st.LastError = ""
				})
				if printTerminal {
					qrterminal.GenerateHalfBlock(evt.Code, qrterminal.L, os.Stdout)
					fmt.Println("Scan QR code di WhatsApp -> Perangkat Tertaut")
				}
			} else {
				s.log.Info("qr pairing event", "event", evt.Event)
				if evt.Event == "success" {
					s.updateStatus(func(st *StatusSnapshot) {
						st.QRCode = ""
						st.LastError = ""
						if client.Store != nil && client.Store.ID != nil {
							st.Phone = client.Store.ID.User
							st.PushName = client.Store.PushName
						}
					})
					return nil
				}
				return fmt.Errorf("qr login ended with event: %s", evt.Event)
			}
		}
		return nil
	}

	s.log.Info("existing WhatsApp session found; connecting")
	s.updateStatus(func(st *StatusSnapshot) {
		st.State = "connecting"
		st.QRCode = ""
		st.LastError = ""
	})
	if err := client.Connect(); err != nil {
		if allowResetRetry && strings.Contains(strings.ToLower(err.Error()), "deleted device") {
			s.log.Warn("detected deleted device; recreating fresh WhatsApp client")
			if resetErr := s.resetClient(ctx); resetErr == nil {
				return s.connectInternalWithRetry(ctx, printTerminal, false)
			}
		}
		return fmt.Errorf("connect existing session: %w", err)
	}
	return nil
}

// Reconnect restarts the connection (generating a new QR if unpaired).
func (s *Service) Reconnect(ctx context.Context) error {
	s.mu.Lock()
	if s.connCancel != nil {
		s.connCancel()
		s.connCancel = nil
	}
	s.connectLoop = false
	client := s.Client
	s.mu.Unlock()

	if client != nil && client.IsConnected() {
		client.Disconnect()
	}
	return s.Start(ctx)
}

// Logout unlinks the WhatsApp device, clears local device keys, and prepares a fresh client for future QR pairing.
func (s *Service) Logout(ctx context.Context) error {
	s.mu.Lock()
	if s.connCancel != nil {
		s.connCancel()
		s.connCancel = nil
	}
	s.connectLoop = false
	client := s.Client
	s.needsReset = true
	s.mu.Unlock()

	if client != nil {
		if client.IsConnected() && client.IsLoggedIn() {
			logoutCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			err := client.Logout(logoutCtx)
			cancel()
			if err != nil {
				s.log.Warn("logout RPC failed; forcing local device clear", "err", err)
				client.Disconnect()
				if client.Store != nil {
					_ = client.Store.Delete(ctx)
				}
			}
		} else {
			client.Disconnect()
			if client.Store != nil {
				_ = client.Store.Delete(ctx)
			}
		}
	}

	if err := s.resetClient(ctx); err != nil {
		s.log.Warn("failed to reset client after logout", "err", err)
	}

	s.updateStatus(func(st *StatusSnapshot) {
		st.State = "logged_out"
		st.QRCode = ""
		st.Phone = ""
		st.PushName = ""
		st.ConnectedAt = 0
		st.LastError = ""
	})
	return nil
}

// ResetSession completely deletes session.db, recreates a clean session store, and starts QR login.
func (s *Service) ResetSession(ctx context.Context) error {
	s.mu.Lock()
	if s.connCancel != nil {
		s.connCancel()
		s.connCancel = nil
	}
	s.connectLoop = false
	client := s.Client
	container := s.Container
	dbPath := s.sessionDBPath
	s.Client = nil
	s.Container = nil
	s.mu.Unlock()

	if client != nil {
		if client.IsConnected() && client.IsLoggedIn() {
			logoutCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			_ = client.Logout(logoutCtx)
			cancel()
		}
		client.Disconnect()
	}
	if container != nil {
		_ = container.Close()
	}

	for _, suffix := range []string{"", "-wal", "-shm"} {
		if dbPath != "" {
			_ = os.Remove(dbPath + suffix)
		}
	}

	newContainer, deviceStore, err := openSessionContainer(ctx, dbPath)
	if err != nil {
		return err
	}

	newClient := whatsmeow.NewClient(deviceStore, nil)
	newClient.EnableAutoReconnect = true
	newClient.AutoTrustIdentity = true
	newClient.AddEventHandler(s.handleConnectionEvents)

	s.mu.Lock()
	for _, h := range s.handlers {
		newClient.AddEventHandler(h)
	}
	s.Container = newContainer
	s.Client = newClient
	s.needsReset = false
	s.mu.Unlock()

	s.updateStatus(func(st *StatusSnapshot) {
		st.State = "disconnected"
		st.QRCode = ""
		st.Phone = ""
		st.PushName = ""
		st.ConnectedAt = 0
		st.LastError = ""
	})

	s.log.Info("whatsapp session.db reset; starting fresh QR pairing")
	return s.Start(context.Background())
}

// IsConnected reports whether the WhatsApp client is currently connected and logged in.
func (s *Service) IsConnected() bool {
	if s == nil {
		return false
	}
	client := s.activeClient()
	return client != nil && client.IsConnected() && client.IsLoggedIn()
}

// Disconnect cleanly closes the WhatsApp connection and session database.
func (s *Service) Disconnect() {
	s.mu.Lock()
	if s.connCancel != nil {
		s.connCancel()
		s.connCancel = nil
	}
	client := s.Client
	container := s.Container
	s.mu.Unlock()

	if client != nil {
		client.Disconnect()
	}
	if container != nil {
		if err := container.Close(); err != nil {
			s.log.Warn("failed to close session store", "err", err)
		}
	}
}

// ResolveContactName looks up a saved contact name, business name, or push name from whatsmeow's ContactStore.
func (s *Service) ResolveContactName(ctx context.Context, jid types.JID) string {
	client := s.activeClient()
	if client == nil || client.Store == nil || client.Store.Contacts == nil || jid.IsEmpty() {
		return ""
	}
	norm := jid.ToNonAD()
	if info, err := client.Store.Contacts.GetContact(ctx, norm); err == nil && info.Found {
		if n := pickContactName(info, norm.String(), norm.User); n != "" {
			return n
		}
	}
	if norm.Server == types.HiddenUserServer && client.Store.LIDs != nil {
		if pn, err := client.Store.LIDs.GetPNForLID(ctx, norm); err == nil && !pn.IsEmpty() {
			pnNorm := pn.ToNonAD()
			if info, err := client.Store.Contacts.GetContact(ctx, pnNorm); err == nil && info.Found {
				if n := pickContactName(info, pnNorm.String(), pnNorm.User); n != "" {
					return n
				}
			}
		}
	}
	return ""
}

// ResolveMentionName resolves a human display name for a mentioned WhatsApp JID (PN, LID, or self).
func (s *Service) ResolveMentionName(ctx context.Context, jid types.JID) string {
	if s == nil || jid.IsEmpty() {
		return ""
	}
	client := s.activeClient()
	norm := jid.ToNonAD()
	if client != nil && client.Store != nil {
		if (client.Store.ID != nil && client.Store.ID.User == norm.User) ||
			(!client.Store.LID.IsEmpty() && client.Store.LID.User == norm.User) {
			if push := strings.TrimSpace(client.Store.PushName); !store.IsPlaceholderName(push, norm.String(), norm.User) {
				return push
			}
		}
	}
	if name := s.ResolveContactName(ctx, norm); name != "" {
		return name
	}
	if norm.Server == types.DefaultUserServer {
		if lid, err := s.GetLIDForPN(ctx, norm); err == nil && !lid.IsEmpty() {
			if name := s.ResolveContactName(ctx, lid); name != "" {
				return name
			}
		}
	}
	return ""
}

func (s *Service) resolveCanonicalContactJID(ctx context.Context, client *whatsmeow.Client, jid types.JID) types.JID {
	norm := jid.ToNonAD()
	if norm.Server == types.HiddenUserServer && client != nil && client.Store != nil && client.Store.LIDs != nil {
		if pn, err := client.Store.LIDs.GetPNForLID(ctx, norm); err == nil && !pn.IsEmpty() {
			return pn.ToNonAD()
		}
	}
	return norm
}

func pickContactName(info types.ContactInfo, jidStr, phone string) string {
	for _, cand := range []string{info.FullName, info.BusinessName, info.FirstName, info.PushName} {
		trimmed := strings.TrimSpace(cand)
		if !store.IsPlaceholderName(trimmed, jidStr, phone) {
			return trimmed
		}
	}
	return ""
}

// GroupMemberInfo represents a resolved WhatsApp group participant.
type GroupMemberInfo struct {
	JID   string `json:"jid"`
	Phone string `json:"phone,omitempty"`
	Name  string `json:"name,omitempty"`
}

func (s *Service) extractGroupMembers(ctx context.Context, client *whatsmeow.Client, participants []types.GroupParticipant) []GroupMemberInfo {
	var selfUser string
	if client != nil && client.Store != nil && client.Store.ID != nil {
		selfUser = client.Store.ID.User
	}
	seen := make(map[string]struct{}, len(participants))
	out := make([]GroupMemberInfo, 0, len(participants))
	for _, p := range participants {
		target := p.PhoneNumber
		if target.IsEmpty() {
			target = s.resolveCanonicalContactJID(ctx, client, p.JID)
		} else {
			target = target.ToNonAD()
		}
		if target.IsEmpty() {
			continue
		}
		if target.Server != types.DefaultUserServer && target.Server != types.HiddenUserServer {
			continue
		}
		if selfUser != "" && target.User == selfUser {
			continue
		}
		jidStr := target.String()
		if _, dup := seen[jidStr]; dup {
			continue
		}
		seen[jidStr] = struct{}{}

		phone := ""
		if target.Server == types.DefaultUserServer {
			phone = target.User
		}
		name := s.ResolveContactName(ctx, target)
		if name == "" && !p.JID.IsEmpty() {
			name = s.ResolveContactName(ctx, p.JID)
		}
		if name == "" && !store.IsPlaceholderName(p.DisplayName, jidStr, phone) {
			name = strings.TrimSpace(p.DisplayName)
		}
		out = append(out, GroupMemberInfo{
			JID:   jidStr,
			Phone: phone,
			Name:  name,
		})
	}
	return out
}

// GetGroupMembers fetches the live participant list for groupJID, resolves phone JIDs and names,
// and caches the member list into SQLite group_members.
func (s *Service) GetGroupMembers(ctx context.Context, groupJID string) ([]GroupMemberInfo, error) {
	client := s.activeClient()
	if s == nil || client == nil || !client.IsConnected() || !client.IsLoggedIn() {
		return nil, fmt.Errorf("whatsapp is not connected")
	}
	parsed, err := types.ParseJID(strings.TrimSpace(groupJID))
	if err != nil || parsed.IsEmpty() || parsed.Server != types.GroupServer {
		return nil, fmt.Errorf("invalid group JID %q", groupJID)
	}
	info, err := client.GetGroupInfo(ctx, parsed)
	if err != nil {
		return nil, fmt.Errorf("get group info: %w", err)
	}
	members := s.extractGroupMembers(ctx, client, info.Participants)

	s.mu.RLock()
	st := s.store
	s.mu.RUnlock()
	if st != nil {
		jids := make([]string, 0, len(members))
		for _, m := range members {
			jids = append(jids, m.JID)
		}
		_ = st.ReplaceGroupMembers(ctx, parsed.ToNonAD().String(), jids)
	}
	return members, nil
}

// RefreshDirectory fetches joined groups and synced contacts from WhatsApp (including AppState phonebook)
// and enriches chat_directory without adding unchatted phonebook contacts.
// Only chat metadata (JID, name, participant count) is stored — never message text.
func (s *Service) RefreshDirectory(ctx context.Context, st *store.Store) (int, error) {
	client := s.activeClient()
	if s == nil || client == nil || !client.IsConnected() || !client.IsLoggedIn() {
		return 0, fmt.Errorf("whatsapp is not connected")
	}
	if st == nil {
		return 0, fmt.Errorf("store unavailable")
	}

	// Best-effort sync of phonebook contacts from WhatsApp AppState (critical_unblock_low).
	appCtx, cancelApp := context.WithTimeout(ctx, 15*time.Second)
	if err := client.FetchAppState(appCtx, appstate.WAPatchCriticalUnblockLow, false, false); err != nil {
		s.log.Warn("fetch app state contacts failed; continuing with local cache", "err", err)
	}
	cancelApp()

	count := 0
	now := time.Now().Unix()
	nameByJID := make(map[string]string)
	mentionNamesByID := make(map[string]string)
	putMentionName := func(userID, name string) {
		uid := strings.TrimSpace(userID)
		trimmed := strings.TrimSpace(name)
		if uid == "" || store.IsPlaceholderName(trimmed, "", uid) {
			return
		}
		mentionNamesByID[uid] = trimmed
	}
	if client.Store != nil {
		push := strings.TrimSpace(client.Store.PushName)
		if client.Store.ID != nil {
			putMentionName(client.Store.ID.User, push)
		}
		if !client.Store.LID.IsEmpty() {
			putMentionName(client.Store.LID.User, push)
		}
	}

	if groups, err := client.GetJoinedGroups(ctx); err == nil {
		for _, g := range groups {
			if g == nil || g.JID.IsEmpty() {
				continue
			}
			jid := g.JID.ToNonAD().String()
			gName := strings.TrimSpace(g.Name)
			if err := st.UpsertDirectoryChat(ctx, store.DirectoryEntry{
				JID:              jid,
				Name:             gName,
				IsGroup:          true,
				ParticipantCount: len(g.Participants),
				Source:           "groups",
				UpdatedAt:        now,
			}); err == nil {
				count++
			}
			if gName != "" {
				nameByJID[jid] = gName
			}
			members := s.extractGroupMembers(ctx, client, g.Participants)
			memberJIDs := make([]string, 0, len(members))
			for _, m := range members {
				memberJIDs = append(memberJIDs, m.JID)
				if m.Name != "" {
					nameByJID[m.JID] = m.Name
				}
			}
			_ = st.ReplaceGroupMembers(ctx, jid, memberJIDs)

			for _, p := range g.Participants {
				var mName string
				for _, cand := range []types.JID{p.PhoneNumber, p.JID, p.LID} {
					if cand.IsEmpty() {
						continue
					}
					if n := s.ResolveContactName(ctx, cand); n != "" {
						mName = n
						break
					}
				}
				if mName == "" && !store.IsPlaceholderName(p.DisplayName, p.JID.String(), p.PhoneNumber.User) {
					mName = strings.TrimSpace(p.DisplayName)
				}
				if mName != "" {
					putMentionName(p.JID.User, mName)
					putMentionName(p.LID.User, mName)
					putMentionName(p.PhoneNumber.User, mName)
				}
			}
		}
	} else {
		s.log.Warn("get joined groups failed", "err", err)
	}

	if client.Store != nil && client.Store.Contacts != nil {
		var pnJIDs []types.JID
		if contacts, err := client.Store.Contacts.GetAllContacts(ctx); err == nil {
			for rawJID, info := range contacts {
				if rawJID.IsEmpty() {
					continue
				}
				if rawJID.Server != types.DefaultUserServer && rawJID.Server != types.HiddenUserServer {
					continue
				}
				rawNorm := rawJID.ToNonAD()
				canon := s.resolveCanonicalContactJID(ctx, client, rawNorm)
				phone := ""
				if canon.Server == types.DefaultUserServer {
					phone = canon.User
				}
				name := pickContactName(info, canon.String(), phone)
				if name == "" && phone == "" {
					continue
				}
				source := "pushname"
				if strings.TrimSpace(info.FullName) != "" || strings.TrimSpace(info.FirstName) != "" || strings.TrimSpace(info.BusinessName) != "" {
					source = "contacts"
				}
				// Enrich existing directory entries only — do not insert unchatted phonebook contacts.
				if err := st.UpdateDirectoryContactName(ctx, canon.String(), name, phone, source); err == nil && name != "" {
					count++
				}
				if name != "" {
					nameByJID[canon.String()] = name
					nameByJID[rawNorm.String()] = name
					putMentionName(rawNorm.User, name)
					putMentionName(canon.User, name)
					if canon.Server == types.DefaultUserServer {
						pnJIDs = append(pnJIDs, canon)
					}
				}
			}
		} else {
			s.log.Warn("get all contacts failed", "err", err)
		}
		if client.Store.LIDs != nil && len(pnJIDs) > 0 {
			if lidMap, lErr := client.Store.LIDs.GetManyLIDsForPNs(ctx, pnJIDs); lErr == nil {
				for pn, lid := range lidMap {
					if lid.IsEmpty() {
						continue
					}
					if name := mentionNamesByID[pn.ToNonAD().User]; name != "" {
						putMentionName(lid.ToNonAD().User, name)
					}
				}
			}
		}
	}

	// Remove any previously inserted unchatted phonebook-only rows.
	if pruned, err := st.PruneUnchattedContacts(ctx); err == nil && pruned > 0 {
		s.log.Info("pruned unchatted phonebook entries", "count", pruned)
	}

	// Sweep existing DM entries in chat_directory to resolve any remaining missing names.
	if existingDMs, err := st.ListDirectory(ctx, "", "dm", ""); err == nil {
		for _, dm := range existingDMs {
			if !store.IsPlaceholderName(dm.Name, dm.JID, dm.Phone) {
				nameByJID[dm.JID] = dm.Name
				continue
			}
			parsed, pErr := types.ParseJID(dm.JID)
			if pErr != nil || parsed.IsEmpty() {
				continue
			}
			if resolved := s.ResolveContactName(ctx, parsed); resolved != "" {
				_ = st.UpdateDirectoryContactName(ctx, dm.JID, resolved, dm.Phone, "contacts")
				nameByJID[dm.JID] = resolved
				count++
			}
		}
	}

	for jidStr, name := range nameByJID {
		if strings.TrimSpace(jidStr) == "" || strings.TrimSpace(name) == "" {
			continue
		}
		parsed, pErr := types.ParseJID(jidStr)
		if pErr != nil || parsed.IsEmpty() {
			continue
		}
		if _, exists := mentionNamesByID[parsed.User]; !exists {
			putMentionName(parsed.User, name)
		}
		if parsed.Server == types.DefaultUserServer {
			if lid, lErr := s.GetLIDForPN(ctx, parsed); lErr == nil && !lid.IsEmpty() {
				lidUser := lid.ToNonAD().User
				if _, exists := mentionNamesByID[lidUser]; !exists {
					putMentionName(lidUser, name)
				}
			}
		}
	}

	if updatedMsgs, err := st.BackfillSenderNames(ctx, nameByJID); err != nil {
		s.log.Warn("backfill sender names failed", "err", err)
	} else if updatedMsgs > 0 {
		s.log.Info("backfilled sender names", "messages_updated", updatedMsgs)
	}

	if updatedMentions, err := st.BackfillMentions(ctx, mentionNamesByID); err != nil {
		s.log.Warn("backfill mentions failed", "err", err)
	} else if updatedMentions > 0 {
		s.log.Info("backfilled mentions", "messages_updated", updatedMentions)
	}

	s.mu.RLock()
	hub := s.hub
	s.mu.RUnlock()
	if hub != nil {
		hub.Publish("directory_updated", map[string]any{"updated": count})
	}
	return count, nil
}

func (s *Service) enrichContactAndBackfill(rawJID types.JID, rawName, source string) {
	s.mu.RLock()
	st := s.store
	s.mu.RUnlock()
	if st == nil || rawJID.IsEmpty() {
		return
	}
	client := s.activeClient()
	canon := s.resolveCanonicalContactJID(context.Background(), client, rawJID)
	if canon.Server != types.DefaultUserServer && canon.Server != types.HiddenUserServer {
		return
	}
	phone := ""
	if canon.Server == types.DefaultUserServer {
		phone = canon.User
	}
	name := strings.TrimSpace(rawName)
	if store.IsPlaceholderName(name, canon.String(), phone) {
		return
	}
	ctx := context.Background()
	_ = st.UpdateDirectoryContactName(ctx, canon.String(), name, phone, source)
	_, _ = st.BackfillSenderNames(ctx, map[string]string{
		canon.String():           name,
		rawJID.ToNonAD().String(): name,
	})
	mentionMap := map[string]string{
		rawJID.ToNonAD().User: name,
		canon.User:            name,
	}
	if canon.Server == types.DefaultUserServer {
		if lid, err := s.GetLIDForPN(ctx, canon); err == nil && !lid.IsEmpty() {
			mentionMap[lid.ToNonAD().User] = name
		}
	}
	_, _ = st.BackfillMentions(ctx, mentionMap)
}

func (s *Service) handleConnectionEvents(evt any) {
	switch v := evt.(type) {
	case *events.Connected:
		s.log.Info("whatsapp connected")
		client := s.activeClient()
		s.updateStatus(func(st *StatusSnapshot) {
			st.State = "connected"
			st.QRCode = ""
			st.LastError = ""
			st.ConnectedAt = time.Now().Unix()
			if client != nil && client.Store != nil && client.Store.ID != nil {
				st.Phone = client.Store.ID.User
				st.PushName = client.Store.PushName
			}
		})
		s.mu.RLock()
		st := s.store
		s.mu.RUnlock()
		if st != nil {
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
				defer cancel()
				_, _ = s.RefreshDirectory(ctx, st)
			}()
		}

	case *events.AppStateSyncComplete:
		if v.Name == appstate.WAPatchCriticalUnblockLow {
			s.mu.RLock()
			st := s.store
			s.mu.RUnlock()
			if st != nil {
				go func() {
					ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
					defer cancel()
					_, _ = s.RefreshDirectory(ctx, st)
				}()
			}
		}

	case *events.Contact:
		if v.Action != nil {
			s.enrichContactAndBackfill(v.JID, firstNonEmpty(v.Action.GetFullName(), v.Action.GetFirstName()), "contacts")
		}

	case *events.PushName:
		s.enrichContactAndBackfill(v.JID, v.NewPushName, "pushname")

	case *events.BusinessName:
		s.enrichContactAndBackfill(v.JID, v.NewBusinessName, "contacts")

	case *events.Disconnected:
		s.log.Warn("whatsapp disconnected; auto-reconnect active")
		s.updateStatus(func(st *StatusSnapshot) {
			if st.State != "logged_out" {
				st.State = "disconnected"
			}
		})

	case *events.LoggedOut:
		s.log.Error("whatsapp logged out", "reason", v.Reason.String(), "on_connect", v.OnConnect)
		s.mu.Lock()
		s.needsReset = true
		s.mu.Unlock()
		s.updateStatus(func(st *StatusSnapshot) {
			st.State = "logged_out"
			st.QRCode = ""
			st.Phone = ""
			st.PushName = ""
			st.ConnectedAt = 0
			st.LastError = v.Reason.String()
		})

	case *events.ConnectFailure:
		s.log.Error("whatsapp connect failure", "reason", v.Reason.String())
		s.updateStatus(func(st *StatusSnapshot) {
			st.State = "error"
			st.LastError = v.Reason.String()
		})

	case *events.StreamReplaced:
		s.log.Warn("whatsapp stream replaced by another connection")
		s.updateStatus(func(st *StatusSnapshot) {
			st.State = "disconnected"
			st.LastError = "stream replaced by another session"
		})
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
