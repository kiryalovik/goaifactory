[← Configuration](configuration.md) · [Back to README](../README.md)

# Testing

Convenience targets: `make test` runs both backend and frontend suites, `make test-backend`, `make test-frontend`, and `make test-cover` run them individually (coverage writes `coverage.html`). `make lint` runs Go vet + TypeScript typecheck, and `make ci` runs lint, both test suites, and the production build.

## Backend Tests

```bash
go test ./...
go test -race ./...
go vet ./...
```

| Test file | Coverage |
|-----------|----------|
| `internal/service/rules_test.go` | B/S parsing (all 6 rules), invalid codes, catalog integrity/immutability, lookup by code/name, unknown rule errors |
| `internal/service/evolution_test.go` | All 6 rules × both borders against expected next grids, toroid vs death neighbor wrapping, HighLife 6-neighbor birth, single-cell death |
| `internal/service/patterns_test.go` | 6-pattern catalog and immutability, lookup/validation, centered stamping, clipping on small grids, random-fill threshold and density (~30%), `FillGrid` |
| `internal/service/game_service_test.go` | Defaults, rule/border generation continuation, pattern/size generation reset, resize refill and pattern preservation, error paths, delete behavior |
| `internal/repository/simulation_repository_test.go` | Create/get/update/delete lifecycle, copy-on-read/write isolation, duplicate handling, concurrent access |
| `internal/controller/websocket_controller_test.go` | Initial state, all controls round-trip, invalid payloads keeping connection usable, sequential full-grid step responses, numeric-array cell encoding, state deletion on disconnect, origin rejection |
| `internal/middleware/origin_test.go` | Missing origin, same host, allowlist, localhost dev ports, malformed/disallowed origins |

## Frontend Tests

```bash
cd web
npm test
npm run build   # TypeScript typecheck + Vite production build
```

| Test file | Coverage |
|-----------|----------|
| `web/src/services/websocketClient.test.ts` | Connect/status/message send/receive, send/parse failure reporting, reconnect with exponential backoff and cap, reconnect disabled, close behavior |
| `web/src/hooks/useSimulation.test.ts` | State application, error handling, non-overlapping step pacing, pause/resume, immediate speed changes and clamping, control commands, pattern-change pause, refill, disconnect/reconnect fresh state |
| `web/src/components/GameCanvas.test.tsx` | Background and alive-cell draw calls, redraw and resize on state updates, empty frame for `null` state |

## Manual / End-to-End Check

1. Start the backend and build/serve the frontend (`cd web && npm run build`, then `go run ./cmd/server`).
2. Open `http://localhost:8080` and confirm the initial `60×60` random state, `GEN 0`, `PAUSED`.
3. Run/Pause and verify generation advances only while running and resumes from the same generation.
4. Change rule and border while generation is above `0` — generation must continue.
5. Change field size or pattern — generation must reset to `0`; pattern change must pause playback.
6. Select each preset pattern and confirm a centered figure (`Glider` = 5 alive cells on a 60×60 field).
7. Refresh the page (new WebSocket connection) — state starts fresh with defaults.

## See Also

- [Getting Started](getting-started.md) — setup and run commands
- [Protocol](protocol.md) — message shapes exercised by protocol tests
- [Controls](controls.md) — semantics asserted by service and hook tests
