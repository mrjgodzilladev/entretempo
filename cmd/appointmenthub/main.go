package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata" // embed the IANA database: provider timezones must resolve on minimal images

	"github.com/jackc/pgx/v5"

	"appointmenthub.local/app/internal/config"
	"appointmenthub.local/app/internal/database"
	"appointmenthub.local/app/internal/health"
	"appointmenthub.local/app/internal/httpserver"
	"appointmenthub.local/app/internal/i18n"
	"appointmenthub.local/app/internal/identity"
	"appointmenthub.local/app/internal/logging"
	"appointmenthub.local/app/internal/metrics"
	"appointmenthub.local/app/internal/migrate"
	"appointmenthub.local/app/internal/notifications"
	"appointmenthub.local/app/internal/retention"
	"appointmenthub.local/app/internal/scheduling"
	"appointmenthub.local/app/migrations"
	"appointmenthub.local/app/web"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	if err := run(os.Args[1:], os.Getenv); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string, getenv func(string) string) error {
	cfg, err := config.Load(getenv)
	if err != nil {
		return err
	}
	if cfg.Version == "dev" && version != "dev" {
		cfg.Version = version
	}
	logger := logging.New(os.Stdout, cfg.LogLevel)

	cmd := "serve"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "version":
		fmt.Println(cfg.Version)
		return nil
	case "serve":
		return serve(cfg, logger)
	case "migrate":
		return migrateCmd(cfg, logger, args[1:])
	case "bootstrap":
		return bootstrapCmd(cfg, logger, getenv)
	case "worker":
		return workerCmd(cfg, logger, getenv, args[1:])
	case "retention":
		return retentionCmd(cfg, logger, args[1:])
	case "privacy":
		return privacyCmd(cfg, logger, args[1:])
	case "mfa":
		return mfaCmd(cfg, logger, args[1:])
	default:
		return fmt.Errorf("unknown command %q (use serve, migrate, bootstrap, worker, retention, privacy, mfa or version)", cmd)
	}
}

