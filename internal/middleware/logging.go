package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

type statusRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (rec *statusRecorder) WriteHeader(code int) {
	rec.statusCode = code
	rec.ResponseWriter.WriteHeader(code)
}

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		recorder := &statusRecorder{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		start := time.Now()
		defer func() {
			slog.Info(fmt.Sprintf("%s %s", r.Method, r.URL.Path),
				"duration", time.Since(start).String(),
				"status_code", recorder.statusCode,
			)
		}()

		next.ServeHTTP(recorder, r)
	})
}
