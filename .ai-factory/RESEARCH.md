# Research

## Runtime-aware questions

Apply this contract whenever the workflow asks the user to decide:

- `AskUserQuestion` and `Questions` below describe the intended interaction, not a required tool name. Use only a question tool actually exposed and permitted in the current session/mode, with its advertised schema. Do not guess aliases, probe unavailable tools, or assume `questionnaire` exists. A frontmatter entry alone does not make a tool available.
- Ask one focused question at a time with clearly labelled options. Batch independent questions only if the actual tool schema supports it; respect its field names, limits, and selection semantics. For open-ended input, use native free-text support or plain text if the schema cannot represent the question. Use the resolved UI language.
- If no usable question tool exists (or it reports unavailable in this mode), ask the same question in plain text with numbered options and allow a free-text answer. Pause work that depends on that answer; independent read-only investigation may continue. Missing UI does not make the session autonomous.
- An empty/cancelled response, a preselected option, or elapsed time is not an answer or approval. Reuse an answer already given in the session instead of asking again.
- In a subagent/background run or explicit non-interactive mode (including `HANDOFF_MODE=1`), do not prompt the user directly. Use declared defaults only for optional preferences within the authorized scope and report assumptions. If a required decision, approval, or material scope/behavior choice remains unresolved, stop dependent work and return the missing decision and options to the parent/caller using its existing blocked/failure contract. Never invent consent or select a new scope to avoid blocking.

This delivery policy applies to this skill and its linked references. Preserve workflow-specific question scope, required confirmations, approval boundaries, and blocked-result rules.

Updated: 2026-12-28 13:52
Status: active

## Active Summary (input for /aif-plan)
<!-- aif:active-summary:start -->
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
<!-- aif:active-summary:end -->

## Sessions
<!-- aif:sessions:start -->
### 2026-12-28 13:52 — Initial discovery: Game of Life concept and protocol
What changed:
- Captured the Game of Life concept, defaults, control semantics, backend/frontend ownership, protocol sketch, and open catalog/UI questions.
Key notes:
- Frontend-paced `step` protocol with full grid frames; canvas renderer; one simulation per connection.
- Pattern change is the only control that pauses; pattern and field-size changes refill and reset generation to 0.
- Defaults: 60x60, toroid, speed 10, Conway's Life (B3/S23), random ~30%; 6 rules and 6 preset figures required.
Links (paths):
- `.ai-factory/RESEARCH.md`
- `.ai-factory/DESCRIPTION.md`
- `.ai-factory/ARCHITECTURE.md`
<!-- aif:sessions:end -->
