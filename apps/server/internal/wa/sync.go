package wa

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Jiksi/reed/apps/server/internal/store"
	"go.mau.fi/whatsmeow/types"
)

type syncNotification struct {
	added      int
	rawCount   int
	oldestTS   int64
	oldestInfo *types.MessageInfo
}

type ServiceResolver func(accountID string) *Service

type SyncManager struct {
	svc      *Service
	resolver ServiceResolver
	store    *store.Store
	hub      *EventHub
	logger   *slog.Logger

	mu          sync.Mutex
	cancels     map[int64]context.CancelFunc
	jobAccounts map[int64]string
	waiters     map[string]chan syncNotification
	allMu       sync.Mutex
}

func NewSyncManager(svc *Service, st *store.Store, hub *EventHub, logger *slog.Logger) *SyncManager {
	if logger == nil {
		logger = slog.Default()
	}
	return &SyncManager{
		svc:         svc,
		store:       st,
		hub:         hub,
		logger:      logger,
		cancels:     make(map[int64]context.CancelFunc),
		jobAccounts: make(map[int64]string),
		waiters:     make(map[string]chan syncNotification),
	}
}

func NewMultiSyncManager(resolver ServiceResolver, st *store.Store, hub *EventHub, logger *slog.Logger) *SyncManager {
	if logger == nil {
		logger = slog.Default()
	}
	return &SyncManager{
		resolver:    resolver,
		store:       st,
		hub:         hub,
		logger:      logger,
		cancels:     make(map[int64]context.CancelFunc),
		jobAccounts: make(map[int64]string),
		waiters:     make(map[string]chan syncNotification),
	}
}

func (m *SyncManager) serviceFor(accountID string) *Service {
	if m == nil {
		return nil
	}
	accountID = store.NormalizeAccountID(accountID)
	if m.resolver != nil {
		return m.resolver(accountID)
	}
	if m.svc != nil && m.svc.AccountID() == accountID {
		return m.svc
	}
	if m.svc != nil && accountID == store.DefaultAccountID {
		return m.svc
	}
	return nil
}

func waiterKey(accountID, chatJID string) string {
	return store.NormalizeAccountID(accountID) + ":" + strings.TrimSpace(chatJID)
}

func (m *SyncManager) NotifyHistorySync(chatJID string, added, rawCount int, oldestTS int64, oldestInfo *types.MessageInfo) {
	m.NotifyHistorySyncForAccount(store.DefaultAccountID, chatJID, added, rawCount, oldestTS, oldestInfo)
}

func (m *SyncManager) NotifyHistorySyncForAccount(accountID, chatJID string, added, rawCount int, oldestTS int64, oldestInfo *types.MessageInfo) {
	if m == nil {
		return
	}
	key := waiterKey(accountID, chatJID)
	m.mu.Lock()
	ch := m.waiters[key]
	m.mu.Unlock()
	if ch != nil {
		select {
		case ch <- syncNotification{added: added, rawCount: rawCount, oldestTS: oldestTS, oldestInfo: oldestInfo}:
		default:
		}
	}
}

func (m *SyncManager) registerWaiter(accountID, chatJID string) (chan syncNotification, func()) {
	key := waiterKey(accountID, chatJID)
	ch := make(chan syncNotification, 4)
	m.mu.Lock()
	m.waiters[key] = ch
	m.mu.Unlock()
	return ch, func() {
		m.mu.Lock()
		if cur, ok := m.waiters[key]; ok && cur == ch {
			delete(m.waiters, key)
		}
		m.mu.Unlock()
	}
}

func (m *SyncManager) StartChatSync(ctx context.Context, chatJID string, maxChunks int) (store.SyncJob, error) {
	return m.StartChatSyncForAccount(ctx, store.DefaultAccountID, chatJID, maxChunks)
}

