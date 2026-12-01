package privacy

import (
	"context"
	"errors"
	"testing"

	"go.mau.fi/whatsmeow/types"
)

type stubLIDResolver struct {
	lidToPN map[string]types.JID
	pnToLID map[string]types.JID
}

func (s *stubLIDResolver) GetPNForLID(_ context.Context, lid types.JID) (types.JID, error) {
	if pn, ok := s.lidToPN[lid.ToNonAD().String()]; ok {
		return pn, nil
	}
	return types.EmptyJID, errors.New("not found")
}

func (s *stubLIDResolver) GetLIDForPN(_ context.Context, pn types.JID) (types.JID, error) {
	if lid, ok := s.pnToLID[pn.ToNonAD().String()]; ok {
		return lid, nil
	}
	return types.EmptyJID, errors.New("not found")
}

func TestFilterAllowed(t *testing.T) {
	allowedUser := types.NewJID("628123456789", types.DefaultUserServer)
	allowedUserAD := types.JID{User: "628123456789", RawAgent: 1, Device: 2, Server: types.DefaultUserServer}
	otherUser := types.NewJID("628999999999", types.DefaultUserServer)
	allowedGroup := types.NewJID("120363012345678901", types.GroupServer)
	otherGroup := types.NewJID("120363099999999999", types.GroupServer)
	statusJID := types.NewJID("status", types.BroadcastServer)
	newsletterJID := types.NewJID("123456", types.NewsletterServer)

	entries := []ChatEntry{
		{JID: allowedUser.String(), Label: "Klien A"},
		{JID: allowedGroup.String(), Label: "Grup Tim"},
	}

	tests := []struct {
		name             string
		mode             string
		allowGroups      bool
		allowStatus      bool
		allowNewsletters bool
		chat             types.JID
		want             bool
	}{
		{"allowlist: allowed user", "allowlist", false, false, false, allowedUser, true},
		{"allowlist: allowed user with device/agent", "allowlist", false, false, false, allowedUserAD, true},
		{"allowlist: unlisted user", "allowlist", false, false, false, otherUser, false},
		{"allowlist: allowed group even when allow_groups=false", "allowlist", false, false, false, allowedGroup, true},
		{"allowlist: unlisted group when allow_groups=false", "allowlist", false, false, false, otherGroup, false},
		{"allowlist: unlisted group when allow_groups=true", "allowlist", true, false, false, otherGroup, false},
		{"status blocked by default", "allowlist", false, false, false, statusJID, false},
		{"status allowed when enabled", "allowlist", false, true, false, statusJID, true},
		{"newsletter blocked by default", "allowlist", false, false, false, newsletterJID, false},
		{"denylist: listed user blocked", "denylist", false, false, false, allowedUser, false},
		{"denylist: unlisted user allowed", "denylist", false, false, false, otherUser, true},
		{"denylist: unlisted group blocked when allow_groups=false", "denylist", false, false, false, otherGroup, false},
		{"denylist: unlisted group allowed when allow_groups=true", "denylist", true, false, false, otherGroup, true},
		{"empty JID blocked", "allowlist", false, false, false, types.EmptyJID, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := NewFilter(tc.mode, tc.allowGroups, tc.allowStatus, tc.allowNewsletters, entries, nil)
			if got := f.Allowed(context.Background(), tc.chat); got != tc.want {
				t.Fatalf("Allowed(%s) = %v, want %v", tc.chat, got, tc.want)
			}
		})
	}
}

func TestFilterLIDResolution(t *testing.T) {
	pn := types.NewJID("628123456789", types.DefaultUserServer)
	lid := types.NewJID("9876543210", types.HiddenUserServer)
	otherLID := types.NewJID("1111111111", types.HiddenUserServer)

	resolver := &stubLIDResolver{
		lidToPN: map[string]types.JID{lid.String(): pn},
		pnToLID: map[string]types.JID{pn.String(): lid},
	}

	f := NewFilter("allowlist", false, false, false, []ChatEntry{
		{JID: pn.String(), Label: "Klien A"},
	}, resolver)

	canonical, ok := f.ResolveAllowed(context.Background(), lid)
	if !ok {
		t.Fatal("expected @lid mapped to allowed PN to be allowed")
	}
	if canonical != pn.String() {
		t.Fatalf("canonical JID = %q, want %q", canonical, pn.String())
	}

	if f.Allowed(context.Background(), otherLID) {
		t.Fatal("expected unmapped @lid to be rejected")
	}
}
