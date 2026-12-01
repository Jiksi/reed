package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Jiksi/reed/internal/api"
	"github.com/Jiksi/reed/internal/config"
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
	switch subcmd {
	case "run":
		if err := runCmd(os.Args[2:], logger); err != nil {
			logger.Error("run failed", "err", err)
			os.Exit(1)
		}
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "unknown subcommand %q\n\n", subcmd)
		printUsage()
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
		Listen:   cfg.Server.Listen,
		Store:    st,
		Redactor: redactor,
		WAStatus: waSvc,
		Logger:   logger,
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

func printUsage() {
	fmt.Fprintln(os.Stderr, "Usage: wa-reader <command> [flags]")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "Commands:")
	fmt.Fprintln(os.Stderr, "  run    Start WhatsApp reader service")
	fmt.Fprintln(os.Stderr, "  help   Show this help message")
}
