package middleware

import (
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
)

// OriginChecker validates WebSocket upgrade Origin headers.
type OriginChecker struct {
	allowed map[string]struct{}
	logger  *slog.Logger
}

// NewOriginChecker builds an origin checker from explicit allowed origins.
func NewOriginChecker(allowedOrigins []string, logger *slog.Logger) *OriginChecker {
	if logger == nil {
		logger = slog.Default()
	}

	allowed := make(map[string]struct{}, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		normalized := normalizeOrigin(origin)
		if normalized != "" {
			allowed[normalized] = struct{}{}
		}
	}
	return &OriginChecker{
		allowed: allowed,
		logger:  logger,
	}
}

// Check returns true when the request Origin is same-host, local development,
// or explicitly allowed. Requests without an Origin header (non-browser
// clients) are permitted.
func (c *OriginChecker) Check(r *http.Request) bool {
	originHeader := strings.TrimSpace(r.Header.Get("Origin"))
	if originHeader == "" {
		c.logger.Debug("[middleware] origin check allowed without Origin header", "remote_addr", r.RemoteAddr)
		return true
	}

	parsed, err := url.Parse(originHeader)
	if err != nil || parsed.Host == "" {
		c.logger.Warn("[middleware] origin check rejected malformed origin", "origin", originHeader, "remote_addr", r.RemoteAddr)
		return false
	}

	normalized := normalizeOrigin(originHeader)
	if _, ok := c.allowed[normalized]; ok {
		c.logger.Debug("[middleware] origin check allowed by allowlist", "origin", originHeader)
		return true
	}

	if strings.EqualFold(parsed.Host, r.Host) {
		c.logger.Debug("[middleware] origin check allowed same host", "origin", originHeader, "host", r.Host)
		return true
	}

	if isLocalHost(parsed.Hostname()) && isLocalHost(hostnameWithoutPort(r.Host)) {
		c.logger.Debug("[middleware] origin check allowed local development origin", "origin", originHeader, "host", r.Host)
		return true
	}

	c.logger.Warn("[middleware] origin check rejected", "origin", originHeader, "host", r.Host, "remote_addr", r.RemoteAddr)
	return false
}

func normalizeOrigin(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return strings.ToLower(strings.TrimRight(trimmed, "/"))
	}
	return strings.ToLower(parsed.Scheme + "://" + parsed.Host)
}

func hostnameWithoutPort(host string) string {
	if parsedHost, _, err := net.SplitHostPort(host); err == nil {
		return parsedHost
	}
	return strings.Trim(host, "[]")
}

func isLocalHost(host string) bool {
	switch strings.ToLower(host) {
	case "localhost", "127.0.0.1", "::1", "[::1]":
		return true
	default:
		return false
	}
}
