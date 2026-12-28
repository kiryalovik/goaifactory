package main

import (
	"errors"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/kiryalovik/goaifactory/internal/controller"
	"github.com/kiryalovik/goaifactory/internal/middleware"
	"github.com/kiryalovik/goaifactory/internal/repository"
	"github.com/kiryalovik/goaifactory/internal/route"
	"github.com/kiryalovik/goaifactory/internal/service"
)

const defaultStaticDir = "web/dist"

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
	staticDir := strings.TrimSpace(os.Getenv("STATIC_DIR"))
	if staticDir == "" {
		staticDir = defaultStaticDir
	}

	repo := repository.NewInMemorySimulationRepository(logger)
	gameService := service.NewGameService(repo, logger)
	hub := controller.NewHub(logger)
	originChecker := middleware.NewOriginChecker(allowedOrigins, logger)
	wsController := controller.NewWebSocketController(gameService, hub, originChecker.Check, logger)

	mux := http.NewServeMux()
	route.Register(mux, wsController)

	servedStatic := registerStaticRoutes(mux, staticDir, logger)

	logger.Info("[server] starting",
		"addr", addr,
		"log_level", logLevelName,
		"static_dir", servedStatic,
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

func registerStaticRoutes(mux *http.ServeMux, staticDir string, logger *slog.Logger) string {
	absDir, err := filepath.Abs(staticDir)
	if err != nil {
		logger.Warn("[server] static directory path invalid, static serving disabled",
			"static_dir", staticDir,
			"error", err,
		)
		return ""
	}

	info, err := os.Stat(absDir)
	if err != nil || !info.IsDir() {
		logger.Info("[server] static directory not found, static serving disabled", "static_dir", absDir)
		return ""
	}

	indexPath := filepath.Join(absDir, "index.html")
	fileServer := http.FileServer(http.Dir(absDir))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ws" {
			http.NotFound(w, r)
			return
		}
		if _, err := os.Stat(filepath.Join(absDir, filepath.Clean(r.URL.Path))); err != nil {
			http.ServeFile(w, r, indexPath)
			return
		}
		fileServer.ServeHTTP(w, r)
	})

	logger.Debug("[server] static routes registered", "static_dir", absDir)
	return absDir
}
