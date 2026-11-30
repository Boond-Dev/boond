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
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/driftywinds/boond/internal/auth"
	"github.com/driftywinds/boond/internal/config"
	"github.com/driftywinds/boond/internal/httpapi"
	"github.com/driftywinds/boond/internal/store"
)

var (
	version = "0.1.0-dev"
	commit  = "dev"
	date    = "unknown"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "boond:", err)
		os.Exit(1)
	}
}

func run() error {
	cmd := "serve"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	_ = fs.Parse(os.Args[min(2, len(os.Args)):])

	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(log)

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	st, err := store.Open(ctx, cfg.DatabaseURL)
	cancel()
	if err != nil {
		return err
	}
	defer st.Close()

	switch cmd {
	case "migrate":
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		if err := st.Migrate(ctx); err != nil {
			return err
		}
		log.Info("migrations complete")
		return nil
	case "version":
		fmt.Printf("boond %s (%s, %s)\n", version, commit, date)
		return nil
	case "serve":
		if cfg.MigrateOnStart {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			err := st.Migrate(ctx)
			cancel()
			if err != nil {
				return err
			}
		}
		// Admin-panel overrides live in PostgreSQL and are loaded only after
		// migrations so a fresh database does not produce a missing-settings
		// table error before the first startup.
		if settings, err := st.Settings(context.Background()); err == nil && len(settings) > 0 {
			if overridden, err := config.ApplyEnvOverrides(settings); err == nil {
				cfg = overridden
			}
		}
		if err := bootstrap(context.Background(), st, cfg, log); err != nil {
			return err
		}
		if err := ensureAdmin(context.Background(), st, cfg, log); err != nil {
			return err
		}
		go reminderLoop(context.Background(), st, log)
		go purgeLoop(context.Background(), st, log, cfg.StoragePath)
		return serve(cfg, st, log)
	default:
		return fmt.Errorf("unknown command %q (want serve, migrate, or version)", cmd)
	}
}

func bootstrap(ctx context.Context, st *store.Store, cfg config.Config, log *slog.Logger) error {
	n, err := st.CountUsers(ctx)
	if err != nil {
		return err
	}
	if n > 0 || cfg.BootstrapEmail == "" {
		return nil
	}
	if cfg.BootstrapPass == "" {
		return errors.New("BOOND_BOOTSTRAP_PASSWORD is required when creating the first user")
	}
	if len(cfg.BootstrapPass) < 8 {
		return errors.New("BOOND_BOOTSTRAP_PASSWORD must be at least 8 characters")
	}
	hash, err := auth.HashPassword(cfg.BootstrapPass)
	if err != nil {
		return err
	}
	user, err := st.CreateUser(ctx, cfg.BootstrapUser, cfg.BootstrapEmail, cfg.BootstrapUser, hash, cfg.UserQuotaBytes)
	if err != nil {
		return fmt.Errorf("bootstrap user: %w", err)
	}
	if cfg.AutoConfirmEmail {
		_ = st.SetEmailConfirmed(ctx, user.ID)
	}
	log.Info("bootstrap user created", "user_id", user.ID, "username", user.Name)
	return nil
}

func ensureAdmin(ctx context.Context, st *store.Store, cfg config.Config, log *slog.Logger) error {
	user, err := st.GetUserByUsername(ctx, cfg.AdminUser)
	if err == nil {
		if !user.Admin {
			if err := st.SetAdmin(ctx, user.ID, true); err != nil {
				return err
			}
		}
		return nil
	}
	password := cfg.AdminPassword
	generated := false
	if password == "" {
		token, _, err := auth.NewOpaqueToken("")
		if err != nil {
			return err
		}
		password = token[:20]
		generated = true
	}
	if len(password) < 8 {
		return errors.New("BOOND_ADMIN_PASSWORD must be at least 8 characters")
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	user, err = st.CreateUser(ctx, cfg.AdminUser, cfg.AdminEmail, cfg.AdminUser, hash, cfg.UserQuotaBytes)
	if err != nil {
		return fmt.Errorf("create admin user: %w", err)
	}
	if err := st.SetEmailConfirmed(ctx, user.ID); err != nil {
		return err
	}
	if err := st.SetAdmin(ctx, user.ID, true); err != nil {
		return err
	}
	if generated {
		log.Warn("created default admin user; set BOOND_ADMIN_PASSWORD or change it in /admin", "username", cfg.AdminUser, "password", password)
	} else {
		log.Info("created default admin user", "username", cfg.AdminUser)
	}
	return nil
}

func purgeLoop(ctx context.Context, st *store.Store, log *slog.Logger, storagePath string) {
	sweep := func() {
		ids, err := st.PurgeDeletedUsers(ctx, time.Now().UTC().Add(-24*time.Hour))
		if err != nil {
			log.Error("account purge", "error", err)
			return
		}
		for _, id := range ids {
			// Remove per-user media that the database cannot reference anymore.
			for _, prefix := range []string{"avatars", "files", "cache"} {
				_ = os.RemoveAll(filepath.Join(storagePath, prefix, strconv.FormatInt(id, 10)))
			}
			log.Info("purged deleted account", "user_id", id)
		}
	}
	sweep()
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			sweep()
		}
	}
}

func reminderLoop(ctx context.Context, st *store.Store, log *slog.Logger) {
	sweep := func() {
		due, err := st.RunReminderSweep(ctx, 100)
		if err != nil {
			log.Error("reminder sweep", "error", err)
			return
		}
		for _, r := range due {
			// FCM/SMTP delivery is pluggable. With neither configured, mark the
			// reminder delivered and log it instead of retrying forever.
			log.Info("reminder due", "raindrop_id", r.ID, "user_id", r.UserID, "title", r.Title, "link", r.Link)
		}
	}
	sweep()
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			sweep()
		}
	}
}

func serve(cfg config.Config, st *store.Store, log *slog.Logger) error {
	api := httpapi.New(cfg, st, log)
	workerCtx, stopWorkers := context.WithCancel(context.Background())
	defer stopWorkers()
	api.StartBackgroundWorkers(workerCtx)
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           api.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      120 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		log.Info("boond listening", "addr", cfg.Addr, "public_url", cfg.PublicURL.String())
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	select {
	case err := <-errCh:
		return err
	case <-sig:
		log.Info("shutting down")
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		return srv.Shutdown(ctx)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
