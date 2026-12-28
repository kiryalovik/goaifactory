# goaifactory

## Overview

A real-time web application with a React single-page frontend and a Go backend. Client and server communicate exclusively over WebSockets — there is no REST API — and all application state lives in memory on the backend with no external database.

## Core Features

- React + Vite single-page application for the browser client
- Full-duplex WebSocket communication between the frontend and Go backend
- In-memory state management on the Go server, reset on restart
- Real-time server push to connected clients via a WebSocket hub
- Automatic client reconnection and connection state handling

## Tech Stack

- **Programming language:** Go (backend), TypeScript (frontend)
- **Framework:** net/http + gorilla/websocket (backend), React + Vite (frontend)
- **Database:** None (in-memory state)
- **ORM:** None
- **Integrations:** WebSocket

## Architecture Notes

- The Go backend exposes a single WebSocket endpoint on net/http and upgrades connections with gorilla/websocket.
- A hub/connection manager owns connected clients and broadcasts messages safely under synchronization primitives.
- Application state is stored in memory (guarded maps/structs) and is not persisted across restarts.
- The React frontend connects to the WebSocket endpoint, maintains connection state, and reconnects on disconnect.
- The Go binary embeds the built frontend assets (`web/dist`) via `go:embed` and serves them alongside the WebSocket endpoint; the listen port is configured through `ADDR`/`PORT` environment variables.

## Non-Functional Requirements

- **Logging:** Configurable via LOG_LEVEL
- **Error handling:** Structured error responses over WebSocket; explicit Go error wrapping and handling
- **Security:** Validate WebSocket upgrade origins, avoid logging secrets, keep in-memory state access concurrency-safe

## Architecture

See `.ai-factory/ARCHITECTURE.md` for detailed architecture guidelines.
Pattern: Layered Architecture
