package main

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelError}))
}

func TestResolveAddr(t *testing.T) {
	tests := []struct {
		name string
		addr string
		port string
		want string
	}{
		{name: "defaults", addr: "", port: "", want: ":8080"},
		{name: "port only", addr: "", port: "9090", want: ":9090"},
		{name: "port trims whitespace", addr: "", port: " 7000 ", want: ":7000"},
		{name: "addr takes precedence", addr: "127.0.0.1:7100", port: "9090", want: "127.0.0.1:7100"},
		{name: "blank addr falls back to port", addr: "  ", port: "7101", want: ":7101"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ADDR", tc.addr)
			t.Setenv("PORT", tc.port)
			if got := resolveAddr(); got != tc.want {
				t.Errorf("resolveAddr() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRegisterStaticRoutesServesEmbeddedAssets(t *testing.T) {
	assets := fstest.MapFS{
		"index.html":    &fstest.MapFile{Data: []byte("<html>app</html>")},
		"assets/app.js": &fstest.MapFile{Data: []byte("console.log('app')")},
	}
	mux := http.NewServeMux()
	if !registerStaticRoutes(mux, assets, testLogger()) {
		t.Fatal("registerStaticRoutes returned false, want true")
	}

	tests := []struct {
		name     string
		path     string
		wantCode int
		wantBody string
	}{
		{name: "root index", path: "/", wantCode: http.StatusOK, wantBody: "<html>app</html>"},
		{name: "static asset", path: "/assets/app.js", wantCode: http.StatusOK, wantBody: "console.log('app')"},
		{name: "spa fallback", path: "/some/client/route", wantCode: http.StatusOK, wantBody: "<html>app</html>"},
		{name: "ws path not served as asset", path: "/ws", wantCode: http.StatusNotFound},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			mux.ServeHTTP(rec, req)
			if rec.Code != tc.wantCode {
				t.Errorf("status = %d, want %d (body %q)", rec.Code, tc.wantCode, rec.Body.String())
			}
			if tc.wantBody != "" && rec.Body.String() != tc.wantBody {
				t.Errorf("body = %q, want %q", rec.Body.String(), tc.wantBody)
			}
		})
	}
}

func TestRegisterStaticRoutesWithoutIndex(t *testing.T) {
	assets := fstest.MapFS{
		"assets/app.js": &fstest.MapFile{Data: []byte("console.log('app')")},
	}
	mux := http.NewServeMux()
	if registerStaticRoutes(mux, assets, testLogger()) {
		t.Fatal("registerStaticRoutes returned true without index.html")
	}

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404 when no routes are registered", rec.Code)
	}
}
