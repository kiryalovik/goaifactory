package main

import (
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path"
	"strings"
	"time"

	"github.com/kiryalovik/goaifactory/internal/controller"
	"github.com/kiryalovik/goaifactory/internal/middleware"
	"github.com/kiryalovik/goaifactory/internal/repository"
	"github.com/kiryalovik/goaifactory/internal/route"
	"github.com/kiryalovik/goaifactory/internal/service"
	"github.com/kiryalovik/goaifactory/web"
)

func main() {
	logLevelName := strings.ToLower(strings.TrimSpace(os.Getenv("LOG_LEVEL")))
	if logLevelName == "" {
		logLevelName = "info"
	}
	logLevel := parseLogLevel(logLevelName)

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel}))
	slog.SetDefault(logger)

	logger.Info("[server] initialized", "log_level", logLevelName)

	addr := resolveAddr()
	allowedOrigins := parseAllowedOrigins(os.Getenv("ALLOWED_ORIGINS"))

	repo := repository.NewInMemorySimulationRepository(logger)
	gameService := service.NewGameService(repo, logger)
	hub := controller.NewHub(logger)
	originChecker := middleware.NewOriginChecker(allowedOrigins, logger)
	wsController := controller.NewWebSocketController(gameService, hub, originChecker.Check, logger)

	mux := http.NewServeMux()
	route.Register(mux, wsController)

	embeddedFrontend := registerStaticRoutes(mux, web.DistFS(), logger)

	logger.Info("[server] starting",
		"addr", addr,
		"log_level", logLevelName,
		"embedded_frontend", embeddedFrontend,
		"allowed_origins", allowedOrigins,
	)

	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("[server] failed to listen", "addr", addr, "error", err)
		os.Exit(1)
	}
}

// resolveAddr resolves the listen address from ADDR, then PORT, defaulting to :8080.
func resolveAddr() string {
	if addr := strings.TrimSpace(os.Getenv("ADDR")); addr != "" {
		return addr
	}
	if port := strings.TrimSpace(os.Getenv("PORT")); port != "" {
		return ":" + port
	}
	return ":8080"
}

func parseLogLevel(name string) slog.Level {
	switch name {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func parseAllowedOrigins(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	origins := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			origins = append(origins, trimmed)
		}
	}
	return origins
}

// registerStaticRoutes serves the embedded frontend assets with an index.html
// fallback for client-side routes. It returns false when no index is embedded.
func registerStaticRoutes(mux *http.ServeMux, assets fs.FS, logger *slog.Logger) bool {
	indexHTML, err := fs.ReadFile(assets, "index.html")
	if err != nil {
		logger.Warn("[server] embedded frontend assets not built; static serving disabled",
			"error", err,
			"hint", "run 'make build-web' before building the Go binary",
		)
		return false
	}

	fileServer := http.FileServer(http.FS(assets))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ws" {
			http.NotFound(w, r)
			return
		}

		assetPath := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if assetPath != "" {
			if info, statErr := fs.Stat(assets, assetPath); statErr == nil && !info.IsDir() {
				fileServer.ServeHTTP(w, r)
				return
			}
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		if _, writeErr := w.Write(indexHTML); writeErr != nil {
			logger.Error("[server] failed to write embedded index", "error", writeErr)
		}
	})

	logger.Debug("[server] embedded static routes registered", "assets_root", "web/dist")
	return true
}
