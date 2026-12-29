// Command saffron serves Saffron. "serve" runs it, "healthcheck" asks a running one whether it is up
// (a distroless image has no curl), "snapshot" copies the database before an update and "doctor"
// checks the install.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/AutumnsGrove/saffron/internal/config"
	"github.com/AutumnsGrove/saffron/internal/server"
	"github.com/AutumnsGrove/saffron/internal/store"
	"github.com/AutumnsGrove/saffron/internal/update"
	"github.com/AutumnsGrove/saffron/internal/version"
	"github.com/AutumnsGrove/saffron/internal/webui"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:], os.Getenv, os.Stdout)
	stop()
	if err != nil {
		slog.Error("saffron", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, getenv func(string) string, out io.Writer) error {
	cfg, err := config.From(getenv)
	if err != nil {
		return err
	}
	cmd := "serve"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "serve":
		return serve(ctx, cfg)
	case "healthcheck":
		return healthcheck(ctx, cfg.Addr)
	case "snapshot":
		return snapshot(ctx, cfg)
	case "doctor":
		return doctor(ctx, cfg, time.Now(), out)
	default:
		return fmt.Errorf("unknown command %q: use serve, healthcheck, snapshot or doctor", cmd)
	}
}

func serve(ctx context.Context, cfg config.Config) error {
	db, err := store.Open(ctx, cfg.DatabasePath())
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	web, err := webui.FS()
	if err != nil {
		return fmt.Errorf("open embedded app: %w", err)
	}
	srv := &http.Server{
		Addr: cfg.Addr,
		Handler: server.New(server.Config{
			AllowedHosts: cfg.AllowedHosts,
			FrameOrigins: cfg.FrameOrigins,
			Version:      version.Version,
			Web:          web,
			Update:       update.Dir(cfg.UpdateDir),
			Store:        db,
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	slog.Info("listening", "addr", cfg.Addr, "version", version.Version)

	select {
	case err := <-failed:
		return fmt.Errorf("listen: %w", err)
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("shut down: %w", err)
	}
	return nil
}

func healthcheck(ctx context.Context, addr string) error {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("read address: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+net.JoinHostPort("127.0.0.1", port)+"/healthz", nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("probe: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("probe: status %d", res.StatusCode)
	}
	return nil
}

func snapshot(ctx context.Context, cfg config.Config) error {
	db, err := store.Open(ctx, cfg.DatabasePath())
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	return db.Snapshot(ctx, filepath.Join(cfg.DataDir, "backups", "pre-update.db"))
}

// doctor prints one line per check and fails if any did. It never prints a value from .env.
func doctor(ctx context.Context, cfg config.Config, now time.Time, out io.Writer) error {
	failed := 0
	report := func(name string, err error) {
		if err != nil {
			failed++
			_, _ = fmt.Fprintf(out, "FAIL %s: %v\n", name, err)
			return
		}
		_, _ = fmt.Fprintf(out, "ok   %s\n", name)
	}
	report("listens on loopback", nil) // config.From refused anything else already
	db, err := store.Open(ctx, cfg.DatabasePath())
	report("data directory and database", err)
	if err == nil {
		_ = db.Close()
		info, statErr := os.Stat(cfg.DatabasePath())
		if statErr == nil && info.Mode().Perm()&0o077 != 0 {
			statErr = fmt.Errorf("mode is %o, run chmod 600", info.Mode().Perm())
		}
		report("database is private", statErr)
	}
	report("update watcher", update.Dir(cfg.UpdateDir).Alive(now))
	if failed > 0 {
		return fmt.Errorf("%d check(s) failed", failed)
	}
	return nil
}
