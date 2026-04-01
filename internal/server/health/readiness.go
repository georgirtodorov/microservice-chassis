package health

import (
	"net/http"
)

func (c *Checker) Readiness() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.logger.Info("readiness check", "status", "ok")
		w.WriteHeader(http.StatusOK)
	})
}
