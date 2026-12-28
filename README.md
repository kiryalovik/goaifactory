# Game of Life Simulator

> Real-time cellular automaton with a Go WebSocket backend and a React console renderer.

A browser-based Game of Life simulator where the Go backend owns all simulation state and computation, and the React + Vite frontend renders full-grid frames on an HTML canvas. Each WebSocket connection gets its own in-memory simulation — no database, no REST API.

## Quick Start

```bash
# Backend (serves /ws and, when present, built frontend assets)
go run ./cmd/server

# Frontend development (in a second terminal)
cd web
npm install
npm run dev   # http://localhost:5173, proxies /ws to localhost:8080
```

Production-style run (the built React app is embedded into the Go binary):

```bash
cd web && npm run build
cd .. && go run ./cmd/server   # http://localhost:8080
```

Configure the server port with `PORT` (default `8080`), e.g. `PORT=9090 go run ./cmd/server` or `PORT=9090 make run`.

## Key Features

- **Backend-computed cellular automaton** — rule parsing, generation evolution, border wrapping, pattern stamping, and random fill all run in Go.
- **Full-grid snapshots over WebSocket** — every `step` or control command returns the complete grid state; no delta encoding.
- **6 rules and 6 preset patterns** — Conway's Life, HighLife, Day & Night, Seeds, Life without Death, Replicator; plus Glider, Gosper Glider Gun, Pulsar, LWSS, Pentadecathlon, R-pentomino, and random fill.
- **Console-style canvas UI** — phosphor-green canvas renderer with a control panel for run/pause, speed, rule, border, field size, pattern, and refill.
- **Client-paced playback** — the frontend timer requests `step` and waits for each response, so steps never overlap.
- **Per-connection state** — state lives in memory, is discarded on disconnect, and reconnects start fresh with defaults.

## Example

Connect to `ws://localhost:8080/ws` and receive the initial 60×60 random state (cells abbreviated):

```json
{"type":"state","rule":"B3/S23","border":"toroid","width":60,"height":60,"pattern":"random","generation":0,"cells":[0,1,0,...]}
```

Then send a command:

```json
{"type":"set_pattern","pattern":"glider"}
```

The server responds with a full state frame where the glider is centered and `generation` is reset to `0`.

## Quick Commands

| Command | Description |
|---------|-------------|
| `make install` | Install Go and frontend dependencies |
| `make dev` | Run Go backend and Vite dev server together |
| `make run` | Build frontend + backend (embedded React) and serve in foreground |
| `make start` | Build everything and run the server in the background |
| `make stop` | Stop processes started by `make run`, `make start`, or `make dev` |
| `make build` | Build `web/dist` and `bin/goaifactory` with embedded frontend |
| `make test` | Run backend (`go test -race`) and frontend (Vitest) tests |
| `make lint` | Run `go vet` and frontend TypeScript typecheck |
| `make clean` | Remove build artifacts |

Run `make help` for all available targets.

## Documentation

| Guide | Description |
|-------|-------------|
| [Getting Started](docs/getting-started.md) | Prerequisites, running backend/frontend, first steps |
| [Architecture](docs/architecture.md) | Layered backend and frontend structure, data flow |
| [Protocol](docs/protocol.md) | WebSocket messages, state frames, catalogs |
| [Controls](docs/controls.md) | Every control and its simulation semantics |
| [Configuration](docs/configuration.md) | Environment variables for backend and frontend |
| [Testing](docs/testing.md) | Backend/frontend test commands and coverage |

## License

No license file is present in this repository.
