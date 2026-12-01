package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Jiksi/reed/internal/config"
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

	waSvc, err := wa.NewService(ctx, cfg.Storage.SessionDB, logger)
	if err != nil {
		return err
	}
	defer waSvc.Disconnect()

	if err := waSvc.Connect(ctx); err != nil {
		return err
	}

	logger.Info("wa-reader running; press Ctrl+C to stop")
	<-ctx.Done()
	logger.Info("shutdown signal received; disconnecting")
	return nil
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "Usage: wa-reader <command> [flags]")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "Commands:")
	fmt.Fprintln(os.Stderr, "  run    Start WhatsApp reader service")
	fmt.Fprintln(os.Stderr, "  help   Show this help message")
}