func serve(cfg config.Config, logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.Open(ctx, cfg.DatabaseURL, cfg.DBMaxConns)
	if err != nil {
		return err
	}
	defer db.Close()

	tr, err := i18n.New(cfg.DefaultLocale)
	if err != nil {
		return err
	}

	static, err := fs.Sub(web.Dist, "dist")
	if err != nil {
		return fmt.Errorf("web assets: %w", err)
	}

	runner := migrate.New(db.Pool, migrations.FS)
	h := &health.Service{DB: db, Migrations: runner, Version: cfg.Version}

	sessions := identity.NewSessionService(db.Pool, cfg.SessionTTL, cfg.SessionIdleTTL)
	newLimiter := func(burst int) identity.RateLimiter {
		if cfg.RateLimitBackend == "postgres" {
			return identity.NewPostgresLimiter(db.Pool, burst, time.Minute)
		}
		return identity.NewLimiter(burst, time.Minute)
	}
	loginLimiter := newLimiter(cfg.LoginRateLimit)
	resetNotifier := devResetNotifier{path: os.Getenv("APP_DEV_RESET_FILE")}
	auth := identity.NewAuthService(db.Pool, sessions, loginLimiter, resetNotifier, identity.WithMFAKeys(cfg.MFAEncryptionKeys))
	sched := scheduling.NewService(db)

	handler := httpserver.New(httpserver.Deps{
		Config: cfg, Log: logger, Health: h, I18N: tr, Static: static,
		Auth: auth, Sessions: sessions, Scheduling: sched,
		PublicLimit: newLimiter(cfg.PublicRateLimit),
		AvailLimit:  newLimiter(cfg.AvailabilityRateLimit),
		Metrics:     metrics.New(cfg.Version),
	}).Handler()

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("http server listening", "addr", cfg.Addr, "env", cfg.Env, "version", cfg.Version)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		logger.Info("shutdown requested")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

func migrateCmd(cfg config.Config, logger *slog.Logger, args []string) error {
	action := "up"
	if len(args) > 0 {
		action = args[0]
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	db, err := database.Open(ctx, cfg.MigrationDatabaseURL, 5)
	if err != nil {
		return err
	}
	defer db.Close()

	runner := migrate.New(db.Pool, migrations.FS)
	switch action {
	case "up":
		applied, err := runner.Up(ctx)
		if err != nil {
			return err
		}
		logger.Info("migrations applied", "versions", applied)
	case "down":
		reverted, err := runner.Down(ctx, 1)
		if err != nil {
			return err
		}
		logger.Info("migrations reverted", "versions", reverted)
	case "status":
		applied, pending, err := runner.Status(ctx)
		if err != nil {
			return err
		}
		logger.Info("migration status", "applied", applied, "pending", pending)
	default:
		return fmt.Errorf("unknown migrate action %q (use up, down or status)", action)
	}
	return nil
}

// devResetNotifier writes password reset links to a local file with 0600
// permissions. It is a development/test mechanism, never a real mail sender.
type devResetNotifier struct{ path string }

func (n devResetNotifier) PasswordReset(_ context.Context, _ int64, _ int64, email, rawToken string) error {
	if n.path == "" {
		return nil
	}
	f, err := os.OpenFile(n.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = fmt.Fprintf(f, "%s\t%s\t%s\n", time.Now().UTC().Format(time.RFC3339), email, rawToken)
	return err
}

// bootstrapCmd creates the first organization and admin from environment
// variables. It is idempotent for an existing organization.
func bootstrapCmd(cfg config.Config, logger *slog.Logger, getenv func(string) string) error {
	orgName := getenv("BOOTSTRAP_ORG_NAME")
	orgSlug := getenv("BOOTSTRAP_ORG_SLUG")
	orgTZ := getenv("BOOTSTRAP_ORG_TIMEZONE")
	email := getenv("BOOTSTRAP_ADMIN_EMAIL")
	password := getenv("BOOTSTRAP_ADMIN_PASSWORD")
	if orgName == "" || orgSlug == "" || email == "" || password == "" {
		return fmt.Errorf("BOOTSTRAP_ORG_NAME, BOOTSTRAP_ORG_SLUG, BOOTSTRAP_ADMIN_EMAIL and BOOTSTRAP_ADMIN_PASSWORD are required")
	}
	if orgTZ == "" {
		orgTZ = "America/Sao_Paulo"
	}
	if _, err := time.LoadLocation(orgTZ); err != nil {
		return fmt.Errorf("invalid BOOTSTRAP_ORG_TIMEZONE: %w", err)
	}
	if err := identity.ValidatePassword(password); err != nil {
		return err
	}
	hash, err := identity.HashPassword(password)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := database.Open(ctx, cfg.DatabaseURL, 5)
	if err != nil {
		return err
	}
	defer db.Close()

	var orgID int64
	err = db.Pool.QueryRow(ctx, `
		INSERT INTO organization(name, slug, timezone) VALUES ($1,$2,$3)
		ON CONFLICT (slug) DO UPDATE SET name = organization.name
		RETURNING id`, orgName, orgSlug, orgTZ).Scan(&orgID)
	if err != nil {
		return err
	}
	var userID int64
	err = db.Pool.QueryRow(ctx, `
		INSERT INTO app_user(organization_id, email, password_hash, role)
		VALUES ($1,$2,$3,'admin')
		ON CONFLICT (email) DO NOTHING
		RETURNING id`, orgID, email, hash).Scan(&userID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if userID == 0 {
		logger.Info("bootstrap skipped: admin already exists", "email", email, "organization_id", orgID)
		return nil
	}
	logger.Info("bootstrap complete", "organization_id", orgID, "admin_user_id", userID)
	return nil
}

// workerCmd runs the transactional-outbox worker with a local synthetic sender.
// It never sends real e-mail, SMS or notifications. Use "worker once" to drain
// the queue once and exit.
func workerCmd(cfg config.Config, logger *slog.Logger, getenv func(string) string, args []string) error {
	outboxPath := getenv("APP_OUTBOX_FILE")
	webhookURL := getenv("APP_WEBHOOK_URL")
	if outboxPath == "" && webhookURL == "" {
		return fmt.Errorf("APP_OUTBOX_FILE or APP_WEBHOOK_URL is required (local/synthetic senders; real notifications are not implemented)")
	}
	once := len(args) > 0 && args[0] == "once"
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.Open(ctx, cfg.DatabaseURL, cfg.DBMaxConns)
	if err != nil {
		return err
	}
	defer db.Close()

	const workerID = "outbox-worker"
	var sender notifications.Sender
	if webhookURL != "" {
		allowLocal := strings.EqualFold(getenv("APP_WEBHOOK_ALLOW_LOCAL"), "true")
		ws, err := notifications.NewWebhookSender(webhookURL, getenv("APP_WEBHOOK_SECRET"), allowLocal)
		if err != nil {
			return err
		}
		sender = ws
	} else {
		sender = &notifications.FileSender{Path: outboxPath}
	}
	senderName := "local-file"
	if webhookURL != "" {
		senderName = "webhook"
	}
	logger.Info("outbox worker starting", "once", once, "sender", senderName)

	for {
		if err := notifications.Heartbeat(ctx, db.Pool, workerID); err != nil {
			logger.Warn("outbox heartbeat failed", "error", err)
		}
		processed, err := drainOutbox(ctx, db, sender, workerID, logger)
		if err != nil {
			logger.Error("outbox drain failed", "error", err)
		}
		if once {
			logger.Info("outbox worker finished", "processed", processed)
			return err
		}
		select {
		case <-ctx.Done():
			logger.Info("outbox worker stopping")
			return nil
		case <-time.After(2 * time.Second):
		}
	}
}

// drainOutbox processes every organization in id order. Multiple worker
// processes are safe to run: claims use FOR UPDATE SKIP LOCKED plus a lease.
func drainOutbox(ctx context.Context, db *database.DB, sender notifications.Sender, workerID string, logger *slog.Logger) (int, error) {
	rows, err := db.Pool.Query(ctx, `SELECT id FROM organization ORDER BY id`)
	if err != nil {
		return 0, err
	}
	var orgIDs []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, err
		}
		orgIDs = append(orgIDs, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}

	total := 0
	for _, orgID := range orgIDs {
		w := &notifications.Worker{DB: db, OrganizationID: orgID, Sender: sender}
		if _, err := w.RecoverExpiredLeases(ctx); err != nil {
			return total, err
		}
		for i := 0; i < 100; i++ {
			outcome, err := w.ProcessOnce(ctx, workerID)
			if err != nil {
				return total, err
			}
			if outcome == "idle" {
				break
			}
			total++
			logger.Debug("outbox message", "organization_id", orgID, "outcome", outcome)
		}
	}
	return total, nil
}

// retentionCmd is an operator maintenance command. It requires the migration
// (owner) DSN because it purges rows across organizations; it is never exposed
// over HTTP. Without "apply" it is a dry run.
func retentionCmd(cfg config.Config, logger *slog.Logger, args []string) error {
	apply := len(args) > 0 && args[0] == "apply"
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	db, err := database.Open(ctx, cfg.MigrationDatabaseURL, 5)
	if err != nil {
		return err
	}
	defer db.Close()

	policy := retention.DefaultPolicy()
	now := time.Now()
	if apply {
		counts, err := retention.Apply(ctx, db.Pool, now, policy)
		if err != nil {
			return err
		}
		logger.Info("retention applied", "deleted", counts)
	} else {
		counts, err := retention.Report(ctx, db.Pool, now, policy)
		if err != nil {
			return err
		}
		logger.Info("retention dry run (use: retention apply)", "would_delete", counts)
	}
	kept, err := retention.Retained(ctx, db.Pool)
	if err != nil {
		return err
	}
	logger.Info("retained data requiring human policy", "counts", kept)
	return nil
}

// privacyCmd is an operator-only data-subject tool: export, anonymize or delete
// one customer. Mutations are dry runs unless --apply is given. It requires the
// migration (owner) DSN and never runs over HTTP.
func privacyCmd(cfg config.Config, logger *slog.Logger, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: privacy export|anonymize|delete --org ID --customer ID [--apply] [--out FILE]")
	}
	action := args[0]
	fs := flag.NewFlagSet("privacy", flag.ContinueOnError)
	orgID := fs.Int64("org", 0, "organization id")
	customerID := fs.Int64("customer", 0, "customer id")
	apply := fs.Bool("apply", false, "really modify data (default is a dry run)")
	out := fs.String("out", "", "write the export to this file with 0600 instead of stdout")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if *orgID <= 0 || *customerID <= 0 {
		return fmt.Errorf("--org and --customer are required positive ids")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	db, err := database.Open(ctx, cfg.MigrationDatabaseURL, 5)
	if err != nil {
		return err
	}
	defer db.Close()

	switch action {
	case "export":
		export, err := retention.ExportCustomer(ctx, db.Pool, *orgID, *customerID)
		if err != nil {
			return err
		}
		raw, err := json.MarshalIndent(export, "", "  ")
		if err != nil {
			return err
		}
		if *out != "" {
			if err := os.WriteFile(*out, raw, 0o600); err != nil {
				return err
			}
			logger.Info("privacy export written", "path", *out, "bytes", len(raw))
			return nil
		}
		fmt.Println(string(raw))
		return nil
	case "anonymize":
		counts, err := retention.AnonymizeCustomer(ctx, db.Pool, *orgID, *customerID, *apply)
		if err != nil {
			return err
		}
		logger.Info("privacy anonymize", "apply", *apply, "counts", counts)
		return nil
	case "delete":
		counts, err := retention.DeleteCustomer(ctx, db.Pool, *orgID, *customerID, *apply)
		if err != nil {
			return err
		}
		logger.Info("privacy delete", "apply", *apply, "counts", counts)
		return nil
	default:
		return fmt.Errorf("unknown privacy action %q (use export, anonymize or delete)", action)
	}
}

// mfaCmd rotates encrypted TOTP secrets to the first configured key. It needs
// the owner DSN and never prints a secret.
func mfaCmd(cfg config.Config, logger *slog.Logger, args []string) error {
	if len(args) == 0 || args[0] != "rotate" {
		return fmt.Errorf("usage: mfa rotate (requires MIGRATION_DATABASE_URL and MFA_ENCRYPTION_KEYS)")
	}
	if len(cfg.MFAEncryptionKeys) == 0 {
		return fmt.Errorf("MFA_ENCRYPTION_KEYS (or MFA_ENCRYPTION_KEY) is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	db, err := database.Open(ctx, cfg.MigrationDatabaseURL, 5)
	if err != nil {
		return err
	}
	defer db.Close()
	rotated, failed, err := identity.RotateMFAKeys(ctx, db.Pool, cfg.MFAEncryptionKeys)
	if err != nil {
		return err
	}
	logger.Info("mfa secrets rotated", "rotated", rotated, "failed", failed)
	if failed > 0 {
		return fmt.Errorf("%d TOTP secrets could not be decrypted with the configured keys", failed)
	}
	return nil
}
