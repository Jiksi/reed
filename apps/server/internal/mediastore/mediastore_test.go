package mediastore

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/Jiksi/reed/apps/server/internal/store"
)

func TestParseRefAndStorageKind(t *testing.T) {
	if got := StorageKind(""); got != "" {
		t.Fatalf("empty StorageKind = %q, want empty", got)
	}
	if got := StorageKind("chat_a/msg1.jpg"); got != "local" {
		t.Fatalf("local StorageKind = %q, want local", got)
	}
	if got := StorageKind("crate://reed-media/chat_a/msg1.jpg"); got != "crate" {
		t.Fatalf("crate StorageKind = %q, want crate", got)
	}

	b, bucket, key := ParseRef("crate://reed-media/wa/chat_a/msg1.mp4")
	if b != "crate" || bucket != "reed-media" || key != "wa/chat_a/msg1.mp4" {
		t.Fatalf("ParseRef crate = (%q, %q, %q)", b, bucket, key)
	}

	b, bucket, key = ParseRef("chat_a/msg1.jpg")
	if b != "local" || bucket != "" || key != "chat_a/msg1.jpg" {
		t.Fatalf("ParseRef local = (%q, %q, %q)", b, bucket, key)
	}
}

func TestLocalSaveOpenAndTraversalGuard(t *testing.T) {
	dir := t.TempDir()
	mgr := NewManager(dir, store.DefaultCrateConnectorConfig())
	if mgr.ActiveBackend() != "local" {
		t.Fatalf("ActiveBackend = %q, want local", mgr.ActiveBackend())
	}

	ctx := context.Background()
	ref, err := mgr.Save(ctx, "628123_s_whatsapp_net/IMG1.jpg", []byte("jpegdata"), "image/jpeg")
	if err != nil {
		t.Fatalf("Save local failed: %v", err)
	}
	if ref != "628123_s_whatsapp_net/IMG1.jpg" {
		t.Fatalf("unexpected local ref: %q", ref)
	}

	rc, sz, _, absPath, err := mgr.Open(ctx, ref)
	if err != nil {
		t.Fatalf("Open local failed: %v", err)
	}
	defer rc.Close()
	got, _ := io.ReadAll(rc)
	if string(got) != "jpegdata" || sz != 8 {
		t.Fatalf("Open local content = %q (size=%d)", string(got), sz)
	}
	if !strings.HasPrefix(absPath, filepath.Clean(dir)) {
		t.Fatalf("unexpected absPath: %q", absPath)
	}

	if _, err := mgr.Save(ctx, "../escape.txt", []byte("bad"), "text/plain"); err == nil {
		t.Fatal("expected traversal path in Save to fail")
	}
	if _, _, _, _, err := mgr.Open(ctx, "../../etc/passwd"); err == nil {
		t.Fatal("expected traversal path in Open to fail")
	}
}

