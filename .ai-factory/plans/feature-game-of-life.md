# Implementation Plan: Game of Life Simulator

Branch: feature/game-of-life
Created: 2026-12-28

## Settings
- Testing: yes
- Logging: standard
- Docs: yes
- Commit strategy: incremental
- Development methodology: implementation-first

## Research Context

Source: `.ai-factory/RESEARCH.md` (Active Summary, Updated: 2026-12-28 13:52, SHA256: aefdda9a233564e5bedd81d787d19c158cea4c11b76fef9e52e1578be5b143b9)

Topic: Gardner's Game of Life — backend-computed cellular automaton with React/Vite console-style renderer

Goal: Build a real-time Game of Life simulator where the Go backend owns all game computation and per-connection simulation state, and the React + Vite frontend is a renderer with playback and configuration controls.

Constraints:
- Backend: Go, net/http + gorilla/websocket, Layered Architecture (route → controller → service → repository), in-memory state only, no database.
- Frontend: React + Vite + TypeScript, console style with phosphor-green elements on a dark background; game field on the left/center, control panel on the right.
- All computation (generation evolution, rule parsing, boundary behavior, pattern stamping) happens on the backend; frontend only renders states and sends commands.
- One simulation per WebSocket connection; connection close discards state; reconnect starts fresh (acceptable).
- WebSocket only, no REST API; server sends full grid frames (delta encoding rejected because frontend repaints the whole field anyway).
- Rendering uses HTML canvas inside React.
- Speed and run/pause are controlled by the frontend timer (rendering is the bottleneck); backend advances generations only when requested via `step`, with no overlapping `step` requests (client waits for response).
- Controls: run/pause toggle (resume preserves state), rule select prefilled with known rules shown as `Name (code)`, speed control, border behavior (toroid or death), field size, pattern select (random default plus preset known figures).

Decisions:
- Defaults: field size 60x60, border mode toroid, speed 10, rule Conway's Life (B3/S23), initial pattern random (~30% density).
- Run/Pause: pause stops advancing; resume continues from the current grid and generation counter.
- Rule change: applies immediately, generation continues.
- Border mode change: applies immediately, generation continues.
- Speed change: applies immediately (frontend timer).
- Pattern change: the only control that pauses the simulation; replaces the field with the selected figure centered, resets generation to 0.
- Field size change: resizes and refills with the current pattern selection (specific pattern centered, or random at ~30% density), resets generation to 0.
- Patterns are preset figures defined on the backend; pattern placement is centered.
- Rule catalog: 6 known rules, must include Conway's Life (B3/S23); display as `Name (code)`.
- Pattern catalog: 6 known preset figures (e.g. glider, glider gun).
- Protocol events: client → `step`, `set_rule`, `set_border`, `set_size`, `set_pattern`; server → `state` with rule, border, width, height, pattern, generation, and full grid cells.
- Frontend never optimizes rendering via deltas; full grid snapshot is authoritative per response.

Open questions:
- Exact list of the 6 rules (names + B/S codes) beyond Conway's Life (B3/S23).
- Exact list of the 6 figures (names + cell coordinates/rle definitions) on the backend.
- Speed control range, step granularity, and UI representation (initial value 10 defined; min/max not yet specified).
- Grid frame encoding detail: flat `0`/`1` array vs row strings (both viable; decide during planning).
- Canvas cell sizing/visual details (pixel grid, glow/phosphor styling) to finalize in planning.

Success signals:
- Backend per-connection simulation advances correctly for all 6 rules under toroid and death boundaries, with centered preset pattern stamping and random ~30% refill, resetting generation on pattern/size changes.
- Frontend console-style layout renders full frames on canvas, exposes all controls, paces `step` requests without overlap, and pauses only on pattern change.
- WebSocket protocol implements the agreed messages and full-grid state responses.

Next step:
- Fill remaining catalog/range details, then run `/aif-plan fast|full <description>` for implementation planning.

## Requirements Reconciliation

Authority: `.ai-factory/RESEARCH.md` Active Summary (primary behavioral requirements) → `.ai-factory/ARCHITECTURE.md` (structure, layers, dependency rules) → `.ai-factory/rules/base.md` (naming, error handling, control flow, logging). No conflicts; architecture and rules refine the research scope without contradiction.

