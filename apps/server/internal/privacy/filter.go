package privacy

import (
	"context"
	"strings"
	"sync"

	"go.mau.fi/whatsmeow/types"
)

type LIDResolver interface {
	GetPNForLID(ctx context.Context, lid types.JID) (types.JID, error)
	GetLIDForPN(ctx context.Context, pn types.JID) (types.JID, error)
}

type ChatEntry struct {
	JID   string
	Label string
}

type Filter struct {
	mu               sync.RWMutex
	Mode             string
	AllowGroups      bool
	AllowStatus      bool
	AllowNewsletters bool

	chats    map[string]string
	resolver LIDResolver
}

func buildChatsMap(entries []ChatEntry) map[string]string {
	chats := make(map[string]string, len(entries))
	for _, e := range entries {
		parsed, err := types.ParseJID(strings.TrimSpace(e.JID))
		if err != nil || parsed.IsEmpty() {
			continue
		}
		norm := parsed.ToNonAD().String()
		chats[norm] = e.Label
	}
	return chats
}

func NewFilter(mode string, allowGroups, allowStatus, allowNewsletters bool, entries []ChatEntry, resolver LIDResolver) *Filter {
	if mode == "" {
		mode = "allowlist"
	}
	return &Filter{
		Mode:             mode,
		AllowGroups:      allowGroups,
		AllowStatus:      allowStatus,
		AllowNewsletters: allowNewsletters,
		chats:            buildChatsMap(entries),
		resolver:         resolver,
	}
}

func (f *Filter) UpdateChats(entries []ChatEntry) {
	if f == nil {
		return
	}
	next := buildChatsMap(entries)
	f.mu.Lock()
	f.chats = next
	f.mu.Unlock()
}

func (f *Filter) Allowed(ctx context.Context, chat types.JID) bool {
	_, ok := f.ResolveAllowed(ctx, chat)
	return ok
}

func (f *Filter) ResolveAllowed(ctx context.Context, chat types.JID) (string, bool) {
	if chat.IsEmpty() {
		return "", false
	}
	chat = chat.ToNonAD()

	f.mu.RLock()
	mode := f.Mode
	allowGroups := f.AllowGroups
	allowStatus := f.AllowStatus
	allowNewsletters := f.AllowNewsletters
	chats := f.chats
	resolver := f.resolver
	f.mu.RUnlock()

	switch chat.Server {
	case types.BroadcastServer:
		if chat.User == "status" {
			return chat.String(), allowStatus
		}
		return "", false
	case types.NewsletterServer:
		return chat.String(), allowNewsletters
	}

	canonical, listed := lookupListed(ctx, chat, chats, resolver)
	if chat.Server == types.GroupServer && !allowGroups {
		return canonical, listed
	}
	if mode == "allowlist" {
		return canonical, listed
	}

	if listed {
		return "", false
	}
	return canonical, true
}

func lookupListed(ctx context.Context, chat types.JID, chats map[string]string, resolver LIDResolver) (string, bool) {
	norm := chat.String()
	if _, ok := chats[norm]; ok {
		return norm, true
	}

	if resolver != nil {
		if chat.Server == types.HiddenUserServer {
			if pn, err := resolver.GetPNForLID(ctx, chat); err == nil && !pn.IsEmpty() {
				pnNorm := pn.ToNonAD().String()
				if _, ok := chats[pnNorm]; ok {
					return pnNorm, true
				}
			}
		} else if chat.Server == types.DefaultUserServer {
			if lid, err := resolver.GetLIDForPN(ctx, chat); err == nil && !lid.IsEmpty() {
				lidNorm := lid.ToNonAD().String()
				if _, ok := chats[lidNorm]; ok {
					return lidNorm, true
				}
			}
		}
	}

	return norm, false
}
