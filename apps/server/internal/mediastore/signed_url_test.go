package mediastore

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Jiksi/reed/apps/server/internal/store"
)

func TestDownloadSignerRoundTripAndValidation(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	secret := []byte("0123456789abcdef0123456789abcdef")

	signer, err := NewDownloadSigner(secret, 15*time.Minute)
	if err != nil {
		t.Fatalf("NewDownloadSigner: %v", err)
	}
	signer.WithNowFunc(func() time.Time { return now })

	tok, expSec, err := signer.Sign(DownloadClaims{
		AccountID: "acc_work",
		ChatJID:   "628111222333@s.whatsapp.net",
		MessageID: "MSG-42",
		TokenName: "cursor-work",
		Scope: store.Scope{
			AllowedChats:    []string{"Client A"},
			AllowedGroups:   []string{"grp_1"},
			AllowedAccounts: []string{"acc_work"},
			MaxAgeDays:      30,
			EnforceScope:    true,
			IncludePaused:   true, // must be stripped on sign/verify
		},
	})
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	if expSec != 900 {
		t.Fatalf("expiresSeconds = %d, want 900", expSec)
	}
	if strings.Count(tok, ".") != 1 {
		t.Fatalf("unexpected token format: %q", tok)
	}

	got, err := signer.Verify(tok)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if got.AccountID != "acc_work" || got.ChatJID != "628111222333@s.whatsapp.net" || got.MessageID != "MSG-42" || got.TokenName != "cursor-work" {
		t.Fatalf("unexpected claims: %+v", got)
	}
	if !got.Scope.EnforceScope || got.Scope.MaxAgeDays != 30 || len(got.Scope.AllowedChats) != 1 || got.Scope.AllowedChats[0] != "Client A" {
		t.Fatalf("unexpected scope: %+v", got.Scope)
	}
	if got.Scope.IncludePaused {
		t.Fatal("IncludePaused must always be false in verified claims")
	}

	// Tampered payload or signature must fail.
	parts := strings.Split(tok, ".")
	tamperedSig := parts[0] + "." + "A" + parts[1][1:]
	if _, err := signer.Verify(tamperedSig); !errors.Is(err, ErrInvalidDownloadToken) {
		t.Fatalf("tampered sig err = %v, want ErrInvalidDownloadToken", err)
	}
	tamperedPayload := "A" + parts[0][1:] + "." + parts[1]
	if _, err := signer.Verify(tamperedPayload); !errors.Is(err, ErrInvalidDownloadToken) {
		t.Fatalf("tampered payload err = %v, want ErrInvalidDownloadToken", err)
	}

	// Wrong secret must fail.
	otherSigner, err := NewDownloadSigner([]byte("fedcba9876543210fedcba9876543210"), 15*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	otherSigner.WithNowFunc(func() time.Time { return now })
	if _, err := otherSigner.Verify(tok); !errors.Is(err, ErrInvalidDownloadToken) {
		t.Fatalf("wrong secret err = %v, want ErrInvalidDownloadToken", err)
	}

	// Expired token must fail with ErrExpiredDownloadToken.
	now = now.Add(15 * time.Minute)
	if _, err := signer.Verify(tok); !errors.Is(err, ErrExpiredDownloadToken) {
		t.Fatalf("expired token err = %v, want ErrExpiredDownloadToken", err)
	}

	// Malformed inputs.
	for _, bad := range []string{"", "nodot", ".sig", "payload.", "a.b.c", strings.Repeat("a", maxSignedTokenBytes+1)} {
		if _, err := signer.Verify(bad); !errors.Is(err, ErrInvalidDownloadToken) {
			t.Fatalf("bad token %q err = %v, want ErrInvalidDownloadToken", bad, err)
		}
	}

	// Invalid signer construction / Sign inputs.
	if _, err := NewDownloadSigner([]byte("short"), 0); err == nil {
		t.Fatal("expected error for short signing secret")
	}
	if _, _, err := signer.Sign(DownloadClaims{ChatJID: "", MessageID: "m1"}); err == nil {
		t.Fatal("expected error for empty ChatJID")
	}
	if gotURL := BuildDownloadURL("https://reed.example.ts.net/", tok); gotURL != "https://reed.example.ts.net/mcp/media/dl/"+tok {
		t.Fatalf("BuildDownloadURL = %q", gotURL)
	}
}
