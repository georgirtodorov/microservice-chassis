package health

import (
	"net/http"
)

func (c *Checker) Liveness() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.logger.Info("liveness check", "status", "ok")
		w.WriteHeader(http.StatusOK)
	})
}
