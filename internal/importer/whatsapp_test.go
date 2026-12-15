package importer

import (
	"archive/zip"
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/Jiksi/reed/internal/privacy"
	"github.com/Jiksi/reed/internal/store"
)

func TestImportAndroidAndIOSExports(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	jid := "120363000000000002@g.us"
	if err := st.SyncConfig(ctx, []privacy.ChatEntry{{JID: jid, Label: "Tim ICT"}}, 3650); err != nil {
		t.Fatal(err)
	}

	androidSample := "\ufeff15/12/25, 09.15 - Messages and calls are end-to-end encrypted.\n" +
		"15/12/25, 09.16 - Budi: Halo tim, cek link https://example.com/report\n" +
		"baris kedua pesan Budi\n" +
		"15/12/25, 09.20 - Andi: <Media omitted>\n"

	res, err := ImportReader(ctx, st, jid, "Tim ICT", "chat.txt", strings.NewReader(androidSample))
	if err != nil {
		t.Fatalf("ImportReader android failed: %v", err)
	}
	if res.ParsedCount != 2 || res.InsertedCount != 2 || res.SkippedDuplicates != 0 {
		t.Fatalf("unexpected android result: %+v", res)
	}

	// Re-import must skip duplicates
	res2, err := ImportReader(ctx, st, jid, "Tim ICT", "chat.txt", strings.NewReader(androidSample))
	if err != nil {
		t.Fatalf("re-import failed: %v", err)
	}
	if res2.InsertedCount != 0 || res2.SkippedDuplicates != 2 {
		t.Fatalf("expected 2 skipped duplicates, got %+v", res2)
	}

	// iOS ZIP import
	iosSample := "[16/12/25, 10.05.12] \u200eSiti: Dokumen sudah diupload\n[16/12/25, 10.06.00] \u200eSiti: \u200eimage omitted\n"
	var zipBuf bytes.Buffer
	zw := zip.NewWriter(&zipBuf)
	fw, err := zw.Create("_chat.txt")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = fw.Write([]byte(iosSample))
	_ = zw.Close()

	res3, err := ImportReader(ctx, st, jid, "Tim ICT", "WhatsApp Chat - Tim ICT.zip", bytes.NewReader(zipBuf.Bytes()))
	if err != nil {
		t.Fatalf("ImportReader zip failed: %v", err)
	}
	if res3.ParsedCount != 2 || res3.InsertedCount != 2 {
		t.Fatalf("unexpected ios zip result: %+v", res3)
	}

	// Verify multi-line message + URL extraction + media type
	msgs, err := st.GetMessages(ctx, store.GetMessagesOptions{Chat: "Tim ICT", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 4 {
		t.Fatalf("expected 4 total messages, got %d", len(msgs))
	}

	links, err := st.ListSharedLinks(ctx, store.ListLinksOptions{Chat: "Tim ICT"})
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 1 || links[0].URL != "https://example.com/report" {
		t.Fatalf("unexpected links: %+v", links)
	}
}
