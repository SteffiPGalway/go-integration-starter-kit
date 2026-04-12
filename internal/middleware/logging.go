package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/SteffiPGalway/go-integration-starter-kit/internal/logging"
	"github.com/google/uuid"
)

func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		requestID := uuid.New().String()

		// Request start log
		logging.Log(map[string]interface{}{
			"event":      "request_started",
			"request_id": requestID,
			"method":     r.Method,
			"path":       r.URL.Path,
		})

		// Request-ID in Context speichern (optional für später)
		ctx := r.Context()
		ctx = contextWithRequestID(ctx, requestID)

		r = r.WithContext(ctx)

		// nächsten Handler aufrufen
		next.ServeHTTP(w, r)

		// Request end log
		logging.Log(map[string]interface{}{
			"level":      "info",
			"event":      "request_finished",
			"request_id": requestID,
			"duration":   time.Since(start).String(),
		})
	})
}

type contextKey string

const requestIDKey contextKey = "request_id"

func contextWithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey, requestID)
}

func GetRequestID(r *http.Request) string {
	if id, ok := r.Context().Value(requestIDKey).(string); ok {
		return id
	}
	return "unknown"
}
