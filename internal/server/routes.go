package server

import (
	"log/slog"
	"net/http"

	"github.com/georgirtodorov/microservice-chassis/internal/server/health"
)

type ServiceRoutes struct {
	Hello func(logger *slog.Logger) http.Handler
}

func (s *Server) RegisterRoutes(svc ServiceRoutes) {
	hc := health.NewChecker(s.logger)
	serviceLogger := s.logger.With("subsystem", "service")

	s.SetRoute("/health", hc.Liveness())
	s.SetRoute("/ready", hc.Readiness())

	if svc.Hello != nil {
		s.SetRoute("/api/v1/hello", svc.Hello(serviceLogger))
	}
}
