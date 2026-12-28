[← Architecture](architecture.md) · [Back to README](../README.md) · [Controls →](controls.md)

# WebSocket Protocol

All client/server communication uses JSON text frames over a single WebSocket endpoint: `ws://<host>:<port>/ws`.

## Client → Server Commands

| `type` | Fields | Semantics |
|--------|--------|-----------|
| `step` | — | Advance the simulation by one generation and return a full `state` |
| `set_rule` | `rule`: catalog code (e.g. `"B36/S23"`) or rule name (e.g. `"HighLife"`) | Apply rule immediately; generation continues |
| `set_border` | `border`: `"toroid"` or `"death"` | Apply border mode immediately; generation continues |
| `set_size` | `width`, `height`: integers `4..500` | Resize, refill with the current pattern, reset generation to `0` |
| `set_pattern` | `pattern`: `"random"` or preset key | Replace field with centered preset or ~30% random fill, reset generation to `0` |

Examples:

```json
{"type":"step"}
{"type":"set_rule","rule":"B36/S23"}
{"type":"set_border","border":"death"}
{"type":"set_size","width":40,"height":40}
{"type":"set_pattern","pattern":"glider"}
```

Field size bounds accepted by validation are `4..500`; the UI offers `20, 30, 40, 50, 60, 80, 100` as square sizes.

## Server → Client Frames

### `state`

Returned initially on connect and after every accepted command.

```json
{
  "type": "state",
  "rule": "B3/S23",
  "border": "toroid",
  "width": 60,
  "height": 60,
  "pattern": "random",
  "generation": 0,
  "cells": [0, 1, 0, 1, ...]
}
```

| Field | Type | Notes |
|-------|------|-------|
| `type` | `"state"` | Frame discriminator |
| `rule` | string | Rule code in `B.../S...` notation |
| `border` | `"toroid"` \| `"death"` | Active border behavior |
| `width`, `height` | integer | Grid dimensions |
| `pattern` | string | Current pattern selection key (`random` or preset key) |
| `generation` | integer | Generation counter, `0` after connect, resize, or pattern change |
| `cells` | number[] | Flat row-major array of length `width * height`, each value `0` (dead) or `1` (alive) |

Full grid snapshots are authoritative; there is no delta encoding. Backend advances only on `step`.

### `error`

Returned for malformed JSON, unknown message types, invalid fields, or unknown rules/patterns. The connection stays open and usable.

```json
{"type":"error","message":"invalid message payload"}
```

## Defaults and Lifecycle

- Initial state: `60×60`, `toroid`, `B3/S23` (Conway's Life), `random` (~30% density), `generation: 0`.
- One simulation per WebSocket connection; closing the connection discards its state.
- Reconnecting starts a fresh simulation with defaults.
- Client sends the next `step` only after receiving the `state` (or `error`) for the previous command, preventing overlapping steps.

## Rule Catalog

| Name | Code |
|------|------|
| Conway's Life | `B3/S23` |
| HighLife | `B36/S23` |
| Day & Night | `B3678/S34678` |
| Seeds | `B2/S` |
| Life without Death | `B3/S012345678` |
| Replicator | `B1357/S1357` |

## Pattern Catalog

| Key | Name | Notes |
|-----|------|-------|
| `random` | Random (~30%) | Each cell alive with probability 0.3 |
| `glider` | Glider | 3×3 |
| `gosper` | Gosper Glider Gun | 36×9; clipped if the field is smaller than the pattern |
| `pulsar` | Pulsar | 13×13 |
| `lwss` | Lightweight Spaceship | 5×4 |
| `pentadecathlon` | Pentadecathlon | 3×9 |
| `rpentomino` | R-pentomino | 3×3 |

Preset patterns are centered in the grid using `floor((width - patternWidth) / 2)` and `floor((height - patternHeight) / 2)`; cells outside grid bounds are clipped.

## See Also

- [Controls](controls.md) — how UI controls map to commands
- [Architecture](architecture.md) — transport and service flow
- [Configuration](configuration.md) — endpoint and origin settings
