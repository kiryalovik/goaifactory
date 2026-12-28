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

The Go server embeds `web/dist` at compile time using `go:embed`, so the compiled binary serves the React app from memory with no static directory needed at runtime. Build the frontend before building the Go binary (or let `make build` / `make run` do both):

```bash
cd web
npm run build
cd ..
go run ./cmd/server
```

Now open `http://localhost:8080`. The Go binary serves the embedded `index.html`, hashed assets from `/assets`, and the WebSocket endpoint at `/ws`.

Set the listen port with `PORT` (default `8080`):

```bash
PORT=9090 go run ./cmd/server
# or
PORT=9090 make run
```

## Make Shortcuts

| Command | What it does |
|---------|--------------|
| `make install` | Download Go modules and install frontend dependencies |
| `make dev` | Run the Go backend and Vite dev server together (`Ctrl-C` stops both) |
| `make run` | Build `web/dist` + embed it into `bin/goaifactory`, then serve in foreground |
| `make start` | Build everything and start the server in the background (logs: `.run/server.log`) |
| `make stop` | Stop processes started by `make run`, `make start`, or `make dev` |
| `make build` | Build frontend assets and Go binary with embedded frontend |
| `make test` | Run Go tests (with `-race`) and frontend Vitest tests |
| `make lint` | Run `go vet` and TypeScript typecheck |
| `make clean` | Remove `bin/`, `web/dist/`, and coverage reports |

Run `make help` to list every target. Override settings inline when needed, for example `PORT=9090 make run` or `make dev-backend` / `make dev-frontend` separately.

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
