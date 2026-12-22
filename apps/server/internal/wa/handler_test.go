package wa

import (
	"context"
	"testing"
	"time"

	"github.com/Jiksi/reed/apps/server/internal/privacy"
	"github.com/Jiksi/reed/apps/server/internal/store"
	"go.mau.fi/whatsmeow/proto/waCommon"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/proto/waHistorySync"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

func TestIsAnchorableMessage(t *testing.T) {
	tests := []struct {
		name string
		evt  *events.Message
		want bool
	}{
		{
			name: "nil event",
			evt:  nil,
			want: false,
		},
		{
			name: "stub with nil message",
			evt: &events.Message{
				Info:    types.MessageInfo{ID: "STUB1"},
				Message: nil,
			},
			want: false,
		},
		{
			name: "missing ID",
			evt: &events.Message{
				Info:    types.MessageInfo{ID: ""},
				Message: &waE2E.Message{Conversation: proto.String("halo")},
			},
			want: false,
		},
		{
			name: "protocol message",
			evt: &events.Message{
				Info: types.MessageInfo{ID: "PROTO1"},
				Message: &waE2E.Message{
					ProtocolMessage: &waE2E.ProtocolMessage{
						Type: waE2E.ProtocolMessage_REVOKE.Enum(),
					},
				},
			},
			want: false,
		},
		{
			name: "reaction message",
			evt: &events.Message{
				Info: types.MessageInfo{ID: "REACT1"},
				Message: &waE2E.Message{
					ReactionMessage: &waE2E.ReactionMessage{
						Text: proto.String("👍"),
					},
				},
			},
			want: false,
		},
		{
			name: "conversation text",
			evt: &events.Message{
				Info:    types.MessageInfo{ID: "TXT1"},
				Message: &waE2E.Message{Conversation: proto.String("halo")},
			},
			want: true,
		},
		{
			name: "image message",
			evt: &events.Message{
				Info: types.MessageInfo{ID: "IMG1"},
				Message: &waE2E.Message{
					ImageMessage: &waE2E.ImageMessage{
						Mimetype: proto.String("image/jpeg"),
					},
				},
			},
			want: true,
		},
		{
			name: "document message",
			evt: &events.Message{
				Info: types.MessageInfo{ID: "DOC1"},
				Message: &waE2E.Message{
					DocumentMessage: &waE2E.DocumentMessage{
						FileName: proto.String("laporan.pdf"),
					},
				},
			},
			want: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := isAnchorableMessage(tc.evt); got != tc.want {
				t.Fatalf("isAnchorableMessage(%s) = %v, want %v", tc.name, got, tc.want)
			}
		})
	}
}