func (m *SyncManager) StartChatSyncForAccount(ctx context.Context, accountID, chatJID string, maxChunks int) (store.SyncJob, error) {
	accountID = store.NormalizeAccountID(accountID)
	if paused, err := m.store.IsAccountPaused(ctx, accountID); err == nil && paused {
		return store.SyncJob{}, fmt.Errorf("account %q is paused", accountID)
	}
	svc := m.serviceFor(accountID)
	if svc == nil || !svc.IsConnected() {
		return store.SyncJob{}, fmt.Errorf("whatsapp is not connected for account %q", accountID)
	}
	if _, ok, err := m.store.IsChatWhitelistedForAccount(ctx, accountID, chatJID); err != nil {
		return store.SyncJob{}, err
	} else if !ok {
		return store.SyncJob{}, fmt.Errorf("chat %q is not whitelisted", chatJID)
	}

	if maxChunks <= 0 {
		maxChunks = 10
	}
	if maxChunks > 100 {
		maxChunks = 100
	}

	job, err := m.store.CreateSyncJobForAccount(ctx, accountID, chatJID, maxChunks, "running")
	if err != nil {
		return store.SyncJob{}, err
	}

	jobCtx, cancel := context.WithCancel(context.Background())
	m.mu.Lock()
	m.cancels[job.ID] = cancel
	m.jobAccounts[job.ID] = accountID
	m.mu.Unlock()

	m.publishJob(job)
	go m.runJob(jobCtx, job)
	return job, nil
}

func selectChatsForSyncAll(entries []store.DirectoryEntry, jobs []store.SyncJob, onlyGaps bool) []store.DirectoryEntry {
	activeChats := make(map[string]bool)
	for _, j := range jobs {
		if j.Status == "running" || j.Status == "queued" {
			activeChats[waiterKey(j.AccountID, j.ChatJID)] = true
		}
	}

	selected := make([]store.DirectoryEntry, 0, len(entries))
	for _, e := range entries {
		if !e.Whitelisted {
			continue
		}
		if activeChats[waiterKey(e.AccountID, e.JID)] {
			continue
		}
		if e.AnchorMsgID == "" && e.MessageCount == 0 {
			continue
		}
		if onlyGaps && !e.HasRecentGap {
			continue
		}
		selected = append(selected, e)
	}

	sort.SliceStable(selected, func(i, j int) bool {
		if selected[i].HasRecentGap != selected[j].HasRecentGap {
			return selected[i].HasRecentGap
		}
		return selected[i].LastMessageAt > selected[j].LastMessageAt
	})
	return selected
}

func (m *SyncManager) StartSyncAll(ctx context.Context, maxChunksPerChat int, onlyGaps bool) ([]store.SyncJob, error) {
	return m.StartSyncAllForAccount(ctx, "", maxChunksPerChat, onlyGaps)
}

func (m *SyncManager) StartSyncAllForAccount(ctx context.Context, accountID string, maxChunksPerChat int, onlyGaps bool) ([]store.SyncJob, error) {
	accFilter := strings.TrimSpace(accountID)
	if strings.EqualFold(accFilter, "all") {
		accFilter = ""
	}
	if accFilter != "" {
		if paused, err := m.store.IsAccountPaused(ctx, accFilter); err == nil && paused {
			return nil, fmt.Errorf("account %q is paused", accFilter)
		}
		svc := m.serviceFor(accFilter)
		if svc == nil || !svc.IsConnected() {
			return nil, fmt.Errorf("whatsapp is not connected for account %q", accFilter)
		}
	}

	entries, err := m.store.ListDirectoryByAccount(ctx, accFilter, "", "", "whitelisted", "")
	if err != nil {
		return nil, err
	}

	// Filter to entries whose account is currently connected and not paused.
	connectedEntries := make([]store.DirectoryEntry, 0, len(entries))
	anyConnected := false
	pausedCache := make(map[string]bool)
	for _, e := range entries {
		aid := store.NormalizeAccountID(e.AccountID)
		svc := m.serviceFor(aid)
		if svc == nil || !svc.IsConnected() {
			continue
		}
		anyConnected = true
		paused, cached := pausedCache[aid]
		if !cached {
			paused, _ = m.store.IsAccountPaused(ctx, aid)
			pausedCache[aid] = paused
		}
		if paused {
			continue
		}
		connectedEntries = append(connectedEntries, e)
	}
	if !anyConnected && len(entries) > 0 {
		return nil, fmt.Errorf("whatsapp is not connected")
	}

	existingJobs, err := m.store.ListSyncJobsByAccount(ctx, accFilter, 100)
	if err != nil {
		return nil, err
	}
	targets := selectChatsForSyncAll(connectedEntries, existingJobs, onlyGaps)
	if len(targets) == 0 {
		return []store.SyncJob{}, nil
	}

	if maxChunksPerChat <= 0 {
		maxChunksPerChat = 10
	}
	if maxChunksPerChat > 100 {
		maxChunksPerChat = 100
	}

	jobs := make([]store.SyncJob, 0, len(targets))
	for _, c := range targets {
		aid := store.NormalizeAccountID(c.AccountID)
		job, err := m.store.CreateSyncJobForAccount(ctx, aid, c.JID, maxChunksPerChat, "queued")
		if err != nil {
			return jobs, err
		}
		job.ChatLabel = firstNonEmpty(c.Label, c.Name, c.JID)
		jobs = append(jobs, job)
		m.publishJob(job)
	}

	go func(batch []store.SyncJob) {
		m.allMu.Lock()
		defer m.allMu.Unlock()

		for _, job := range batch {
			jobCtx, cancel := context.WithCancel(context.Background())
			m.mu.Lock()
			m.cancels[job.ID] = cancel
			m.jobAccounts[job.ID] = job.AccountID
			m.mu.Unlock()

			job.Status = "running"
			_ = m.store.UpdateSyncJob(context.Background(), job.ID, "running", 0, 0, 0)
			m.publishJob(job)
			m.runJob(jobCtx, job)
		}
	}(jobs)

	return jobs, nil
}

