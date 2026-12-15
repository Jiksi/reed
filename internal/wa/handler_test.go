package wa

import (
	"testing"

	"go.mau.fi/whatsmeow/proto/waE2E"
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
