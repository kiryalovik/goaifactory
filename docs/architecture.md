[← Getting Started](getting-started.md) · [Back to README](../README.md) · [Protocol →](protocol.md)

# Architecture

The project is a Go WebSocket backend using Layered Architecture and a React + Vite single-page frontend. There is no REST API and no database.

## Backend Layers

```text
route ──> controller ──> service ──> repository ──> in-memory store
```

| Layer | Path | Responsibility |
|-------|------|----------------|
| Composition root | `cmd/server/main.go` | Reads env config, constructs repository → service → hub → controller → routes, serves `/ws` and embedded frontend assets |
| Embedded assets | `web/embed.go` | Embeds built `web/dist` via `go:embed`; `main` serves the assets from memory with SPA fallback |
| Route | `internal/route/routes.go` | Registers the `/ws` endpoint |
| Controller | `internal/controller/websocket_controller.go` | Upgrades connection, reads/decodes/validates JSON, dispatches one service call, sends `state`/`error` frames |
| Hub | `internal/controller/hub.go` | Registers connections, serializes per-connection writes through a buffered channel + writer goroutine, supports send/broadcast |
| Middleware | `internal/middleware/origin.go` | Validates WebSocket `Origin` (same-host, localhost dev, allowlist, or no Origin header) |
| Service | `internal/service/game_service.go` | Orchestrates per-connection simulation operations and control semantics |
| Engine | `internal/service/rules.go`, `evolution.go`, `patterns.go` | Rule parsing/catalog, generation evolution with toroid/death borders, pattern catalog and centered stamping, random fill |
| Repository | `internal/repository/simulation_repository.go` | Mutex-guarded map keyed by connection ID; copy-on-read/copy-on-write; delete on disconnect |
| Model | `internal/model/game.go`, `message.go` | Domain entities (`Grid`, `Cell`, `Border`, `Rule`, `Pattern`, `Simulation`) and protocol DTOs with validation |

Dependency rules:

- `route → controller → service → repository`; lower layers never import upper layers.
- Controllers never touch repository state directly.
- Services never import `net/http`, gorilla/websocket, controllers, or routes.
- Repository returns copies so callers cannot mutate stored state without locks.
- The hub is the only writer to gorilla/websocket connections; each connection has one writer goroutine.

## Frontend Structure

```text
web/
├── embed.go                  # go:embed wrapper for built web/dist assets
└── src/
    ├── main.tsx              # React entry point, logs [app] mounted
    ├── App.tsx               # Console layout, header stats, control wiring
    ├── components/
    │   ├── GameCanvas.tsx    # Canvas renderer for full-grid state
    │   └── ControlPanel.tsx  # Run/pause, speed, rule, border, size, pattern, refill
    ├── constants/simulation.ts # Rule/pattern/size catalogs mirroring backend
    ├── hooks/
    │   ├── useWebSocket.ts   # Connection lifecycle wrapper (client + status + send)
    │   └── useSimulation.ts  # Latest state, timer pacing, control commands
    ├── services/websocketClient.ts # Connect, send, JSON validation, auto-reconnect with backoff
    ├── styles/console.css    # Phosphor-green console theme and responsive layout
    ├── types/messages.ts     # TypeScript DTOs mirroring Go JSON field names
    ├── utils/logger.ts       # Configurable console logger
    └── test/                 # Vitest setup and fake WebSocket helper
```

Frontend dependency flow: components → hooks → WebSocket client service → shared types. Components never open raw `WebSocket` connections.

## Data Flow

1. Client connects to `/ws`. Controller upgrades the connection, registers it with the hub, creates a fresh simulation for that connection (defaults: 60×60, toroid, Conway's Life `B3/S23`, random ~30%, generation 0), and sends the initial `state` frame.
2. Client sends a command frame (`step`, `set_rule`, `set_border`, `set_size`, `set_pattern`). The controller decodes and syntactically validates it, then calls one `GameService` method.
3. The service loads the connection's simulation from the repository, applies business logic (evolve, parse/validate rule, restamp pattern, resize/refill, reset generation where required), and stores the updated simulation.
4. The controller serializes the resulting simulation as a full `state` frame and queues it through the hub. Invalid input, unknown rules/patterns, or malformed JSON produce an `error` frame and leave the connection usable.
5. On disconnect, the hub unregisters the connection and the controller deletes the simulation from the repository. Reconnecting creates a brand-new simulation.

## Concurrency and State

- All application state lives in memory and is lost on server restart.
- Repository operations are guarded by `sync.RWMutex`; reads/writes clone cell slices.
- `GameService` serializes read-modify-write operations with a mutex.
- The hub guarantees one writer per WebSocket connection via a buffered queue and writer goroutine.
- Frontend step pacing avoids overlapping `step` requests: a new step is sent only after the previous `state` (or `error`) response, and skipped ticks wait for the pending response.

## See Also

- [Getting Started](getting-started.md) — run the app locally
- [Protocol](protocol.md) — command and state frame reference
- [Controls](controls.md) — control behavior implemented by this flow
