package main

import (
	"context"
	"errors"
	"log/slog"
	"os/signal"
	"syscall"
	"time"

	"github.com/georgirtodorov/microservice-chassis/internal/config"
	"github.com/georgirtodorov/microservice-chassis/internal/logging"
	"github.com/georgirtodorov/microservice-chassis/internal/middleware"
	"github.com/georgirtodorov/microservice-chassis/internal/server"
)

func main() {
	cfg := config.Load()

	logger := logging.InitLogger(cfg.Log)
	logger.Info("starting service", "host", cfg.Server.Host, "port", cfg.Server.Port)

	middlewares := middleware.Chain(
		middleware.Recover,
		middleware.RequestID,
		middleware.Logger,
	)

	srv := server.New(cfg.Server, middlewares)

	registerRoutes(srv)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := srv.Start(ctx); err != nil && !errors.Is(err, context.Canceled) {
			logger.Error("server error", slog.String("error", err.Error()))
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.Server.ShutdownTimeout)*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown error", slog.String("error", err.Error()))
	}

	logger.Info("service stopped")
}