Open questions resolved by user-approved defaults (planning decisions; confirmed by user on 2026-12-28):
- Rule catalog (6): Conway's Life (B3/S23), HighLife (B36/S23), Day & Night (B3678/S34678), Seeds (B2/S), Life without Death (B3/S012345678), Replicator (B1357/S1357).
- Pattern catalog (6): Glider, Gosper Glider Gun, Pulsar, Lightweight Spaceship (LWSS), Pentadecathlon, R-pentomino.
- Speed range: 1–30 (ticks per second), step 1, default 10.
- Grid frame encoding: flat `0`/`1` array of length `width * height`, row-major.

| Decision / supported combination | Source path and section | Verification evidence |
|----------------------------------|-------------------------|-----------------------|
| All computation on backend; frontend renders and sends commands only | `.ai-factory/RESEARCH.md` — Constraints | engine unit tests; frontend has no generation logic |
| Rule / border / speed changes apply immediately; pattern / size changes reset generation to 0 | `.ai-factory/RESEARCH.md` — Decisions | `game_service_test.go` asserts generation counter per control |
| Border modes (toroid, death) × all 6 rules evolve correctly | `.ai-factory/RESEARCH.md` — Decisions, Success signals | `evolution_test.go` covers 6 rules × 2 borders |
| Layered flow route → controller → service → repository; no upward/skipped imports | `.ai-factory/ARCHITECTURE.md` — Dependency Rules | `go build`/`go vet`; code review |
| No overlapping `step`; full-grid `state` response per step | `.ai-factory/RESEARCH.md` — Constraints, Decisions | controller/protocol test: client awaits `state` before next `step` |
| Per-connection state, discarded on disconnect | `.ai-factory/RESEARCH.md` — Constraints | repository delete-on-close test |

## Tasks

### Phase 1: Backend Foundation
- [x] Task 1: Initialize Go module and layered package skeleton
  - Files: `go.mod`, `go.sum`, `cmd/server/main.go` (stub), package files under `internal/{model,repository,service,controller,route,middleware}/`
  - Add `github.com/gorilla/websocket` dependency; module path `github.com/kiryalovik/goaifactory`
  - Logging: INFO on startup (`[server] initialized`)
- [x] Task 2: Implement domain model and protocol DTOs
  - Files: `internal/model/game.go` (Grid, Cell, Border, Rule, Pattern, Simulation), `internal/model/message.go` (request/response/error DTOs)
  - Include `Validate()` methods and JSON tags matching the protocol field names
  - Logging: none at model layer (validation errors surfaced by callers)
- [x] Task 3: Implement in-memory simulation repository
  - Files: `internal/repository/simulation_repository.go`
  - `SimulationRepository` interface + `InMemorySimulationRepository` (mutex-guarded map keyed by connection ID, copy-on-read, delete on disconnect)
  - Logging: INFO on connection-state create/delete; WARN on missing-key access

### Phase 2: WebSocket Transport
- [x] Task 4: Implement the connection hub
  - Files: `internal/controller/hub.go`
  - Hub registers connections, serializes per-connection writes (buffered channel per conn), `SendError`/`Send`/broadcast
  - Logging: INFO on connect/disconnect; DEBUG on message routing
- [x] Task 5: Implement route, controller, and origin middleware
  - Files: `internal/route/routes.go`, `internal/controller/websocket_controller.go`, `internal/middleware/origin.go`
  - Controller upgrades connection, reads frames, decodes/validates JSON, dispatches to service, encodes `state`/error responses
  - Logging: INFO on upgrade/close; WARN on invalid payload; ERROR on write failure
- [x] Task 6: Wire composition root and server startup
  - Files: `cmd/server/main.go`
  - Construct repository → service → hub → controller → routes; serve `/ws`; optionally serve `web/dist`
  - Logging: INFO on server start (addr, LOG_LEVEL, static-serve path)

### Phase 3: Game Engine
- [x] Task 7: Implement rule parsing and rule catalog
  - Files: `internal/service/rules.go`
  - Parse `B.../S...` codes into birth/survive sets; catalog of 6 rules (name + code); `RuleByName` lookup
  - Logging: DEBUG on rule parse/selection
- [x] Task 8: Implement generation evolution with borders
  - Files: `internal/service/evolution.go`
  - `Next(grid, rule, border)` computing neighbor counts; toroid wraps edges, death treats out-of-bounds as dead
  - Logging: DEBUG on step (generation number)
- [x] Task 9: Implement pattern catalog, stamping, and random fill
  - Files: `internal/service/patterns.go`
  - 6 preset figures (coordinates), centered `Stamp`, `RandomFill` (~30% density)
  - Logging: DEBUG on pattern/size change
