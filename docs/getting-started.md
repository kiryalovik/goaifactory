[Back to README](../README.md) · [Architecture →](architecture.md)

# Getting Started

## Prerequisites

- **Go** 1.25+ (module targets `go 1.25.6`)
- **Node.js** 20+ and **npm** (frontend uses Vite 8, React 19, TypeScript)

## Run the Backend

From the repository root:

```bash
go run ./cmd/server
```

The server listens on `:8080` by default and exposes the WebSocket endpoint at `/ws`. If `web/dist` exists, the Go server also serves the built frontend from `/`.

Optional environment variables (see [Configuration](configuration.md)):

```bash
PORT=9090 LOG_LEVEL=debug go run ./cmd/server
```

## Run the Frontend (Development)

In a second terminal:

```bash
cd web
npm install
npm run dev
```

Open `http://localhost:5173`. Vite proxies `/ws` to `ws://localhost:8080`, so the frontend connects to your running Go backend. Override the WebSocket target with `VITE_WS_URL` if needed.

## Build and Serve the Frontend from Go

```bash
cd web
npm run build
cd ..
go run ./cmd/server
```

Now open `http://localhost:8080`. The Go server serves `web/dist/index.html`, hashed assets from `/assets`, and the WebSocket endpoint at `/ws`.

## Verify It Works

- The page shows `GAME OF LIFE — CONSOLE`, a canvas field, and a control panel.
- Status reads `PAUSED` and the header shows `GEN 0`, `RULE Conway's Life`, `BORDER toroid`, `SIZE 60×60`.
- Click **▶ Run** to step generations at the selected speed; click **❚❚ Pause** to stop while preserving the grid and generation counter.
- Select **Glider** under Pattern: the simulation pauses, the field is replaced with a centered glider, and `GEN` resets to `0`.

Automated checks:

```bash
go test ./...
cd web && npm test
```

## Next Steps

- Learn the controls and their exact semantics in [Controls](controls.md).
- Inspect message shapes in [Protocol](protocol.md).
- Understand the code layout in [Architecture](architecture.md).

## See Also

- [Architecture](architecture.md) — backend layers and frontend structure
- [Controls](controls.md) — playback and configuration controls
- [Configuration](configuration.md) — ports, logging, static serving, origins
