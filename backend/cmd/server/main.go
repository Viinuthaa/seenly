package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Viinuthaa/seenly/backend/internal/auth"
	"github.com/Viinuthaa/seenly/backend/internal/config"
	"github.com/Viinuthaa/seenly/backend/internal/db"
	"github.com/Viinuthaa/seenly/backend/internal/httpapi"
	"github.com/Viinuthaa/seenly/backend/internal/retention"
	"github.com/Viinuthaa/seenly/backend/internal/store"
	"github.com/Viinuthaa/seenly/backend/internal/tracking"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	conn, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer conn.Close()

	if err := db.Migrate(ctx, conn, cfg.MigrationsDir); err != nil {
		return err
	}

	appStore := store.New(conn)
	recorder := tracking.NewRecorder(appStore, cfg.RecorderWorkers, cfg.RecorderBuffer)

	go retention.New(appStore, cfg.RetentionDays, time.Hour).Run(ctx)
	go recorder.LogDrops(ctx, 30*time.Second)

	sessions := auth.NewSessions(cfg.SessionSecret, time.Duration(cfg.SessionTTLHours)*time.Hour)

	srv := &http.Server{
		Addr: ":" + cfg.Port,
		Handler: httpapi.New(httpapi.Deps{
			Pinger:   conn,
			Recorder: recorder,
			Sessions: sessions,
			Verifier: auth.NewGoogleVerifier(cfg.GoogleClientID, cfg.GoogleJWKSURL),
			Users:    appStore,
			Emails:   appStore,

			Pepper:        cfg.TokenPepper,
			IPSalt:        cfg.IPSalt,
			PublicBaseURL: cfg.PublicBaseURL,
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errc := make(chan error, 1)
	go func() {
		slog.Info("listening", "addr", srv.Addr)
		errc <- srv.ListenAndServe()
	}()

	select {
	case err := <-errc:
		recorder.Close()
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err = srv.Shutdown(shutdownCtx)
	recorder.Close()
	return err
}