func TestExtractMessageContentTypes(t *testing.T) {
	tests := []struct {
		name     string
		msg      *waE2E.Message
		wantType string
		wantText string
	}{
		{
			name: "ephemeral location",
			msg: &waE2E.Message{
				EphemeralMessage: &waE2E.FutureProofMessage{
					Message: &waE2E.Message{
						LocationMessage: &waE2E.LocationMessage{
							Name:             proto.String("Monas"),
							Address:          proto.String("Jakarta Pusat"),
							DegreesLatitude:  proto.Float64(-6.175392),
							DegreesLongitude: proto.Float64(106.827153),
						},
					},
				},
			},
			wantType: "location",
			wantText: "Monas\nJakarta Pusat\n-6.175392, 106.827153 · https://maps.google.com/?q=-6.175392,106.827153",
		},
		{
			name: "contact vcard",
			msg: &waE2E.Message{
				ContactMessage: &waE2E.ContactMessage{
					DisplayName: proto.String("Budi Santoso"),
					Vcard:       proto.String("BEGIN:VCARD\nVERSION:3.0\nFN:Budi Santoso\nTEL;type=CELL:+628123456789\nEND:VCARD"),
				},
			},
			wantType: "contact",
			wantText: "Contact: Budi Santoso (+628123456789)",
		},
		{
			name: "poll creation",
			msg: &waE2E.Message{
				PollCreationMessageV3: &waE2E.PollCreationMessage{
					Name: proto.String("Makan siang dimana?"),
					Options: []*waE2E.PollCreationMessage_Option{
						{OptionName: proto.String("Sate")},
						{OptionName: proto.String("Bakso")},
					},
				},
			},
			wantType: "poll",
			wantText: "Poll: Makan siang dimana?\n- Sate\n- Bakso",
		},
		{
			name: "event message",
			msg: &waE2E.Message{
				EventMessage: &waE2E.EventMessage{
					Name:        proto.String("Sprint Review"),
					Description: proto.String("Demo fitur baru"),
				},
			},
			wantType: "event",
			wantText: "Event: Sprint Review\nDemo fitur baru",
		},
		{
			name: "missed video call",
			msg: &waE2E.Message{
				CallLogMesssage: &waE2E.CallLogMessage{
					IsVideo:     proto.Bool(true),
					CallOutcome: waE2E.CallLogMessage_MISSED.Enum(),
				},
			},
			wantType: "call",
			wantText: "Video call (missed)",
		},
		{
			name: "group invite",
			msg: &waE2E.Message{
				GroupInviteMessage: &waE2E.GroupInviteMessage{
					GroupName: proto.String("Tim Reed"),
					Caption:   proto.String("Join grup"),
				},
			},
			wantType: "invite",
			wantText: "Group invite: Tim Reed\nJoin grup",
		},
		{
			name: "interactive message",
			msg: &waE2E.Message{
				InteractiveMessage: &waE2E.InteractiveMessage{
					Header: &waE2E.InteractiveMessage_Header{Title: proto.String("Konfirmasi")},
					Body:   &waE2E.InteractiveMessage_Body{Text: proto.String("Pesanan diproses")},
					Footer: &waE2E.InteractiveMessage_Footer{Text: proto.String("Reed Bot")},
				},
			},
			wantType: "text",
			wantText: "Konfirmasi\nPesanan diproses\nReed Bot",
		},
		{
			name: "product message",
			msg: &waE2E.Message{
				ProductMessage: &waE2E.ProductMessage{
					Product: &waE2E.ProductMessage_ProductSnapshot{
						Title:           proto.String("Kopi Arabika"),
						CurrencyCode:    proto.String("IDR"),
						PriceAmount1000: proto.Int64(55000000),
					},
				},
			},
			wantType: "product",
			wantText: "Product: Kopi Arabika\nIDR 55000.00",
		},
		{
			name: "order message",
			msg: &waE2E.Message{
				OrderMessage: &waE2E.OrderMessage{
					OrderTitle:        proto.String("Order #101"),
					ItemCount:         proto.Int32(2),
					TotalCurrencyCode: proto.String("IDR"),
					TotalAmount1000:   proto.Int64(120000000),
				},
			},
			wantType: "order",
			wantText: "Order: Order #101\nItems: 2\nTotal: IDR 120000.00",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			text, msgType, _, _, _, _, _, _ := extractMessageContent(tc.msg)
			if msgType != tc.wantType || text != tc.wantText {
				t.Fatalf("got (%q, %q), want (%q, %q)", msgType, text, tc.wantType, tc.wantText)
			}
		})
	}
}

