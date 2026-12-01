package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Jiksi/reed/internal/api"
	"github.com/Jiksi/reed/internal/config"
	"github.com/Jiksi/reed/internal/mcp"
	"github.com/Jiksi/reed/internal/privacy"
	"github.com/Jiksi/reed/internal/store"
	"github.com/Jiksi/reed/internal/wa"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	subcmd := os.Args[1]
	var err error
	switch subcmd {
	case "run":
		err = runCmd(os.Args[2:], logger)
	case "mcp":
		err = mcpCmd()
	case "tokens":
		err = tokensCmd(os.Args[2:])
	case "purge":
		err = purgeCmd(os.Args[2:])
	case "pause":
		err = setPausedCmd(os.Args[2:], true)
	case "resume":
		err = setPausedCmd(os.Args[2:], false)
	case "status":
		err = statusCmd(os.Args[2:])
	case "help", "-h", "--help":
		printUsage()
		return
	default:
		fmt.Fprintf(os.Stderr, "unknown subcommand %q\n\n", subcmd)
		printUsage()
		os.Exit(1)
	}

	if err != nil {
		logger.Error("command failed", "cmd", subcmd, "err", err)
		os.Exit(1)
	}
}

func runCmd(args []string, logger *slog.Logger) error {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	cfgPath := fs.String("config", "config.yaml", "path to config.yaml")
	if err := fs.Parse(args); err != nil {
		return err
	}

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	st, err := store.Open(ctx, cfg.Storage.MessagesDB)
	if err != nil {
		return err
	}
	defer st.Close()

	chatEntries := make([]privacy.ChatEntry, 0, len(cfg.Privacy.Chats))
	for _, c := range cfg.Privacy.Chats {
		chatEntries = append(chatEntries, privacy.ChatEntry{JID: c.JID, Label: c.Label})
	}
	if err := st.SyncConfig(ctx, chatEntries, cfg.Privacy.MaxAgeDays); err != nil {
		return err
	}

	// Run retention at startup and then every 24h.
	if err := st.RunRetention(ctx, cfg.Privacy.MaxAgeDays, cfg.Audit.RetentionDays); err != nil {
		logger.Warn("initial retention run failed", "err", err)
	}
	go startRetentionLoop(ctx, st, cfg.Privacy.MaxAgeDays, cfg.Audit.RetentionDays, logger)

	waSvc, err := wa.NewService(ctx, cfg.Storage.SessionDB, logger)
	if err != nil {
		return err
	}
	defer waSvc.Disconnect()

	filter := privacy.NewFilter(
		cfg.Privacy.Mode,
		cfg.Privacy.AllowGroups,
		cfg.Privacy.AllowStatus,
		cfg.Privacy.AllowNewsletters,
		chatEntries,
		waSvc.Client.Store.LIDs,
	)
	wa.RegisterIngestionHandler(ctx, waSvc, filter, st, logger)

	redactor := privacy.NewRedactor(
		cfg.Privacy.Redact.CardNumbers,
		cfg.Privacy.Redact.OTP,
		cfg.Privacy.Redact.Keywords,
		cfg.Privacy.MaxTextLen,
	)
	apiSrv, err := api.NewServer(api.ServerConfig{
		Listen:         cfg.Server.Listen,
		Store:          st,
		Redactor:       redactor,
		WAStatus:       waSvc,
		Logger:         logger,
		AuthMiddleware: api.NewAuthMiddleware(cfg.Tokens),
		AuditEnabled:   cfg.Audit.Enabled,
		PauseChecker: func() bool {
			paused, err := st.IsPaused(ctx)
			return err == nil && paused
		},
	})
	if err != nil {
		return err
	}

	httpSrv := &http.Server{
		Addr:              cfg.Server.Listen,
		Handler:           apiSrv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	if err := waSvc.Connect(ctx); err != nil {
		return err
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("REST API listening", "addr", cfg.Server.Listen)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	logger.Info("wa-reader running; press Ctrl+C to stop")
	select {
	case <-ctx.Done():
		logger.Info("shutdown signal received; disconnecting")
	case err := <-errCh:
		return fmt.Errorf("http server error: %w", err)
	}

	shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutCtx)
	return nil
}

func startRetentionLoop(ctx context.Context, st *store.Store, maxAgeDays, auditRetentionDays int, logger *slog.Logger) {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := st.RunRetention(ctx, maxAgeDays, auditRetentionDays); err != nil {
				logger.Warn("scheduled retention failed", "err", err)
			}
		}
	}
}

