package logging

import (
	"context"
	"log/slog"
	"os"

	"github.com/georgirtodorov/microservice-chassis/internal/config"
)

var defaultLogger *slog.Logger

type LogConfig struct {
	Level  string
	Format string
}

func InitLogger(cfg config.LogConfig) *slog.Logger {
	var level slog.Level
	switch cfg.Level {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		level = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{
		Level: level,
	}

	var handler slog.Handler
	if cfg.Format == "text" {
		handler = slog.NewTextHandler(os.Stdout, opts)
	} else {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	}

	logger := slog.New(handler)
	logger = logger.With("service", "microservice-chassis")

	defaultLogger = logger
	slog.SetDefault(logger)

	return logger
}

func Default() *slog.Logger {
	if defaultLogger == nil {
		defaultLogger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		}))
	}
	return defaultLogger
}

func FromContext(ctx context.Context) *slog.Logger {
	if logger, ok := ctx.Value(keyLogger{}).(*slog.Logger); ok {
		return logger
	}
	return Default()
}

func WithContext(ctx context.Context, logger *slog.Logger) context.Context {
	return context.WithValue(ctx, keyLogger{}, logger)
}

type keyLogger struct{}
