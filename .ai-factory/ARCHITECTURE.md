# Architecture: Layered Architecture

## Overview

The project uses Layered Architecture: horizontal layers with strict downward dependencies, adapted to a Go WebSocket backend and a React + Vite frontend. The layers are Routes, Controllers (WebSocket handlers), Services, Models, and in-memory Repositories. This keeps transport concerns (WebSocket upgrade, JSON framing, connection writes) separate from business logic and in-memory state access while adding minimal boilerplate for a small, greenfield real-time application with no database.

## Decision Rationale

- **Pattern/variant:** Layered Architecture
- **Codebase classification:** Greenfield
- **Project type:** Real-time web application with a React + Vite SPA and a Go WebSocket backend
- **Tech stack:** Go (`net/http` + `gorilla/websocket`), React + Vite + TypeScript, no database (in-memory state)
- **Key factor:** Straightforward application with no persistence/ORM and a small surface area; minimal boilerplate and fast delivery outweigh the stronger module boundaries of other patterns.
- **Alignment policy:** Not applicable (Greenfield)

## Folder Structure

```text
.
├── cmd/
│   └── server/
│       └── main.go                    # Composition root: config, in-memory repositories, services, routes, server startup
├── internal/
│   ├── route/
│   │   └── routes.go                  # Registers the WebSocket endpoint and maps connections to controllers
│   ├── controller/
│   │   └── websocket_controller.go    # WebSocket upgrade, input decode/validation, service calls, response writes
│   ├── service/
│   │   └── message_service.go         # Business logic and use-case orchestration
│   ├── model/
│   │   └── message.go                 # Data models, request/response DTOs
│   ├── repository/
│   │   └── message_repository.go      # In-memory data access (mutex-guarded stores, copy-on-read)
│   ├── middleware/
│   │   └── origin.go                  # Cross-cutting: origin checks, logging, panic recovery
│   └── util/
│       └── ...                        # Shared non-business helpers
└── web/                               # React + Vite frontend
    ├── embed.go                       # go:embed wrapper for built web/dist assets served by the Go binary
    ├── src/
    │   ├── components/                # Presentational and container UI components
    │   ├── hooks/
    │   │   └── useWebSocket.ts        # React hook wrapping connection lifecycle and state
    │   ├── services/
    │   │   └── websocketClient.ts     # WebSocket transport client (connect, send, reconnect, message parsing)
    │   ├── types/
    │   │   └── messages.ts            # Shared message DTO types
    │   └── main.tsx                   # Frontend entry point
    ├── index.html
    ├── package.json
    └── vite.config.ts
```

Notes:

- Go package names are short and lowercase; layer folder names represent architectural roles, not rigid PascalCase names.
- `web/` is the frontend workspace; it mirrors the same downward flow within the browser: components → hooks → WebSocket client services → shared types.

## Dependency Rules

```text
route ──> controller ──> service ──> repository ──> in-memory store
```

- **route → controller:** Routes register the WebSocket endpoint (for example `/ws`) on the `net/http` mux and hand upgraded connections/messages to the controller. Routes contain no business logic.
- **controller → service:** Controllers upgrade the connection, decode and validate incoming payloads, call one or two service methods, encode responses, and write/broadcast through the connection hub. Controllers never read or mutate repository state directly.
- **service → repository:** Services contain use-case orchestration and business rules, and access state only through repository interfaces. Services never import controllers, routes, or `net/http`/WebSocket transport packages.
- **repository → in-memory store:** Repositories encapsulate all state access in mutex-guarded maps/slices, return copies or immutable values, and expose no transport concerns.
- **models, middleware, util:** `model` holds shared DTOs/entities consumed by services and repositories; `middleware` and `util` provide cross-cutting helpers with no business rules.
- **Frontend boundary:** Components call hooks and client services; they never open raw `WebSocket` connections directly. Transport services do not contain UI state.

Forbidden dependencies:

- `service` importing `controller`, `route`, or WebSocket connection types.
- `controller` importing `repository` or touching repository fields/maps directly.
- `route` or `middleware` containing validation rules tied to business state or mutating application data.
- `repository` importing `service` or `controller`.

## Layer/Module Communication

- **Client → server:** The browser opens a WebSocket connection through `websocketClient.ts`; the controller validates the upgrade and decodes JSON frames into request DTOs. Invalid payloads receive a structured error message over the socket, never a panic.
- **Controller → service:** In-process method calls with DTOs/models. Services return result DTOs or errors; errors are wrapped with context and mapped to socket error messages at the controller boundary.
- **Service → repository:** In-process calls through narrow repository interfaces (for example `Save`, `List`, `FindByID`). Multi-step state changes are orchestrated in services; each repository operation is safe for concurrent use (`sync.Mutex`/`sync.RWMutex`).
- **Server → client:** The controller/hub serializes writes per connection (gorilla/websocket connections do not support concurrent writers) and broadcasts result DTOs to connected clients.
- **State lifetime:** All state lives in memory inside repositories for the lifetime of the Go process; it is lost on restart. There is no database, ORM, or persistent queue.

## Key Principles

- **Strict downward dependencies:** Each layer depends only on the layer directly below it; no layer skipping and no upward imports.
- **Thin controllers:** Controllers handle transport only: upgrade, JSON encode/decode, syntactic validation, service calls, and response framing.
- **Stateless services:** Services hold only injected repository dependencies, not request-scoped state. State belongs in repositories, guarded for concurrent access.
- **DTO boundary:** Do not leak mutable internal slices, maps, or pointers across layers; use request/response DTOs and copy values on repository reads.
- **Concurrency safety:** Protect shared in-memory state with mutexes and serialize per-connection WebSocket writes through the hub.
- **Error handling:** Return wrapped errors from services/repositories (`fmt.Errorf("...: %w", err)`); map them to user-friendly socket error DTOs at the controller boundary and log details with `slog` at `LOG_LEVEL`.
- **Configuration as composition:** `cmd/server/main.go` constructs repositories, services, routes, and controllers and injects dependencies explicitly.

## Code Organization Policy

- Keep future framework entry points, layouts, and bootstrap files in the presentation/bootstrap layer.
- Do not place domain entities, business rules, or direct state access in generic entry points, page components, or framework route handlers.
- New code must follow the target architecture documented in this artifact.

## Code Examples

### Go: Controller → Service → In-Memory Repository

```go
// internal/model/message.go
package model

import "errors"

type Message struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

func (m *Message) Validate() error {
	if m.Text == "" {
		return errors.New("text must not be empty")
	}
	return nil
}
```

```go
// internal/repository/message_repository.go
package repository

import (
	"fmt"
	"slices"
	"sync"

	"example.com/app/internal/model"
)

type MessageRepository interface {
	Save(msg model.Message) (model.Message, error)
	List() []model.Message
}

type InMemoryMessageRepository struct {
	mu     sync.RWMutex
	nextID int
	items  []model.Message
}

func NewInMemoryMessageRepository() *InMemoryMessageRepository {
	return &InMemoryMessageRepository{
		items: []model.Message{},
	}
}

func (r *InMemoryMessageRepository) Save(msg model.Message) (model.Message, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.nextID++
	msg.ID = fmt.Sprintf("%d", r.nextID)
	r.items = append(r.items, msg)
	return msg, nil
}

func (r *InMemoryMessageRepository) List() []model.Message {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return slices.Clone(r.items)
}
```