func tokensCmd(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: wa-reader tokens <new|revoke> [flags]")
	}
	sub := args[0]
	switch sub {
	case "new":
		fs := flag.NewFlagSet("tokens new", flag.ContinueOnError)
		cfgPath := fs.String("config", "config.yaml", "path to config.yaml")
		name := fs.String("name", "", "token name")
		chats := fs.String("chats", "*", "comma-separated chat labels/JIDs or *")
		maxAge := fs.Int("max-age", 90, "max message age in days")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if strings.TrimSpace(*name) == "" {
			return fmt.Errorf("--name is required")
		}

		cfg, err := config.Load(*cfgPath)
		if err != nil {
			return err
		}
		for _, t := range cfg.Tokens {
			if t.Name == *name {
				return fmt.Errorf("token %q already exists", *name)
			}
		}

		rawBytes := make([]byte, 32)
		if _, err := rand.Read(rawBytes); err != nil {
			return fmt.Errorf("generate random token: %w", err)
		}
		rawToken := hex.EncodeToString(rawBytes)
		sum := sha256.Sum256([]byte(rawToken))
		hashHex := hex.EncodeToString(sum[:])

		var chatList []string
		for _, c := range strings.Split(*chats, ",") {
			if trimmed := strings.TrimSpace(c); trimmed != "" {
				chatList = append(chatList, trimmed)
			}
		}

		cfg.Tokens = append(cfg.Tokens, config.TokenConfig{
			Name:       *name,
			SHA256:     hashHex,
			Chats:      chatList,
			MaxAgeDays: *maxAge,
		})
		if err := config.Save(*cfgPath, cfg); err != nil {
			return err
		}

		fmt.Printf("Token %q created and saved to %s (hash only).\n", *name, *cfgPath)
		fmt.Printf("Raw token (save now, will not be shown again):\n%s\n", rawToken)
		return nil

	case "revoke":
		fs := flag.NewFlagSet("tokens revoke", flag.ContinueOnError)
		cfgPath := fs.String("config", "config.yaml", "path to config.yaml")
		name := fs.String("name", "", "token name")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if strings.TrimSpace(*name) == "" {
			return fmt.Errorf("--name is required")
		}

		cfg, err := config.Load(*cfgPath)
		if err != nil {
			return err
		}
		kept := cfg.Tokens[:0]
		found := false
		for _, t := range cfg.Tokens {
			if t.Name == *name {
				found = true
				continue
			}
			kept = append(kept, t)
		}
		if !found {
			return fmt.Errorf("token %q not found", *name)
		}
		cfg.Tokens = kept
		if err := config.Save(*cfgPath, cfg); err != nil {
			return err
		}
		fmt.Printf("Token %q revoked from %s.\n", *name, *cfgPath)
		return nil

	default:
		return fmt.Errorf("unknown tokens subcommand %q (expected new or revoke)", sub)
	}
}

func purgeCmd(args []string) error {
	fs := flag.NewFlagSet("purge", flag.ContinueOnError)
	cfgPath := fs.String("config", "config.yaml", "path to config.yaml")
	chat := fs.String("chat", "", "chat label or JID to purge")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*chat) == "" {
		return fmt.Errorf("--chat is required")
	}

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		return err
	}
	ctx := context.Background()
	st, err := store.Open(ctx, cfg.Storage.MessagesDB)
	if err != nil {
		return err
	}
	defer st.Close()

	deleted, err := st.PurgeChat(ctx, *chat)
	if err != nil {
		return err
	}
	fmt.Printf("Purged %d messages for chat %q.\n", deleted, *chat)
	return nil
}

func setPausedCmd(args []string, paused bool) error {
	fs := flag.NewFlagSet("pause", flag.ContinueOnError)
	cfgPath := fs.String("config", "config.yaml", "path to config.yaml")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg, err := config.Load(*cfgPath)
	if err != nil {
		return err
	}
	ctx := context.Background()
	st, err := store.Open(ctx, cfg.Storage.MessagesDB)
	if err != nil {
		return err
	}
	defer st.Close()

	if err := st.SetPaused(ctx, paused); err != nil {
		return err
	}
	if paused {
		fmt.Println("wa-reader paused (ingestion & API disabled).")
	} else {
		fmt.Println("wa-reader resumed.")
	}
	return nil
}

func statusCmd(args []string) error {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	cfgPath := fs.String("config", "config.yaml", "path to config.yaml")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg, err := config.Load(*cfgPath)
	if err != nil {
		return err
	}
	ctx := context.Background()
	st, err := store.Open(ctx, cfg.Storage.MessagesDB)
	if err != nil {
		return err
	}
	defer st.Close()

	stats, err := st.GetStats(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("Paused:            %v\n", stats.Paused)
	fmt.Printf("Allowed chats:     %d\n", stats.AllowedChats)
	fmt.Printf("Readable messages: %d\n", stats.ReadableMessages)
	fmt.Printf("Audit entries:     %d\n", stats.AuditEntries)
	return nil
}

func mcpCmd() error {
	return mcp.ServeStdio(os.Getenv("WA_READER_URL"), os.Getenv("WA_READER_TOKEN"))
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "Usage: wa-reader <command> [flags]")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "Commands:")
	fmt.Fprintln(os.Stderr, "  run      Start WhatsApp reader & REST API service")
	fmt.Fprintln(os.Stderr, "  mcp      Start stdio MCP server wrapping local REST API")
	fmt.Fprintln(os.Stderr, "  tokens   Manage API bearer tokens (new, revoke)")
	fmt.Fprintln(os.Stderr, "  purge    Delete all stored messages for a chat (--chat)")
	fmt.Fprintln(os.Stderr, "  pause    Emergency kill switch: stop ingestion and API (503)")
	fmt.Fprintln(os.Stderr, "  resume   Resume ingestion and API")
	fmt.Fprintln(os.Stderr, "  status   Show database and pause status")
	fmt.Fprintln(os.Stderr, "  help     Show this help message")
}
