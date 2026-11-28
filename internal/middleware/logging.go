package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		defer func() {
			slog.Info(fmt.Sprintf("%s %s", r.Method, r.URL.Path),
				"duration", time.Since(start).String(),
			)
		}()

		next.ServeHTTP(w, r)
	})
}