func TestCrateSaveOpenPresignAndTestConnection(t *testing.T) {
	var mu sync.Mutex
	objects := make(map[string][]byte)
	contentTypes := make(map[string]string)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/health":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"status":       "ok",
				"s3_connected": true,
				"buckets":      1,
			})
			return
		case r.Header.Get("Authorization") != "Bearer crt_valid":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":{"code":"unauthorized"}}`))
			return
		case r.URL.Path == "/api/v1/buckets":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"buckets": []map[string]any{{"name": "reed-media"}},
			})
			return
		case r.URL.Path == "/api/v1/presign" && r.Method == http.MethodPost:
			var req map[string]any
			_ = json.NewDecoder(r.Body).Decode(&req)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"url":             "http://127.0.0.1:3900/" + req["bucket"].(string) + "/" + req["key"].(string) + "?sig=1",
				"method":          "GET",
				"expires_seconds": 900,
			})
			return
		case strings.HasPrefix(r.URL.Path, "/api/v1/objects/"):
			rest := strings.TrimPrefix(r.URL.Path, "/api/v1/objects/")
			switch r.Method {
			case http.MethodPut:
				data, _ := io.ReadAll(r.Body)
				mu.Lock()
				objects[rest] = data
				contentTypes[rest] = r.Header.Get("Content-Type")
				mu.Unlock()
				w.WriteHeader(http.StatusCreated)
				_ = json.NewEncoder(w).Encode(map[string]any{"key": rest, "size": len(data)})
			case http.MethodGet:
				mu.Lock()
				data, ok := objects[rest]
				ct := contentTypes[rest]
				mu.Unlock()
				if !ok {
					w.WriteHeader(http.StatusNotFound)
					return
				}
				w.Header().Set("Content-Type", ct)
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(data)
			case http.MethodDelete:
				w.WriteHeader(http.StatusForbidden)
			}
			return
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	cfg := store.CrateConnectorConfig{
		Enabled:       true,
		BaseURL:       srv.URL,
		Bucket:        "reed-media",
		Token:         "crt_valid",
		Prefix:        "whatsapp/",
		FallbackLocal: false,
		MediaTypes:    []string{"image", "video"},
	}
	mgr := NewManager(dir, cfg)
	if mgr.ActiveBackend() != "crate" {
		t.Fatalf("ActiveBackend = %q, want crate", mgr.ActiveBackend())
	}
	if !mgr.AllowsMsgType("image") || !mgr.AllowsMsgType("video") || mgr.AllowsMsgType("audio") {
		t.Fatalf("unexpected AllowsMsgType filtering")
	}

	ctx := context.Background()
	res := mgr.TestCrateConnection(ctx, cfg)
	if !res.OK || !res.S3Connected || !res.BucketAccessible {
		t.Fatalf("expected TestCrateConnection OK, got %+v", res)
	}

	badTokenRes := mgr.TestCrateConnection(ctx, store.CrateConnectorConfig{
		BaseURL: srv.URL,
		Bucket:  "reed-media",
		Token:   "wrong",
	})
	if badTokenRes.OK {
		t.Fatalf("expected invalid token test to fail, got %+v", badTokenRes)
	}

	ref, err := mgr.Save(ctx, "628123_s_whatsapp_net/VID1.mp4", []byte("mp4bytes"), "video/mp4")
	if err != nil {
		t.Fatalf("Save crate failed: %v", err)
	}
	if ref != "crate://reed-media/whatsapp/628123_s_whatsapp_net/VID1.mp4" {
		t.Fatalf("unexpected crate ref: %q", ref)
	}

	rc, _, ct, absPath, err := mgr.Open(ctx, ref)
	if err != nil {
		t.Fatalf("Open crate failed: %v", err)
	}
	defer rc.Close()
	got, _ := io.ReadAll(rc)
	if string(got) != "mp4bytes" || ct != "video/mp4" || absPath != "" {
		t.Fatalf("Open crate mismatch: data=%q ct=%q absPath=%q", string(got), ct, absPath)
	}

	presigned, supported, err := mgr.PresignGet(ctx, ref, 900)
	if err != nil || !supported || !strings.Contains(presigned, "whatsapp/628123_s_whatsapp_net/VID1.mp4") {
		t.Fatalf("PresignGet failed: url=%q supported=%v err=%v", presigned, supported, err)
	}

	_, _, _, _, err = mgr.Open(ctx, "crate://reed-media/missing.jpg")
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected os.ErrNotExist for missing crate object, got %v", err)
	}
}

func TestCrateFallbackLocalOnUploadError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()

	dir := t.TempDir()
	mgr := NewManager(dir, store.CrateConnectorConfig{
		Enabled:       true,
		BaseURL:       srv.URL,
		Bucket:        "reed-media",
		Token:         "crt_valid",
		FallbackLocal: true,
	})

	ref, err := mgr.Save(context.Background(), "chat1/MSG1.jpg", []byte("fallback-img"), "image/jpeg")
	if err != nil {
		t.Fatalf("expected fallback local save to succeed, got %v", err)
	}
	if ref != "chat1/MSG1.jpg" {
		t.Fatalf("expected local ref on fallback, got %q", ref)
	}
	if _, err := os.Stat(filepath.Join(dir, "chat1", "MSG1.jpg")); err != nil {
		t.Fatalf("expected fallback file on disk: %v", err)
	}
}
