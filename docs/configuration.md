[← Controls](controls.md) · [Back to README](../README.md) · [Testing →](testing.md)

# Configuration

## Backend Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, or `error`; unknown values fall back to `info`. Logs are structured JSON to stdout. |
| `ADDR` | `:8080` | Listen address; takes precedence over `PORT`. |
| `PORT` | `8080` | Listen port when `ADDR` is unset (server listens on `:<PORT>`). |
| `STATIC_DIR` | `web/dist` | Directory served for static frontend assets and SPA fallback. If missing, static serving is disabled and only `/ws` is available. |
| `ALLOWED_ORIGINS` | empty | Comma-separated extra origins allowed for WebSocket upgrades (e.g. `https://app.example.com,http://localhost:5173`). |

### Origin Validation

WebSocket upgrades are checked by `internal/middleware/origin.go`:

- Requests without an `Origin` header (non-browser clients) are allowed.
- Same-host origins (matching the request `Host`) are allowed.
- Local development origins (`localhost`, `127.0.0.1`, `::1`) are allowed when the request host is also local.
- Explicit entries in `ALLOWED_ORIGINS` are allowed.
- All other origins are rejected with HTTP `403`.

## Frontend Environment Variables

Vite exposes only variables prefixed with `VITE_` to the browser. Set them in your shell or in `web/.env.local`.

| Variable | Default | Description |
|----------|---------|-------------|
| `VITE_WS_URL` | `${ws|wss}://<current host>/ws` | Overrides the WebSocket endpoint URL. Protocol follows the page (`wss:` on HTTPS). |
| `VITE_LOG_LEVEL` | `debug` in dev, `info` in production | `debug`, `info`, `warn`, `error`, or `silent`. Unknown values use the default. |

## Development Proxy

`web/vite.config.ts` proxies `/ws` from the Vite dev server (`http://localhost:5173`) to `ws://localhost:8080` with WebSocket support. If your backend listens elsewhere, either set `PORT` differently and update the proxy target in `vite.config.ts`, or point the frontend directly at the backend with `VITE_WS_URL=ws://localhost:<port>/ws`.

## Examples

```bash
# Backend on a custom port with debug logging and extra allowed origin
ADDR=:9090 LOG_LEVEL=debug ALLOWED_ORIGINS=https://app.example.com go run ./cmd/server

# Frontend dev server connecting to a backend on port 9090
cd web
VITE_WS_URL=ws://localhost:9090/ws npm run dev
```

## AI Factory Configuration

`.ai-factory/config.yaml` configures AI Factory tooling (paths, workflow, git, rules) and is not read by the application at runtime.

## See Also

- [Getting Started](getting-started.md) — run commands using these settings
- [Protocol](protocol.md) — WebSocket endpoint and messages
- [Architecture](architecture.md) — origin middleware and server composition root