- [x] Task 10: Implement game service orchestration
  - Files: `internal/service/game_service.go`
  - `Step`, `SetRule`, `SetBorder`, `SetSize`, `SetPattern` with the exact semantics from Decisions (immediate apply vs generation reset)
  - Logging: INFO on control changes (rule/border/size/pattern); DEBUG on step

### Phase 4: Backend Tests
- [ ] Task 11: Write backend unit and protocol tests
  - Files: `internal/service/rules_test.go`, `internal/service/evolution_test.go`, `internal/service/patterns_test.go`, `internal/service/game_service_test.go`, `internal/controller/websocket_controller_test.go`
  - Cover: 6 rules × 2 borders, centered stamping, random-fill density, generation-reset semantics, no-overlap step/state
  - Logging: INFO on test-run results (`go test ./...`); DEBUG on individual assertions

### Phase 5: Frontend Foundation
- [ ] Task 12: Scaffold Vite + React + TypeScript app and shared types
  - Files: `web/package.json`, `web/vite.config.ts`, `web/tsconfig.json`, `web/index.html`, `web/src/main.tsx`, `web/src/types/messages.ts`
  - Mirror the backend DTO field names in TypeScript types
  - Logging: INFO on app bootstrap (`[app] mounted`)
- [ ] Task 13: Implement WebSocket client service and React hooks
  - Files: `web/src/services/websocketClient.ts`, `web/src/hooks/useWebSocket.ts`, `web/src/hooks/useSimulation.ts`
  - Connect/send/reconnect/parse + connection state; hook holds latest `state` and paces `step` (no overlap)
  - Logging: DEBUG on connect/disconnect/reconnect; ERROR on parse/send failure

### Phase 6: Frontend UI
Design reference: `web/frontend-mockup.html` — console/phosphor style, layout (field left/center, panel right), and control inventory to mirror.
- [ ] Task 14: Implement canvas renderer
  - Files: `web/src/components/GameCanvas.tsx`
  - HTML canvas drawing the full grid from `state`, phosphor-green cells on dark background, responsive cell sizing
  - Logging: DEBUG on frame render (throttled)
- [ ] Task 15: Implement control panel
  - Files: `web/src/components/ControlPanel.tsx`
  - Run/pause toggle, rule select (`Name (code)`), speed, border, size, pattern select (random default + presets)
  - Logging: INFO on control change (which command was sent)
- [ ] Task 16: Assemble app, run/pause timer, and console styling
  - Files: `web/src/App.tsx`, `web/src/styles/console.css`
  - Layout (field left/center, panel right), timer pacing `step` at chosen speed, console/phosphor theme
  - Logging: DEBUG on timer ticks and state application

### Phase 7: Integration, Frontend Tests, and Docs
- [ ] Task 17: Write frontend unit tests
  - Files: `web/src/hooks/useSimulation.test.ts`, `web/src/services/websocketClient.test.ts`, `web/src/components/GameCanvas.test.tsx`
  - Cover hook state updates, client reconnect/send, canvas draw calls
  - Logging: INFO on test creation/execution
- [ ] Task 18: Verify end-to-end integration
  - Files: any fixes across `internal/**` and `web/src/**`
  - Run backend + built frontend; verify protocol round-trips, all controls, reconnect-from-fresh; fix defects found
  - Logging: INFO on verification steps; DEBUG on failures
- [ ] Task 19: Documentation checkpoint (`/aif-docs`)
  - Files: `README.md`, `docs/**`
  - Document the simulator, protocol, controls, and how to run backend/frontend
  - Logging: none

## Commit Plan
- **Commit 1** (after tasks 1-3): "feat: scaffold Go backend with model and in-memory repository"
- **Commit 2** (after tasks 4-6): "feat: add WebSocket transport (hub, controller, routes, server)"
- **Commit 3** (after tasks 7-10): "feat: implement Game of Life engine"
- **Commit 4** (after task 11): "test: add backend unit and protocol tests"
- **Commit 5** (after tasks 12-13): "feat: scaffold React frontend with WebSocket client"
- **Commit 6** (after tasks 14-16): "feat: add canvas renderer, controls, and console styling"
- **Commit 7** (after tasks 17-18): "test: add frontend tests and verify end-to-end integration"
- **Commit 8** (after task 19): "docs: document Game of Life simulator"
