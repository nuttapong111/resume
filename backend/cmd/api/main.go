// Command api wires the layers together and starts the server.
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

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/nuttapong111/resume/backend/internal/adapter/httpapi"
	"github.com/nuttapong111/resume/backend/internal/adapter/postgres"
	"github.com/nuttapong111/resume/backend/internal/adapter/security"
	"github.com/nuttapong111/resume/backend/internal/config"
	"github.com/nuttapong111/resume/backend/internal/usecase"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("stopped", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	tokens := security.Tokens{}
	if err := connect(ctx, log, pool); err != nil {
		return err
	}
	if err := postgres.Migrate(ctx, pool, tokens.NewID); err != nil {
		return err
	}

	images := postgres.Images{Pool: pool}
	auth, err := usecase.NewAuth(postgres.Accounts{Pool: pool}, security.Bcrypt{}, tokens, cfg.SetupCode, time.Now)
	if err != nil {
		return err
	}
	api := &httpapi.Server{
		Projects:     usecase.NewProjects(postgres.Projects{Pool: pool}, images, tokens),
		Images:       usecase.NewImages(images, security.Images{}, tokens),
		Auth:         auth,
		Ping:         pool.Ping,
		SecureCookie: cfg.SecureCookie,
		Log:          log,
	}
	srv := &http.Server{Addr: ":" + cfg.Port, Handler: api.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 2 * time.Minute}

	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	log.Info("listening", "port", cfg.Port)
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	bye, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(bye); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// connect waits for a database that starts at the same time as this server.
func connect(ctx context.Context, log *slog.Logger, pool *pgxpool.Pool) error {
	var err error
	for try := 1; try <= 15; try++ {
		if err = pool.Ping(ctx); err == nil {
			return nil
		}
		log.Warn("database not ready", "try", try, "error", err)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
	return err
}
