package wa

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/mdp/qrterminal/v3"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types/events"
	_ "modernc.org/sqlite"
)

// Service manages the read-only WhatsApp client lifecycle and session store.
type Service struct {
	Client    *whatsmeow.Client
	Container *sqlstore.Container
	log       *slog.Logger
}

// NewService initializes the SQLite session store and creates a whatsmeow client.
// It never logs message contents and never calls any send or mutation methods.
func NewService(ctx context.Context, sessionDBPath string, logger *slog.Logger) (*Service, error) {
	if logger == nil {
		logger = slog.Default()
	}

	dir := filepath.Dir(sessionDBPath)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create session dir %q: %w", dir, err)
	}

	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)", filepath.ToSlash(sessionDBPath))
	container, err := sqlstore.New(ctx, "sqlite", dsn, nil)
	if err != nil {
		return nil, fmt.Errorf("open session store: %w", err)
	}

	if err := os.Chmod(sessionDBPath, 0o600); err != nil && !os.IsNotExist(err) {
		_ = container.Close()
		return nil, fmt.Errorf("chmod session db: %w", err)
	}

	deviceStore, err := container.GetFirstDevice(ctx)
	if err != nil {
		_ = container.Close()
		return nil, fmt.Errorf("get first device: %w", err)
	}

	client := whatsmeow.NewClient(deviceStore, nil)
	client.EnableAutoReconnect = true
	client.AutoTrustIdentity = true

	svc := &Service{
		Client:    client,
		Container: container,
		log:       logger,
	}
	client.AddEventHandler(svc.handleConnectionEvents)
	return svc, nil
}

// Connect establishes the WhatsApp connection, showing a terminal QR code if not yet paired.
func (s *Service) Connect(ctx context.Context) error {
	if s.Client.Store.ID == nil {
		qrChan, err := s.Client.GetQRChannel(ctx)
		if err != nil {
			return fmt.Errorf("get qr channel: %w", err)
		}
		if err := s.Client.Connect(); err != nil {
			return fmt.Errorf("connect for qr login: %w", err)
		}

		s.log.Info("no existing WhatsApp session; scan QR code below")
		for evt := range qrChan {
			if evt.Event == "code" {
				qrterminal.GenerateHalfBlock(evt.Code, qrterminal.L, os.Stdout)
				fmt.Println("Scan QR code di WhatsApp -> Perangkat Tertaut")
			} else {
				s.log.Info("qr pairing event", "event", evt.Event)
				if evt.Event != "success" {
					return fmt.Errorf("qr login ended with event: %s", evt.Event)
				}
			}
		}
		return nil
	}

	s.log.Info("existing WhatsApp session found; connecting")
	if err := s.Client.Connect(); err != nil {
		return fmt.Errorf("connect existing session: %w", err)
	}
	return nil
}

// IsConnected reports whether the WhatsApp client is currently connected.
func (s *Service) IsConnected() bool {
	return s != nil && s.Client != nil && s.Client.IsConnected()
}

// Disconnect cleanly closes the WhatsApp connection and session database.
func (s *Service) Disconnect() {
	if s.Client != nil {
		s.Client.Disconnect()
	}
	if s.Container != nil {
		if err := s.Container.Close(); err != nil {
			s.log.Warn("failed to close session store", "err", err)
		}
	}
}

func (s *Service) handleConnectionEvents(evt any) {
	switch v := evt.(type) {
	case *events.Connected:
		s.log.Info("whatsapp connected")
	case *events.Disconnected:
		s.log.Warn("whatsapp disconnected; auto-reconnect active")
	case *events.LoggedOut:
		s.log.Error("whatsapp logged out", "reason", v.Reason.String(), "on_connect", v.OnConnect)
	case *events.ConnectFailure:
		s.log.Error("whatsapp connect failure", "reason", v.Reason.String())
	case *events.StreamReplaced:
		s.log.Warn("whatsapp stream replaced by another connection")
	}
}