func TestHandleMessageEditsPinsAndReactions(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()

	chatStr := "628111111111@s.whatsapp.net"
	if err := st.SyncConfig(ctx, []privacy.ChatEntry{{JID: chatStr, Label: "Budi"}}, 90); err != nil {
		t.Fatal(err)
	}
	chatJID, _ := types.ParseJID(chatStr)
	senderJID, _ := types.ParseJID("628111111111@s.whatsapp.net")
	baseTS := time.Now().Add(-5 * time.Minute)

	// 1. Original text message
	inserted := handleMessage(ctx, nil, st, nil, chatStr, &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{Chat: chatJID, Sender: senderJID, IsFromMe: true},
			ID:            "MSG-1",
			Timestamp:     baseTS,
		},
		Message: &waE2E.Message{Conversation: proto.String("versi awal")},
	}, "Budi", nil)
	if !inserted {
		t.Fatal("expected original message to be inserted")
	}

	// 2. Edit wrapped inside EphemeralMessage -> ProtocolMessage_MESSAGE_EDIT
	editTS := baseTS.Add(30 * time.Second)
	inserted = handleMessage(ctx, nil, st, nil, chatStr, &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{Chat: chatJID, Sender: senderJID, IsFromMe: true},
			ID:            "EDIT-WRAP-1",
			Timestamp:     editTS,
		},
		Message: &waE2E.Message{
			EphemeralMessage: &waE2E.FutureProofMessage{
				Message: &waE2E.Message{
					ProtocolMessage: &waE2E.ProtocolMessage{
						Type: waE2E.ProtocolMessage_MESSAGE_EDIT.Enum(),
						Key: &waCommon.MessageKey{
							RemoteJID: proto.String(chatStr),
							FromMe:    proto.Bool(true),
							ID:        proto.String("MSG-1"),
						},
						EditedMessage: &waE2E.Message{
							ExtendedTextMessage: &waE2E.ExtendedTextMessage{
								Text: proto.String("versi edit https://example.com"),
							},
						},
						TimestampMS: proto.Int64(editTS.UnixMilli()),
					},
				},
			},
		},
	}, "Budi", nil)
	if inserted {
		t.Fatal("expected edit event not to insert a second message row")
	}

	// 3. HistorySync already-unwrapped edit for a message not yet in DB -> fallback insert
	histEditTS := baseTS.Add(40 * time.Second)
	inserted = handleMessage(ctx, nil, st, nil, chatStr, &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{Chat: chatJID, Sender: senderJID, IsFromMe: false},
			ID:            "MSG-HIST-EDIT",
			Timestamp:     histEditTS,
			PushName:      "Budi",
		},
		IsEdit:  true,
		Message: &waE2E.Message{Conversation: proto.String("pesan history sudah diedit")},
	}, "Budi", nil)
	if !inserted {
		t.Fatal("expected unwrapped HistorySync edit for unseen ID to be inserted")
	}

	// 4. Undecryptable SecretEncryptedMessage should NOT save as "other"
	inserted = handleMessage(ctx, nil, st, nil, chatStr, &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{Chat: chatJID, Sender: senderJID, IsFromMe: true},
			ID:            "SEC-1",
			Timestamp:     baseTS.Add(50 * time.Second),
		},
		Message: &waE2E.Message{
			SecretEncryptedMessage: &waE2E.SecretEncryptedMessage{
				SecretEncType: waE2E.SecretEncryptedMessage_MESSAGE_EDIT.Enum(),
			},
		},
	}, "Budi", nil)
	if inserted {
		t.Fatal("expected SecretEncryptedMessage not to insert an 'other' row")
	}

	// 5. PinInChatMessage sets is_pinned on MSG-1 and records readable pin event
	inserted = handleMessage(ctx, nil, st, nil, chatStr, &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{Chat: chatJID, Sender: senderJID, IsFromMe: false},
			ID:            "PIN-1",
			Timestamp:     baseTS.Add(60 * time.Second),
			PushName:      "Budi",
		},
		Message: &waE2E.Message{
			PinInChatMessage: &waE2E.PinInChatMessage{
				Type: waE2E.PinInChatMessage_PIN_FOR_ALL.Enum(),
				Key:  &waCommon.MessageKey{ID: proto.String("MSG-1")},
			},
		},
	}, "Budi", nil)
	if !inserted {
		t.Fatal("expected PinInChatMessage to save a pin event")
	}

	// 6. ReactionMessage attaches emoji to MSG-1 without inserting an 'other' row
	inserted = handleMessage(ctx, nil, st, nil, chatStr, &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{Chat: chatJID, Sender: senderJID, IsFromMe: false},
			ID:            "REACT-1",
			Timestamp:     baseTS.Add(70 * time.Second),
			PushName:      "Budi",
		},
		Message: &waE2E.Message{
			ReactionMessage: &waE2E.ReactionMessage{
				Key:  &waCommon.MessageKey{ID: proto.String("MSG-1")},
				Text: proto.String("👍"),
			},
		},
	}, "Budi", nil)
	if inserted {
		t.Fatal("expected ReactionMessage not to insert a separate row")
	}

	msgs, err := st.GetMessages(ctx, store.GetMessagesOptions{Chat: "Budi", Limit: 20})
	if err != nil {
		t.Fatalf("GetMessages: %v", err)
	}
	if len(msgs) != 3 {
		t.Fatalf("got %d messages, want 3 (MSG-1, MSG-HIST-EDIT, PIN-1); msgs=%+v", len(msgs), msgs)
	}

	byID := make(map[string]store.MessageView, len(msgs))
	for _, m := range msgs {
		byID[m.ID] = m
	}

	m1 := byID["MSG-1"]
	if m1.Text != "versi edit https://example.com" || !m1.IsEdited || m1.EditedAt != editTS.Unix() {
		t.Fatalf("unexpected MSG-1 edit state: %+v", m1)
	}
	if !m1.IsPinned {
		t.Fatalf("expected MSG-1 to be pinned: %+v", m1)
	}
	if len(m1.URLs) != 1 || m1.URLs[0] != "https://example.com" {
		t.Fatalf("expected MSG-1 URLs to update on edit, got %+v", m1.URLs)
	}
	if len(m1.Reactions) != 1 || m1.Reactions[0].Emoji != "👍" || m1.Reactions[0].Sender != "Budi" {
		t.Fatalf("unexpected MSG-1 reactions: %+v", m1.Reactions)
	}

	pinMsg := byID["PIN-1"]
	if pinMsg.Type != "pin" || pinMsg.ReplyToID != "MSG-1" {
		t.Fatalf("unexpected PIN-1 record: %+v", pinMsg)
	}

	histMsg := byID["MSG-HIST-EDIT"]
	if !histMsg.IsEdited || histMsg.Text != "pesan history sudah diedit" {
		t.Fatalf("unexpected MSG-HIST-EDIT record: %+v", histMsg)
	}
}