func (m *SyncManager) CancelJob(ctx context.Context, jobID int64) bool {
	m.mu.Lock()
	cancel, ok := m.cancels[jobID]
	m.mu.Unlock()
	if ok {
		cancel()
		return true
	}

	_ = m.store.FinishSyncJob(ctx, jobID, "cancelled", 0, 0, 0, "cancelled by user")
	return false
}

func (m *SyncManager) CancelAccountJobs(ctx context.Context, accountID string) {
	accountID = store.NormalizeAccountID(accountID)
	m.mu.Lock()
	var cancels []context.CancelFunc
	for id, acc := range m.jobAccounts {
		if acc == accountID {
			if c, ok := m.cancels[id]; ok {
				cancels = append(cancels, c)
			}
		}
	}
	m.mu.Unlock()
	for _, c := range cancels {
		c()
	}
}

func (m *SyncManager) runJob(jobCtx context.Context, job store.SyncJob) {
	defer func() {
		m.mu.Lock()
		delete(m.cancels, job.ID)
		delete(m.jobAccounts, job.ID)
		m.mu.Unlock()
	}()

	accountID := store.NormalizeAccountID(job.AccountID)
	bgCtx := context.Background()
	waitCh, cleanupWaiter := m.registerWaiter(accountID, job.ChatJID)
	defer cleanupWaiter()

	parsedChat, parseErr := types.ParseJID(job.ChatJID)
	if parseErr != nil || parsedChat.IsEmpty() {
		msg := fmt.Sprintf("invalid chat JID %q", job.ChatJID)
		_ = m.store.FinishSyncJob(bgCtx, job.ID, "failed", 0, 0, 0, msg)
		job.Status = "failed"
		job.ErrorMsg = msg
		m.publishJob(job)
		return
	}

	gapCursor, gapTargetTS, gapAnchorID, inGap, err := m.resolveGapState(bgCtx, accountID, job.ChatJID)
	if err != nil {
		_ = m.store.FinishSyncJob(bgCtx, job.ID, "failed", 0, 0, 0, err.Error())
		job.Status = "failed"
		job.ErrorMsg = err.Error()
		m.publishJob(job)
		return
	}

	completed := 0
	totalAdded := 0
	var oldestTS int64
	emptyStreak := 0
	var lastAnchorKey string
	gapTriedLID := false
	oldTriedLID := false
	useLID := false
	hadExplicitEmpty := false

	for chunk := 0; chunk < job.RequestedChunks; chunk++ {
		if jobCtx.Err() != nil {
			_ = m.store.FinishSyncJob(bgCtx, job.ID, "cancelled", completed, totalAdded, oldestTS, "cancelled by user")
			job.Status = "cancelled"
			job.CompletedChunks = completed
			job.MessagesAdded = totalAdded
			job.OldestTS = oldestTS
			m.publishJob(job)
			return
		}

		svc := m.serviceFor(accountID)
		if svc == nil || !svc.IsConnected() {
			_ = m.store.FinishSyncJob(bgCtx, job.ID, "failed", completed, totalAdded, oldestTS, "whatsapp disconnected")
			job.Status = "failed"
			job.ErrorMsg = "whatsapp disconnected"
			m.publishJob(job)
			return
		}

		if inGap && gapCursor != nil {
			res, reqErr := m.requestChunk(jobCtx, svc, waitCh, gapCursor, &gapTriedLID, &useLID)
			if reqErr != nil {
				if jobCtx.Err() != nil {
					continue
				}
				_ = m.store.FinishSyncJob(bgCtx, job.ID, "failed", completed, totalAdded, oldestTS, reqErr.Error())
				job.Status = "failed"
				job.ErrorMsg = reqErr.Error()
				m.publishJob(job)
				return
			}

			completed++
			totalAdded += res.added
			if res.oldestTS > 0 && (oldestTS == 0 || res.oldestTS < oldestTS) {
				oldestTS = res.oldestTS
			}
			if anchor, found, _ := m.store.GetOldestMessageAnchorForAccount(bgCtx, accountID, job.ChatJID); found && anchor.Timestamp > 0 {
				oldestTS = anchor.Timestamp
			}

			_ = m.store.UpdateSyncJob(bgCtx, job.ID, "running", completed, totalAdded, oldestTS)
			job.Status = "running"
			job.CompletedChunks = completed
			job.MessagesAdded = totalAdded
			job.OldestTS = oldestTS
			m.publishJob(job)

			if res.timedOut {
				m.logger.Warn("history sync gap chunk timed out", "account_id", accountID, "chat", job.ChatJID, "chunk", chunk+1)
				emptyStreak++
				if emptyStreak >= 2 {
					break
				}
			} else if res.rawCount == 0 {
				_ = m.store.CompleteGapSyncForAccount(bgCtx, accountID, job.ChatJID, gapAnchorID)
				inGap = false
				emptyStreak = 0
				lastAnchorKey = ""
			} else if res.oldestInfo != nil {
				oldestChunkTS := res.oldestInfo.Timestamp.Unix()
				if oldestChunkTS <= gapTargetTS || res.oldestInfo.ID == gapCursor.ID {
					_ = m.store.CompleteGapSyncForAccount(bgCtx, accountID, job.ChatJID, gapAnchorID)
					inGap = false
					emptyStreak = 0
					lastAnchorKey = ""
				} else {
					nextCursor := *res.oldestInfo
					nextCursor.Chat = parsedChat
					nextCursor.IsGroup = parsedChat.Server == types.GroupServer
					gapCursor = &nextCursor
					_ = m.store.SaveGapCursorForAccount(
						bgCtx, accountID, job.ChatJID,
						gapCursor.ID, gapCursor.Sender.ToNonAD().String(),
						oldestChunkTS, gapCursor.IsFromMe, gapTargetTS,
					)
					emptyStreak = 0
				}
			} else {
				_ = m.store.CompleteGapSyncForAccount(bgCtx, accountID, job.ChatJID, gapAnchorID)
				inGap = false
				emptyStreak = 0
				lastAnchorKey = ""
			}

			select {
			case <-jobCtx.Done():
			case <-time.After(1200 * time.Millisecond):
			}
			continue
		}

		anchorInfo, fromDirAnchor, ok, err := m.resolveAnchorInfoWithSource(bgCtx, accountID, job.ChatJID)
		if err != nil {
			_ = m.store.FinishSyncJob(bgCtx, job.ID, "failed", completed, totalAdded, oldestTS, err.Error())
			job.Status = "failed"
			job.ErrorMsg = err.Error()
			m.publishJob(job)
			return
		}
		if !ok {
			msg := "no anchor message available yet; send or receive a message in this chat first or import chat export"
			_ = m.store.FinishSyncJob(bgCtx, job.ID, "failed", completed, totalAdded, oldestTS, msg)
			job.Status = "failed"
			job.ErrorMsg = msg
			m.publishJob(job)
			return
		}

		anchorKey := fmt.Sprintf("%s:%d", anchorInfo.ID, anchorInfo.Timestamp.Unix())
		if chunk > 0 && anchorKey == lastAnchorKey && emptyStreak >= 1 {
			break
		}
		lastAnchorKey = anchorKey

		res, reqErr := m.requestChunk(jobCtx, svc, waitCh, anchorInfo, &oldTriedLID, &useLID)
		if reqErr != nil {
			if jobCtx.Err() != nil {
				continue
			}
			_ = m.store.FinishSyncJob(bgCtx, job.ID, "failed", completed, totalAdded, oldestTS, reqErr.Error())
			job.Status = "failed"
			job.ErrorMsg = reqErr.Error()
			m.publishJob(job)
			return
		}
		if res.timedOut {
			m.logger.Warn("history sync chunk timed out", "account_id", accountID, "chat", job.ChatJID, "chunk", chunk+1)
		} else if res.rawCount == 0 {
			hadExplicitEmpty = true
		}

		completed++
		totalAdded += res.added
		if fromDirAnchor && !res.timedOut {
			_ = m.store.CompleteGapSyncForAccount(bgCtx, accountID, job.ChatJID, anchorInfo.ID)
		}
		if res.oldestTS > 0 && (oldestTS == 0 || res.oldestTS < oldestTS) {
			oldestTS = res.oldestTS
		}
		if anchor, found, _ := m.store.GetOldestMessageAnchorForAccount(bgCtx, accountID, job.ChatJID); found && anchor.Timestamp > 0 {
			oldestTS = anchor.Timestamp
		}

		_ = m.store.UpdateSyncJob(bgCtx, job.ID, "running", completed, totalAdded, oldestTS)
		job.Status = "running"
		job.CompletedChunks = completed
		job.MessagesAdded = totalAdded
		job.OldestTS = oldestTS
		m.publishJob(job)

		if res.added == 0 {
			emptyStreak++
			if emptyStreak >= 2 {
				break
			}
		} else {
			emptyStreak = 0
		}

		select {
		case <-jobCtx.Done():
		case <-time.After(1200 * time.Millisecond):
		}
	}

	errMsg := ""
	if totalAdded == 0 {
		if dir, found, _ := m.store.GetDirectoryEntryForAccount(bgCtx, accountID, job.ChatJID); found && dir.MessageCount == 0 {
			if dir.AnchorTS > 0 && dir.LastMessageAt > dir.AnchorTS+3600 {
				errMsg = "Stored anchor is older than the latest message (from an earlier pairing). Send or receive 1 message in this chat, or click 'Reset WA Session' on the Dashboard to re-fetch full history."
			} else if hadExplicitEmpty {
				errMsg = "WhatsApp returned 0 messages before the stored anchor (usually because the latest message is a call, stub, or single message). Send or receive 1 text message in this chat and sync again, or use 'Reset WA Session' (your whitelist remains safe)."
			}
		}
	}

	_ = m.store.FinishSyncJob(bgCtx, job.ID, "completed", completed, totalAdded, oldestTS, errMsg)
	job.Status = "completed"
	job.CompletedChunks = completed
	job.MessagesAdded = totalAdded
	job.OldestTS = oldestTS
	job.ErrorMsg = errMsg
	m.publishJob(job)
}

