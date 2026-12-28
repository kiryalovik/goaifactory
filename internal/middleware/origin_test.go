package middleware

import (
	"io"
	"log/slog"
	"net/http/httptest"
	"testing"
)

func originTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelError}))
}

func TestOriginChecker(t *testing.T) {
	checker := NewOriginChecker([]string{"https://allowed.example"}, originTestLogger())

	tests := []struct {
		name   string
		host   string
		origin string
		want   bool
	}{
		{name: "no origin header", host: "example.com", origin: "", want: true},
		{name: "same host", host: "example.com:8080", origin: "http://example.com:8080", want: true},
		{name: "allowlisted", host: "example.com:8080", origin: "https://allowed.example", want: true},
		{name: "disallowed", host: "example.com:8080", origin: "http://evil.example", want: false},
		{name: "local dev different port", host: "localhost:8080", origin: "http://localhost:5173", want: true},
		{name: "malformed", host: "localhost:8080", origin: "://bad", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "http://"+tc.host+"/ws", nil)
			req.Host = tc.host
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			if got := checker.Check(req); got != tc.want {
				t.Errorf("Check(host=%s origin=%s) = %v, want %v", tc.host, tc.origin, got, tc.want)
			}
		})
	}
}