```go
// internal/service/message_service.go
package service

import (
	"fmt"

	"example.com/app/internal/model"
	"example.com/app/internal/repository"
)

type MessageService struct {
	repo repository.MessageRepository
}

func NewMessageService(repo repository.MessageRepository) *MessageService {
	return &MessageService{repo: repo}
}

func (s *MessageService) Save(msg model.Message) (model.Message, error) {
	if err := msg.Validate(); err != nil {
		return model.Message{}, fmt.Errorf("validate message: %w", err)
	}

	saved, err := s.repo.Save(msg)
	if err != nil {
		return model.Message{}, fmt.Errorf("save message: %w", err)
	}

	return saved, nil
}
```

```go
// internal/controller/websocket_controller.go
package controller

import (
	"encoding/json"
	"log/slog"

	"github.com/gorilla/websocket"

	"example.com/app/internal/model"
	"example.com/app/internal/service"
)

type WebSocketController struct {
	messages *service.MessageService
	hub      *Hub
	upgrader websocket.Upgrader
	logger   *slog.Logger
}

func NewWebSocketController(
	messages *service.MessageService,
	hub *Hub,
	upgrader websocket.Upgrader,
	logger *slog.Logger,
) *WebSocketController {
	return &WebSocketController{
		messages: messages,
		hub:      hub,
		upgrader: upgrader,
		logger:   logger,
	}
}

func (c *WebSocketController) HandleMessage(conn *websocket.Conn, payload []byte) {
	var msg model.Message
	if err := json.Unmarshal(payload, &msg); err != nil {
		c.hub.SendError(conn, "invalid message payload")
		return
	}

	saved, err := c.messages.Save(msg)
	if err != nil {
		c.logger.Warn("failed to save message", "error", err)
		c.hub.SendError(conn, "could not save message")
		return
	}

	c.hub.Broadcast(saved)
}
```

### TypeScript: WebSocket Client Service Consumed by a React Hook

```ts
// web/src/services/websocketClient.ts
export type MessageDto = {
  id: string;
  text: string;
};

export class WebSocketClient {
  private socket: WebSocket | null = null;
  private readonly url: string;
  private readonly onMessage: (message: MessageDto) => void;

  constructor(url: string, onMessage: (message: MessageDto) => void) {
    this.url = url;
    this.onMessage = onMessage;
  }

  connect(): void {
    this.socket = new WebSocket(this.url);
    this.socket.onmessage = (event) => {
      const message = JSON.parse(event.data) as MessageDto;
      this.onMessage(message);
    };
  }

  send(message: MessageDto): void {
    if (this.socket?.readyState !== WebSocket.OPEN) {
      throw new Error("WebSocket is not connected");
    }
    this.socket.send(JSON.stringify(message));
  }

  close(): void {
    this.socket?.close();
    this.socket = null;
  }
}
```

```ts
// web/src/hooks/useWebSocket.ts
import { useEffect, useState } from "react";

import { WebSocketClient, type MessageDto } from "../services/websocketClient";

export function useWebSocket(url: string) {
  const [messages, setMessages] = useState<MessageDto[]>([]);

  useEffect(() => {
    const client = new WebSocketClient(url, (message) => {
      setMessages((current) => [...current, message]);
    });
    client.connect();
    return () => client.close();
  }, [url]);

  return { messages };
}
```

## Anti-Patterns

- **God controller:** A WebSocket controller that parses frames, runs business validation, mutates state, and broadcasts directly in one function. Split transport (controller), rules (service), and state access (repository).
- **Business logic in routes/middleware:** Origin checks, auth verification, logging, and rate limiting are middleware concerns; domain rules and state mutations are not.
- **Layer skipping:** A controller calling a repository directly, or a route invoking a service without a controller.
- **Upward dependencies:** Services importing controllers/routes or repository code importing services.
- **Shared mutable state in services:** Services storing request-scoped or application state in package-level variables; state belongs in repositories with explicit synchronization.
- **Leaking internal state:** Returning a repository's internal slice or pointer so callers can mutate it without locks; return copies or immutable DTOs instead.
- **Raw WebSocket access in components:** React components opening `new WebSocket(...)` directly instead of going through hooks and client services.