type chunkResult struct {
	added      int
	rawCount   int
	oldestTS   int64
	oldestInfo *types.MessageInfo
	timedOut   bool
}

func (m *SyncManager) requestChunk(
	jobCtx context.Context,
	svc *Service,
	waitCh <-chan syncNotification,
	anchorInfo *types.MessageInfo,
	triedLID *bool,
	useLID *bool,
) (chunkResult, error) {
	for {
		select {
		case <-waitCh:
		default:
			goto drained
		}
	}
drained:

	target := *anchorInfo
	if *useLID && target.Chat.Server == types.DefaultUserServer {
		if lid, err := svc.GetLIDForPN(context.Background(), target.Chat); err == nil && !lid.IsEmpty() {
			target.Chat = lid.ToNonAD()
		}
	}

	reqMsg := svc.Client.BuildHistorySyncRequest(&target, 50)
	if reqMsg == nil {
		return chunkResult{}, fmt.Errorf("failed to build history sync request")
	}
	if _, err := svc.Client.SendPeerMessage(jobCtx, reqMsg); err != nil {
		return chunkResult{}, err
	}

	var res chunkResult
	select {
	case <-jobCtx.Done():
		return chunkResult{}, jobCtx.Err()
	case notif := <-waitCh:
		res.added = notif.added
		res.rawCount = notif.rawCount
		res.oldestTS = notif.oldestTS
		res.oldestInfo = notif.oldestInfo
	case <-time.After(20 * time.Second):
		res.timedOut = true
	}

	if res.rawCount == 0 && !*triedLID && anchorInfo.Chat.Server == types.DefaultUserServer {
		*triedLID = true
		if lid, lidErr := svc.GetLIDForPN(context.Background(), anchorInfo.Chat); lidErr == nil && !lid.IsEmpty() {
			lidAnchor := *anchorInfo
			lidAnchor.Chat = lid.ToNonAD()
			if lidReq := svc.Client.BuildHistorySyncRequest(&lidAnchor, 50); lidReq != nil {
				if _, err := svc.Client.SendPeerMessage(jobCtx, lidReq); err == nil {
					select {
					case <-jobCtx.Done():
						return chunkResult{}, jobCtx.Err()
					case notif := <-waitCh:
						res.timedOut = false
						res.added += notif.added
						res.rawCount += notif.rawCount
						if notif.oldestTS > 0 && (res.oldestTS == 0 || notif.oldestTS < res.oldestTS) {
							res.oldestTS = notif.oldestTS
						}
						if notif.oldestInfo != nil {
							res.oldestInfo = notif.oldestInfo
						}
						if notif.rawCount > 0 {
							*useLID = true
						}
					case <-time.After(15 * time.Second):
					}
				}
			}
		}
	}

	return res, nil
}