func TestHandleMessageForwarded(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()

	chatStr := "628111111111@s.whatsapp.net"
	if err := st.SyncConfig(ctx, []privacy.ChatEntry{{JID: chatStr, Label: "Budi"}}, 90); err != nil {
		t.Fatal(err)
	}
	chatJID, _ := types.ParseJID(chatStr)
	senderJID, _ := types.ParseJID(chatStr)
	baseTS := time.Now().Add(-5 * time.Minute)

	// 1. Normal non-forwarded message
	if !handleMessage(ctx, nil, st, nil, chatStr, &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{Chat: chatJID, Sender: senderJID},
			ID:            "NORM-1",
			Timestamp:     baseTS,
			PushName:      "Budi",
		},
		Message: &waE2E.Message{Conversation: proto.String("pesan biasa")},
	}, "Budi", nil) {
		t.Fatal("expected NORM-1 to insert")
	}

	// 2. Forwarded ExtendedTextMessage (score 1)
	if !handleMessage(ctx, nil, st, nil, chatStr, &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{Chat: chatJID, Sender: senderJID},
			ID:            "FWD-1",
			Timestamp:     baseTS.Add(10 * time.Second),
			PushName:      "Budi",
		},
		Message: &waE2E.Message{
			ExtendedTextMessage: &waE2E.ExtendedTextMessage{
				Text: proto.String("info diteruskan"),
				ContextInfo: &waE2E.ContextInfo{
					IsForwarded:     proto.Bool(true),
					ForwardingScore: proto.Uint32(1),
				},
			},
		},
	}, "Budi", nil) {
		t.Fatal("expected FWD-1 to insert")
	}

	// 3. Frequently forwarded image (score 5, IsForwarded omitted)
	if !handleMessage(ctx, nil, st, nil, chatStr, &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{Chat: chatJID, Sender: senderJID},
			ID:            "FWD-MANY",
			Timestamp:     baseTS.Add(20 * time.Second),
			PushName:      "Budi",
		},
		Message: &waE2E.Message{
			ImageMessage: &waE2E.ImageMessage{
				Caption:  proto.String("broadcast ramai"),
				Mimetype: proto.String("image/jpeg"),
				ContextInfo: &waE2E.ContextInfo{
					ForwardingScore: proto.Uint32(5),
				},
			},
		},
	}, "Budi", nil) {
		t.Fatal("expected FWD-MANY to insert")
	}

	// 4. BotForwardedMessage wrapper
	if !handleMessage(ctx, nil, st, nil, chatStr, &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{Chat: chatJID, Sender: senderJID},
			ID:            "FWD-BOT",
			Timestamp:     baseTS.Add(30 * time.Second),
			PushName:      "Budi",
		},
		Message: &waE2E.Message{
			BotForwardedMessage: &waE2E.FutureProofMessage{
				Message: &waE2E.Message{
					Conversation: proto.String("dari bot"),
				},
			},
		},
	}, "Budi", nil) {
		t.Fatal("expected FWD-BOT to insert")
	}

	msgs, err := st.GetMessages(ctx, store.GetMessagesOptions{Chat: "Budi", Limit: 10})
	if err != nil {
		t.Fatalf("GetMessages: %v", err)
	}
	if len(msgs) != 4 {
		t.Fatalf("got %d messages, want 4", len(msgs))
	}
	byID := make(map[string]store.MessageView, len(msgs))
	for _, m := range msgs {
		byID[m.ID] = m
	}

	if byID["NORM-1"].IsForwarded || byID["NORM-1"].ForwardingScore != 0 {
		t.Fatalf("NORM-1 should not be forwarded: %+v", byID["NORM-1"])
	}
	if !byID["FWD-1"].IsForwarded || byID["FWD-1"].ForwardingScore != 1 {
		t.Fatalf("FWD-1 unexpected forward state: %+v", byID["FWD-1"])
	}
	if !byID["FWD-MANY"].IsForwarded || byID["FWD-MANY"].ForwardingScore != 5 {
		t.Fatalf("FWD-MANY unexpected forward state: %+v", byID["FWD-MANY"])
	}
	if !byID["FWD-BOT"].IsForwarded {
		t.Fatalf("FWD-BOT expected IsForwarded=true: %+v", byID["FWD-BOT"])
	}
}

