package cli

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"

	"github.com/lalvins/ai-base-go-project/internal/application/readiness"
	"github.com/lalvins/ai-base-go-project/internal/domain/system"
	"github.com/lalvins/ai-base-go-project/internal/infrastructure/config"
	"github.com/lalvins/ai-base-go-project/internal/infrastructure/httpapi"
	"github.com/lalvins/ai-base-go-project/internal/infrastructure/logger"
)

// shutdownTimeout bounds the graceful drain of in-flight requests.
const shutdownTimeout = 10 * time.Second

func newServeCmd(version string) *cobra.Command {
	return &cobra.Command{
		Use:          "serve",
		Short:        "Run the HTTP service",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runServe(cmd.Context(), version)
		},
	}
}

func runServe(ctx context.Context, version string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	log, err := logger.New(cfg.Log.Level)
	if err != nil {
		return fmt.Errorf("build logger: %w", err)
	}

	sys, err := system.New("base-go-project", version)
	if err != nil {
		return fmt.Errorf("build system entity: %w", err)
	}

	svc := readiness.NewService(sys)
	engine := httpapi.NewEngine(svc, gin.ReleaseMode)
	srv := httpapi.NewServer(cfg.HTTP.Host, cfg.HTTP.Port, engine)

	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Info("service started", slog.String("addr", srv.Addr))

	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("http server: %w", err)
		}
		return nil
	case <-ctx.Done():
		log.Warn("shutdown signal received")
	}

	// The notified context is already canceled at this point; WithoutCancel
	// keeps its values while letting Shutdown run to completion.
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	return nil
}
