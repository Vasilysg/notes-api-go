package middleware

import (
	"log/slog"
	"net/http"
)

func Logging(next http.Handler) http.Handler { 
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		slog.Info("request started", "method", req.Method)
		next.ServeHTTP(w, req)
		slog.Info("request ended", "method", req.Method)
	})
}
