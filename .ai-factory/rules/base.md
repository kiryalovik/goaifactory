# Project Base Rules

> Auto-detected conventions from codebase analysis. Edit as needed.

## Naming Conventions

- Files: No source files yet — Go source files use `snake_case.go`; React component files use `PascalCase.tsx`.
- Variables: `camelCase` in TypeScript; `camelCase` for unexported and `PascalCase` for exported identifiers in Go.
- Functions: `camelCase` in TypeScript; `camelCase` unexported / `PascalCase` exported in Go.
- Classes: `PascalCase` for React components and TypeScript classes; Go uses structs with `PascalCase` exported fields.

## Module Structure

- No source structure has been created yet. See `.ai-factory/ARCHITECTURE.md` for the planned layout.

## Error Handling

- Go: return errors explicitly and wrap with context using `fmt.Errorf("...: %w", err)`; never ignore errors silently.
- TypeScript/React: surface WebSocket errors in UI state and handle reconnect/disconnect paths explicitly.

## Control Flow

- Prefer flat, readable control flow over deeply nested conditionals. Use guard clauses, early `return`/`continue`, small named helper methods, or explicit classification logic when they make the code easier to follow. Handle edge cases and irrelevant branches early so the main path stays visible.

## Logging

- Backend logging level is configurable via `LOG_LEVEL`; avoid logging secrets or sensitive payloads.
