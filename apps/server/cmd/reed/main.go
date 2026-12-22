package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/Jiksi/reed/apps/server/internal/api"
	"github.com/Jiksi/reed/apps/server/internal/config"
	"github.com/Jiksi/reed/apps/server/internal/mcp"
	"github.com/Jiksi/reed/apps/server/internal/mediastore"
	"github.com/Jiksi/reed/apps/server/internal/privacy"
	"github.com/Jiksi/reed/apps/server/internal/store"
	"github.com/Jiksi/reed/apps/server/internal/version"
	"github.com/Jiksi/reed/apps/server/internal/wa"
	"go.mau.fi/whatsmeow/types/events"
)

func main() {
	logBuf := wa.NewLogBuffer(200)
	textHandler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	logger := slog.New(wa.NewTeeHandler(textHandler, logBuf))

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	subcmd := os.Args[1]
	var err error
	switch subcmd {
	case "run":
		err = runCmd(os.Args[2:], logger, logBuf)
	case "mcp":
		err = mcpCmd()
	case "tokens":
		err = tokensCmd(os.Args[2:])
	case "owner":
		err = ownerCmd(os.Args[2:])
	case "purge":
		err = purgeCmd(os.Args[2:])
	case "pause":
		err = setPausedCmd(os.Args[2:], true)
	case "resume":
		err = setPausedCmd(os.Args[2:], false)
	case "status":
		err = statusCmd(os.Args[2:])
	case "groups":
		err = groupsCmd(os.Args[2:], logger)
	case "version", "-v", "--version":
		fmt.Printf("reed %s\n", version.Version)
		return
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

func runCmd(args []string, logger *slog.Logger, logBuf *wa.LogBuffer) error {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	cfgPath := fs.String("config", "config.yaml", "path to config.yaml")
	if err := fs.Parse(args); err != nil {
		return err
	}

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			cfg = config.Default()
			logger.Warn("config file not found; starting with defaults", "path", *cfgPath)
		} else {
			return err
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	st, err := store.Open(ctx, cfg.Storage.MessagesDB)
	if err != nil {
		return err
	}
	defer st.Close()

	if err := st.SeedFromConfigIfNeeded(ctx, cfg); err != nil {
		return err
	}
	_ = st.MarkInterruptedJobsFailed(ctx)

	appSettings, err := st.GetAppSettings(ctx)
	if err != nil {
		return err
	}

	if err := st.RunRetention(ctx, appSettings.MaxAgeDays, appSettings.AuditRetentionDays); err != nil {
		logger.Warn("initial retention run failed", "err", err)
	}
	go startRetentionLoop(ctx, st, logger)

	hub := wa.NewEventHub()
	mediaDir := filepath.Join(filepath.Dir(cfg.Storage.MessagesDB), "media")
	sessionsDir := filepath.Join(filepath.Dir(cfg.Storage.MessagesDB), "sessions")
	crateCfg, err := st.GetCrateConnector(ctx)
	if err != nil {
		logger.Warn("failed to load crate connector settings; using defaults", "err", err)
		crateCfg = store.DefaultCrateConnectorConfig()
	}
	mediaStore := mediastore.NewManager(mediaDir, crateCfg)

	waMgr := wa.NewManager(wa.ManagerConfig{
		Store:            st,
		Hub:              hub,
		Logger:           logger,
		DefaultSessionDB: cfg.Storage.SessionDB,
		SessionsDir:      sessionsDir,
		MediaDir:         mediaDir,
		MediaStore:       mediaStore,
		Privacy:          cfg.Privacy,
	})
	defer waMgr.DisconnectAll()

	redactor := privacy.NewRedactor(
		appSettings.RedactCardNumbers,
		appSettings.RedactOTP,
		appSettings.RedactKeywords,
		appSettings.MaxTextLen,
	)

	dynAuth, err := api.NewDynamicAuth(ctx, st)
	if err != nil {
		return err
	}

	mcpHandler := mcp.NewStreamableHTTPHandler(st, redactor, true, func(rCtx context.Context) (string, store.Scope) {
		return api.TokenNameFromContext(rCtx), api.ScopeFromContext(rCtx)
	}, mcp.WithMediaStore(mediaStore))

	apiSrv, err := api.NewServer(api.ServerConfig{
		Listen:           cfg.Server.Listen,
		PublicURL:        cfg.Server.PublicURL,
		RequireAdminAuth: cfg.Auth.IsPasskeyRequired(),
		SessionTTL:       cfg.Auth.EffectiveSessionTTL(),
		Store:            st,
		Redactor:         redactor,
		WAStatus:         waMgr,
		WAControl:        waMgr,
		AccountMgr:       waMgr,
		SyncManager:      waMgr.SyncManager(),
		EventHub:         hub,
		LogBuffer:        logBuf,
		Logger:           logger,
		DynamicAuth:      dynAuth,
		MCPHandler:       mcpHandler,
		MediaDir:         mediaDir,
		MediaStore:       mediaStore,
		AuditEnabled:     appSettings.AuditEnabled,
		AuditChecker: func() bool {
			s, err := st.GetAppSettings(ctx)
			return err == nil && s.AuditEnabled
		},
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

	errCh := make(chan error, 1)
	go func() {
		logAttrs := []any{
			"api", "http://" + cfg.Server.Listen,
			"mcp_http", "http://" + cfg.Server.Listen + "/mcp",
		}
		if cfg.Server.PublicURL != "" {
			logAttrs = append(logAttrs, "public_app", cfg.Server.PublicURL+"/app/")
		}
		logger.Info("HTTP server listening", logAttrs...)
		if cfg.Auth.IsPasskeyRequired() {
			if n, err := st.CountPasskeys(ctx); err == nil && n == 0 {
				logger.Warn("no passkeys registered yet; run 'reed owner invite' to register your first passkey")
			}
		}
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	if err := waMgr.StartAll(ctx); err != nil {
		return err
	}

	logger.Info("reed v2 running; press Ctrl+C to stop")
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

func startRetentionLoop(ctx context.Context, st *store.Store, logger *slog.Logger) {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			settings, err := st.GetAppSettings(ctx)
			if err != nil {
				logger.Warn("load settings for retention failed", "err", err)
				continue
			}
			if err := st.RunRetention(ctx, settings.MaxAgeDays, settings.AuditRetentionDays); err != nil {
				logger.Warn("scheduled retention failed", "err", err)
			}
		}
	}
}

func openStoreWithSeed(cfgPath string) (*config.Config, *store.Store, error) {
	cfg, err := config.Load(cfgPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			cfg = config.Default()
		} else {
			return nil, nil, err
		}
	}
	ctx := context.Background()
	st, err := store.Open(ctx, cfg.Storage.MessagesDB)
	if err != nil {
		return nil, nil, err
	}
	if err := st.SeedFromConfigIfNeeded(ctx, cfg); err != nil {
		_ = st.Close()
		return nil, nil, err
	}
	return cfg, st, nil
}

func splitCSV(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func tokensCmd(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: reed tokens <new|update|revoke|list> [flags]")
	}
	sub := args[0]
	switch sub {
	case "list":
		fs := flag.NewFlagSet("tokens list", flag.ContinueOnError)
		cfgPath := fs.String("config", "config.yaml", "path to config.yaml")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		_, st, err := openStoreWithSeed(*cfgPath)
		if err != nil {
			return err
		}
		defer st.Close()
		tokens, err := st.ListTokens(context.Background())
		if err != nil {
			return err
		}
		for _, t := range tokens {
			groupNames := make([]string, 0, len(t.GroupRefs))
			for _, g := range t.GroupRefs {
				groupNames = append(groupNames, g.Name)
			}
			if len(groupNames) == 0 && len(t.Groups) > 0 {
				groupNames = t.Groups
			}
			accountNames := make([]string, 0, len(t.AccountRefs))
			for _, a := range t.AccountRefs {
				accountNames = append(accountNames, a.Name)
			}
			if len(accountNames) == 0 && len(t.Accounts) > 0 {
				accountNames = t.Accounts
			}
			fmt.Printf("%s\taccounts=%s\tgroups=%s\tchats=%s\tmax_age_days=%d\n",
				t.Name, strings.Join(accountNames, ","), strings.Join(groupNames, ","), strings.Join(t.Chats, ","), t.MaxAgeDays)
		}
		return nil

	case "new":
		fs := flag.NewFlagSet("tokens new", flag.ContinueOnError)
		cfgPath := fs.String("config", "config.yaml", "path to config.yaml")
		name := fs.String("name", "", "token name")
		chats := fs.String("chats", "", "comma-separated chat labels/JIDs or * (defaults to * when --groups and --accounts are empty)")
		groups := fs.String("groups", "", "comma-separated chat group names or IDs")
		accounts := fs.String("accounts", "", "comma-separated WhatsApp account names or IDs")
		maxAge := fs.Int("max-age", 90, "max message age in days")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if strings.TrimSpace(*name) == "" {
			return fmt.Errorf("--name is required")
		}

		_, st, err := openStoreWithSeed(*cfgPath)
		if err != nil {
			return err
		}
		defer st.Close()

		rawBytes := make([]byte, 32)
		if _, err := rand.Read(rawBytes); err != nil {
			return fmt.Errorf("generate random token: %w", err)
		}
		rawToken := hex.EncodeToString(rawBytes)
		sum := sha256.Sum256([]byte(rawToken))
		hashHex := hex.EncodeToString(sum[:])

		chatList := splitCSV(*chats)
		groupList := splitCSV(*groups)
		accountList := splitCSV(*accounts)

		if _, err := st.CreateTokenWithFullScope(context.Background(), *name, hashHex, chatList, groupList, accountList, *maxAge); err != nil {
			return err
		}

		fmt.Printf("Token %q created and saved.\n", *name)
		fmt.Printf("Raw token (save now, will not be shown again):\n%s\n", rawToken)
		return nil

	case "update":
		fs := flag.NewFlagSet("tokens update", flag.ContinueOnError)
		cfgPath := fs.String("config", "config.yaml", "path to config.yaml")
		name := fs.String("name", "", "token name")
		chats := fs.String("chats", "", "comma-separated chat labels/JIDs or *")
		groups := fs.String("groups", "", "comma-separated chat group names or IDs")
		accounts := fs.String("accounts", "", "comma-separated WhatsApp account names or IDs")
		maxAge := fs.Int("max-age", 90, "max message age in days")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if strings.TrimSpace(*name) == "" {
			return fmt.Errorf("--name is required")
		}

		_, st, err := openStoreWithSeed(*cfgPath)
		if err != nil {
			return err
		}
		defer st.Close()

		chatList := splitCSV(*chats)
		groupList := splitCSV(*groups)
		accountList := splitCSV(*accounts)
		if _, err := st.UpdateTokenWithAccounts(context.Background(), *name, chatList, groupList, accountList, *maxAge); err != nil {
			return err
		}
		fmt.Printf("Token %q scope updated (bearer secret unchanged).\n", *name)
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

		_, st, err := openStoreWithSeed(*cfgPath)
		if err != nil {
			return err
		}
		defer st.Close()

		removed, err := st.RevokeToken(context.Background(), *name)
		if err != nil {
			return err
		}
		if !removed {
			return fmt.Errorf("token %q not found", *name)
		}
		fmt.Printf("Token %q revoked.\n", *name)
		return nil

	default:
		return fmt.Errorf("unknown tokens subcommand %q (expected new, update, revoke, or list)", sub)
	}
}

func purgeCmd(args []string) error {
	fs := flag.NewFlagSet("purge", flag.ContinueOnError)
	cfgPath := fs.String("config", "config.yaml", "path to config.yaml")
	account := fs.String("account", "", "optional WhatsApp account name or ID (defaults to default)")
	chat := fs.String("chat", "", "chat label or JID to purge")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*chat) == "" {
		return fmt.Errorf("--chat is required")
	}

	_, st, err := openStoreWithSeed(*cfgPath)
	if err != nil {
		return err
	}
	defer st.Close()

	accID, err := st.ResolveAccountID(context.Background(), *account)
	if err != nil {
		return err
	}
	deleted, err := st.PurgeChatForAccount(context.Background(), accID, *chat)
	if err != nil {
		return err
	}
	fmt.Printf("Purged %d messages for chat %q (account %s).\n", deleted, *chat, accID)
	return nil
}

func setPausedCmd(args []string, paused bool) error {
	fs := flag.NewFlagSet("pause", flag.ContinueOnError)
	cfgPath := fs.String("config", "config.yaml", "path to config.yaml")
	if err := fs.Parse(args); err != nil {
		return err
	}
	_, st, err := openStoreWithSeed(*cfgPath)
	if err != nil {
		return err
	}
	defer st.Close()

	if err := st.SetPaused(context.Background(), paused); err != nil {
		return err
	}
	if paused {
		fmt.Println("reed paused (ingestion & API disabled).")
	} else {
		fmt.Println("reed resumed.")
	}
	return nil
}

func statusCmd(args []string) error {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	cfgPath := fs.String("config", "config.yaml", "path to config.yaml")
	if err := fs.Parse(args); err != nil {
		return err
	}
	_, st, err := openStoreWithSeed(*cfgPath)
	if err != nil {
		return err
	}
	defer st.Close()

	stats, err := st.GetStats(context.Background())
	if err != nil {
		return err
	}
	accounts, _ := st.ListAccounts(context.Background())
	fmt.Printf("Accounts:          %d\n", len(accounts))
	fmt.Printf("Paused:            %v\n", stats.Paused)
	fmt.Printf("Allowed chats:     %d\n", stats.AllowedChats)
	fmt.Printf("Discovered chats:  %d\n", stats.DiscoveredChats)
	fmt.Printf("Readable messages: %d\n", stats.ReadableMessages)
	fmt.Printf("Total messages:    %d\n", stats.TotalMessages)
	fmt.Printf("Active tokens:     %d\n", stats.ActiveTokens)
	fmt.Printf("Audit entries:     %d\n", stats.AuditEntries)
	return nil
}

func mcpCmd() error {
	return mcp.ServeStdio(os.Getenv("REED_URL"), os.Getenv("REED_TOKEN"))
}

func groupsCmd(args []string, logger *slog.Logger) error {
	fs := flag.NewFlagSet("groups", flag.ContinueOnError)
	cfgPath := fs.String("config", "config.yaml", "path to config.yaml")
	account := fs.String("account", "", "optional WhatsApp account name or ID (defaults to default)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg, st, err := openStoreWithSeed(*cfgPath)
	if err != nil {
		return err
	}
	acc, err := st.GetAccount(context.Background(), *account)
	_ = st.Close()
	if err != nil {
		return fmt.Errorf("resolve account %q: %w", *account, err)
	}

	sessionPath := cfg.Storage.SessionDB
	if acc.SessionPath != "" {
		sessionPath = acc.SessionPath
	} else if acc.ID != store.DefaultAccountID {
		sessionPath = filepath.Join(filepath.Dir(cfg.Storage.MessagesDB), "sessions", wa.SanitizePathSegment(acc.ID)+".db")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	waSvc, err := wa.NewServiceForAccount(ctx, acc.ID, sessionPath, logger)
	if err != nil {
		return err
	}
	defer waSvc.Disconnect()

	if waSvc.Client.Store.ID == nil {
		return fmt.Errorf("no WhatsApp session found; run 'reed run' first and scan QR")
	}

	connectedCh := make(chan struct{}, 1)
	waSvc.Client.AddEventHandler(func(evt any) {
		if _, ok := evt.(*events.Connected); ok {
			select {
			case connectedCh <- struct{}{}:
			default:
			}
		}
	})

	if err := waSvc.Client.Connect(); err != nil {
		return fmt.Errorf("connect whatsapp: %w", err)
	}

	select {
	case <-connectedCh:
	case <-ctx.Done():
		return fmt.Errorf("timed out waiting for WhatsApp connection: %w", ctx.Err())
	}

	groups, err := waSvc.Client.GetJoinedGroups(ctx)
	if err != nil {
		return fmt.Errorf("get joined groups: %w", err)
	}

	sort.Slice(groups, func(i, j int) bool {
		return strings.ToLower(groups[i].Name) < strings.ToLower(groups[j].Name)
	})

	for _, g := range groups {
		fmt.Printf("%s\t%s\n", g.JID.String(), g.Name)
	}
	fmt.Fprintf(os.Stderr, "Total: %d groups\n", len(groups))
	return nil
}

func ownerCmd(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: reed owner <invite|passkeys|revoke|logout-all> [flags]")
	}
	sub := args[0]
	switch sub {
	case "invite":
		fs := flag.NewFlagSet("owner invite", flag.ContinueOnError)
		cfgPath := fs.String("config", "config.yaml", "path to config.yaml")
		baseURL := fs.String("url", "", "public base URL (e.g. https://reed.jiksi.xyz)")
		ttl := fs.Duration("ttl", 15*time.Minute, "invite expiration duration")
		note := fs.String("note", "", "optional note for this invite")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}

		cfg, st, err := openStoreWithSeed(*cfgPath)
		if err != nil {
			return err
		}
		defer st.Close()

		rawBytes := make([]byte, 32)
		if _, err := rand.Read(rawBytes); err != nil {
			return fmt.Errorf("generate invite token: %w", err)
		}
		rawToken := base64.RawURLEncoding.EncodeToString(rawBytes)
		sum := sha256.Sum256([]byte(rawToken))
		hashHex := hex.EncodeToString(sum[:])

		inv, err := st.CreateAdminInvite(context.Background(), hashHex, *note, *ttl)
		if err != nil {
			return err
		}

		resolvedURL := strings.TrimRight(strings.TrimSpace(*baseURL), "/")
		if resolvedURL == "" {
			resolvedURL = strings.TrimRight(strings.TrimSpace(cfg.Server.PublicURL), "/")
		}
		if resolvedURL == "" {
			resolvedURL = "http://localhost:3000"
		}

		fmt.Printf("One-time owner passkey invite created (expires %s):\n", time.Unix(inv.ExpiresAt, 0).Format(time.RFC3339))
		fmt.Printf("%s/app/invite/%s\n", resolvedURL, rawToken)
		return nil

	case "passkeys":
		fs := flag.NewFlagSet("owner passkeys", flag.ContinueOnError)
		cfgPath := fs.String("config", "config.yaml", "path to config.yaml")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		_, st, err := openStoreWithSeed(*cfgPath)
		if err != nil {
			return err
		}
		defer st.Close()

		list, err := st.ListPasskeys(context.Background())
		if err != nil {
			return err
		}
		if len(list) == 0 {
			fmt.Println("No passkeys registered. Run 'reed owner invite' to create an enrollment link.")
			return nil
		}
		for _, p := range list {
			lastUsed := "never"
			if p.LastUsedAt > 0 {
				lastUsed = time.Unix(p.LastUsedAt, 0).Format(time.RFC3339)
			}
			fmt.Printf("%s\tlabel=%q\tcreated=%s\tlast_used=%s\n",
				p.ID, p.Label, time.Unix(p.CreatedAt, 0).Format(time.RFC3339), lastUsed)
		}
		return nil

	case "revoke":
		fs := flag.NewFlagSet("owner revoke", flag.ContinueOnError)
		cfgPath := fs.String("config", "config.yaml", "path to config.yaml")
		id := fs.String("id", "", "passkey id")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if strings.TrimSpace(*id) == "" {
			return fmt.Errorf("--id is required")
		}
		_, st, err := openStoreWithSeed(*cfgPath)
		if err != nil {
			return err
		}
		defer st.Close()

		removed, err := st.DeletePasskey(context.Background(), strings.TrimSpace(*id))
		if err != nil {
			return err
		}
		if !removed {
			return fmt.Errorf("passkey %q not found", *id)
		}
		fmt.Printf("Passkey %q revoked.\n", *id)
		return nil

	case "logout-all":
		fs := flag.NewFlagSet("owner logout-all", flag.ContinueOnError)
		cfgPath := fs.String("config", "config.yaml", "path to config.yaml")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		_, st, err := openStoreWithSeed(*cfgPath)
		if err != nil {
			return err
		}
		defer st.Close()

		n, err := st.DeleteAllAdminSessions(context.Background())
		if err != nil {
			return err
		}
		fmt.Printf("Cleared %d active admin session(s).\n", n)
		return nil

	default:
		return fmt.Errorf("unknown owner subcommand %q (expected invite, passkeys, revoke, or logout-all)", sub)
	}
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "Usage: reed <command> [flags]")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "Commands:")
	fmt.Fprintln(os.Stderr, "  run      Start WhatsApp reader, MCP HTTP & REST API service")
	fmt.Fprintln(os.Stderr, "  mcp      Start stdio MCP server wrapping local REST API")
	fmt.Fprintln(os.Stderr, "  owner    Manage owner passkeys & recovery invites (invite, passkeys, revoke, logout-all)")
	fmt.Fprintln(os.Stderr, "  groups   List joined WhatsApp groups and their JIDs")
	fmt.Fprintln(os.Stderr, "  tokens   Manage API bearer tokens (new, update, revoke, list)")
	fmt.Fprintln(os.Stderr, "  purge    Delete all stored messages for a chat (--chat)")
	fmt.Fprintln(os.Stderr, "  pause    Emergency kill switch: stop ingestion and API (503)")
	fmt.Fprintln(os.Stderr, "  resume   Resume ingestion and API")
	fmt.Fprintln(os.Stderr, "  status   Show database and pause status")
	fmt.Fprintln(os.Stderr, "  version  Show the reed version")
	fmt.Fprintln(os.Stderr, "  help     Show this help message")
}
