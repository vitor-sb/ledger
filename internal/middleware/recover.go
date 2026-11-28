package middleware

import (
	"io"
	"log/slog"
	"net/http"
)

// RecoverFromPanics turns a panic inside a handler into a 500 instead of crashing the process.
func RecoverFromPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				slog.Error("panic", "value", recovered, "path", r.URL.Path)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = io.WriteString(w, `{"error":"internal error"}`+"\n")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
