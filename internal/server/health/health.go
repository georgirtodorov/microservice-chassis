package health

import (
	"log/slog"
)

type Checker struct {
	logger *slog.Logger
}

func NewChecker(logger *slog.Logger) *Checker {
	return &Checker{
		logger: logger.With("subsystem", "health"),
	}
}