func TestRecordDirectoryFromConversationSkipsEmptyDMs(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()

	// 1. Empty DM conversation should NOT be inserted
	emptyDMJID, _ := types.ParseJID("628300000001@s.whatsapp.net")
	recordDirectoryFromConversation(ctx, nil, st, emptyDMJID, &waHistorySync.Conversation{
		ID:   proto.String(emptyDMJID.String()),
		Name: proto.String("Kontak Kosong"),
	})
	if _, ok, err := st.GetDirectoryEntry(ctx, emptyDMJID.String()); err != nil || ok {
		t.Fatalf("expected empty DM not inserted, got (ok=%v, err=%v)", ok, err)
	}

	// 2. Empty DM conversation for an already-existing chatted DM enriches name and preserves LastMessageAt
	existingTS := time.Now().Unix() - 120
	existingDMJID, _ := types.ParseJID("628300000002@s.whatsapp.net")
	if err := st.UpsertDirectoryChat(ctx, store.DirectoryEntry{
		JID:           existingDMJID.String(),
		Phone:         "628300000002",
		LastMessageAt: existingTS,
		Source:        "message",
	}); err != nil {
		t.Fatal(err)
	}
	recordDirectoryFromConversation(ctx, nil, st, existingDMJID, &waHistorySync.Conversation{
		ID:   proto.String(existingDMJID.String()),
		Name: proto.String("Nama Baru"),
	})
	entry, ok, err := st.GetDirectoryEntry(ctx, existingDMJID.String())
	if err != nil || !ok {
		t.Fatalf("expected existing DM preserved, got (ok=%v, err=%v)", ok, err)
	}
	if entry.Name != "Nama Baru" || entry.LastMessageAt != existingTS {
		t.Fatalf("unexpected enriched DM entry: %+v (want name='Nama Baru', lastTS=%d)", entry, existingTS)
	}

	// 3. DM conversation with LastMsgTimestamp > 0 IS inserted and visible
	activeTS := uint64(time.Now().Unix() - 30)
	activeDMJID, _ := types.ParseJID("628300000003@s.whatsapp.net")
	recordDirectoryFromConversation(ctx, nil, st, activeDMJID, &waHistorySync.Conversation{
		ID:               proto.String(activeDMJID.String()),
		Name:             proto.String("DM Aktif"),
		LastMsgTimestamp: proto.Uint64(activeTS),
	})
	if entry, ok, err := st.GetDirectoryEntry(ctx, activeDMJID.String()); err != nil || !ok || entry.LastMessageAt != int64(activeTS) {
		t.Fatalf("expected active DM inserted with ts=%d, got (%+v, ok=%v, err=%v)", activeTS, entry, ok, err)
	}

	// 4. Group conversation with LastMsgTimestamp unset IS inserted and visible
	groupJID, _ := types.ParseJID("120363888000@g.us")
	recordDirectoryFromConversation(ctx, nil, st, groupJID, &waHistorySync.Conversation{
		ID:   proto.String(groupJID.String()),
		Name: proto.String("Grup Kosong"),
	})
	if entry, ok, err := st.GetDirectoryEntry(ctx, groupJID.String()); err != nil || !ok || !entry.IsGroup {
		t.Fatalf("expected empty group inserted, got (%+v, ok=%v, err=%v)", entry, ok, err)
	}

	dir, err := st.ListDirectory(ctx, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(dir) != 3 {
		t.Fatalf("ListDirectory len = %d, want 3: %+v", len(dir), dir)
	}
}
