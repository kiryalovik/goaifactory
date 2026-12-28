[← Protocol](protocol.md) · [Back to README](../README.md) · [Configuration →](configuration.md)

# Controls

The control panel sits to the right of the canvas field; generation, population, rule, border, size, and pattern readouts are in the field header.

| Control | Sends | Behavior |
|---------|-------|----------|
| **▶ Run / ❚❚ Pause** | No server command (frontend timer) | Starts/stops requesting `step` at the current speed. Pausing stops advancing; resuming continues from the current grid and generation. |
| **Refill** | `set_pattern` with the current pattern | Pauses the simulation, regenerates the current pattern (re-randomizes for `random`, restamps for presets), and resets generation to `0`. |
| **Rule** | `set_rule` | Applies immediately; generation continues. Options display `Name (code)`. |
| **Speed** | No server command (frontend timer) | Range `1–30` ticks/sec, step `1`, default `10`. Applies immediately by restarting the timer interval. |
| **Border** | `set_border` | `Toroid (wrap)` or `Death (edge)`. Applies immediately; generation continues. |
| **Field size** | `set_size` | Square sizes `20, 30, 40, 50, 60, 80, 100` (default `60`). Resizes and refills with the current pattern selection (`random` ~30% or preset centered), resets generation to `0`. Preserves rule, border, and pattern selection. |
| **Pattern** | `set_pattern` | Options: `Random (~30%)` (default) plus six presets. Replaces the field with the selected figure centered (or random ~30%), resets generation to `0`, and **pauses** the simulation. Preserves size, rule, and border. |

## Playback Model

- The backend advances generations only when it receives `step`.
- The frontend timer sends `step` at `1000 / speed` ms intervals. A tick is skipped while the previous `step` response is still pending, so requests never overlap.
- Changing speed applies immediately; the timer restarts with the new interval.
- Pausing does not clear the grid or reset generation. Resuming continues stepping from the current state.
- A pattern change (and Refill) is the only control action that pauses playback.

## Rules

| Name | Code | Birth / Survive |
|------|------|-----------------|
| Conway's Life | `B3/S23` | Born on 3 neighbors; survives on 2–3 |
| HighLife | `B36/S23` | Born on 3 or 6; survives on 2–3 |
| Day & Night | `B3678/S34678` | Born on 3, 6, 7, 8; survives on 3, 4, 6, 7, 8 |
| Seeds | `B2/S` | Born on 2; never survives |
| Life without Death | `B3/S012345678` | Born on 3; always survives |
| Replicator | `B1357/S1357` | Born and survives on 1, 3, 5, 7 |

## Borders

- **Toroid (wrap)** — neighbors wrap around edges (left connects right, top connects bottom).
- **Death (edge)** — out-of-bounds neighbors are treated as dead.

## Patterns

Patterns are created on the backend and centered in the grid; all preset cells are clipped if they fall outside the grid bounds.

- **Random (~30%)** — each cell alive with probability `0.3`.
- **Glider** — 5 cells, 3×3.
- **Gosper Glider Gun** — 36 cells, 36×9.
- **Pulsar** — 48 cells, 13×13.
- **Lightweight Spaceship (LWSS)** — 9 cells, 5×4.
- **Pentadecathlon** — 15 cells, 3×9.
- **R-pentomino** — 5 cells, 3×3.

## Connection States

- If the WebSocket connection drops while running, playback pauses and the connection status shows reconnecting/disconnected.
- On reconnect, the backend creates a fresh simulation with defaults and playback remains paused until you start it again.
- Server or transport errors appear in the panel status area; controls stay usable while connected.

## See Also

- [Protocol](protocol.md) — exact command and state payloads
- [Getting Started](getting-started.md) — launch the app
- [Architecture](architecture.md) — where control semantics are implemented