func buildMessageInfoAnchor(parsedChat types.JID, msgID, senderStr string, ts int64, fromMe bool) *types.MessageInfo {
	senderJID, _ := types.ParseJID(senderStr)
	if senderJID.IsEmpty() {
		senderJID = parsedChat
	}
	if ts <= 0 {
		ts = time.Now().Unix()
	}
	return &types.MessageInfo{
		MessageSource: types.MessageSource{
			Chat:     parsedChat,
			Sender:   senderJID,
			IsFromMe: fromMe,
			IsGroup:  parsedChat.Server == types.GroupServer,
		},
		ID:        msgID,
		Timestamp: time.Unix(ts, 0),
	}
}

func (m *SyncManager) resolveGapState(ctx context.Context, accountID, chatJID string) (cursor *types.MessageInfo, targetTS int64, anchorID string, inGap bool, err error) {
	parsedChat, err := types.ParseJID(chatJID)
	if err != nil || parsedChat.IsEmpty() {
		return nil, 0, "", false, fmt.Errorf("invalid chat JID %q", chatJID)
	}
	dir, found, err := m.store.GetDirectoryEntryForAccount(ctx, accountID, chatJID)
	if err != nil || !found {
		return nil, 0, "", false, err
	}
	if dir.GapCursorMsgID != "" && dir.GapCursorTS > dir.GapTargetTS {
		return buildMessageInfoAnchor(parsedChat, dir.GapCursorMsgID, dir.GapCursorSenderJID, dir.GapCursorTS, dir.GapCursorFromMe),
			dir.GapTargetTS, dir.AnchorMsgID, true, nil
	}
	if dir.AnchorMsgID != "" && dir.AnchorTS > 0 && dir.AnchorMsgID != dir.GapSyncedAnchorID &&
		dir.NewestMessageAt > 0 && dir.AnchorTS > dir.NewestMessageAt+60 {
		return buildMessageInfoAnchor(parsedChat, dir.AnchorMsgID, dir.AnchorSenderJID, dir.AnchorTS, dir.AnchorFromMe),
			dir.NewestMessageAt, dir.AnchorMsgID, true, nil
	}
	return nil, 0, "", false, nil
}

func (m *SyncManager) resolveAnchorInfo(ctx context.Context, chatJID string) (*types.MessageInfo, bool, error) {
	info, _, ok, err := m.resolveAnchorInfoWithSource(ctx, store.DefaultAccountID, chatJID)
	return info, ok, err
}

func (m *SyncManager) resolveAnchorInfoWithSource(ctx context.Context, accountID, chatJID string) (*types.MessageInfo, bool, bool, error) {
	parsedChat, err := types.ParseJID(chatJID)
	if err != nil || parsedChat.IsEmpty() {
		return nil, false, false, fmt.Errorf("invalid chat JID %q", chatJID)
	}

	if a, found, err := m.store.GetOldestMessageAnchorForAccount(ctx, accountID, chatJID); err != nil {
		return nil, false, false, err
	} else if found && a.ID != "" {
		return buildMessageInfoAnchor(parsedChat, a.ID, a.SenderJID, a.Timestamp, a.IsFromMe), false, true, nil
	}

	if dir, found, err := m.store.GetDirectoryEntryForAccount(ctx, accountID, chatJID); err != nil {
		return nil, false, false, err
	} else if found && dir.AnchorMsgID != "" {
		return buildMessageInfoAnchor(parsedChat, dir.AnchorMsgID, dir.AnchorSenderJID, dir.AnchorTS, dir.AnchorFromMe), true, true, nil
	}

	return nil, false, false, nil
}

func (m *SyncManager) publishJob(job store.SyncJob) {
	if m.hub != nil {
		m.hub.Publish("sync_progress", job)
	}
}
