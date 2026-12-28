package controller

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"github.com/kiryalovik/goaifactory/internal/model"
)

const (
	clientSendBuffer = 64
	writeWait        = 10 * time.Second
)

var (
	errConnectionClosed        = errors.New("connection closed")
	errSendBufferExhausted     = errors.New("send buffer exhausted")
	errConnectionNotRegistered = errors.New("connection not registered")
)

// client owns the outbound queue for one WebSocket connection. Only its
// writeLoop goroutine writes to the underlying gorilla/websocket connection.
type client struct {
	conn      *websocket.Conn
	send      chan []byte
	done      chan struct{}
	closeOnce sync.Once
}

func (c *client) close() {
	c.closeOnce.Do(func() {
		close(c.done)
		_ = c.conn.Close()
	})
}

func (c *client) enqueue(payload []byte) error {
	select {
	case <-c.done:
		return errConnectionClosed
	default:
	}

	select {
	case c.send <- payload:
		return nil
	case <-c.done:
		return errConnectionClosed
	default:
		return errSendBufferExhausted
	}
}

// Hub registers active connections and serializes their outbound writes.
type Hub struct {
	mu      sync.RWMutex
	clients map[*websocket.Conn]*client
	logger  *slog.Logger
}

// NewHub creates an empty connection hub.
func NewHub(logger *slog.Logger) *Hub {
	if logger == nil {
		logger = slog.Default()
	}
	return &Hub{
		clients: make(map[*websocket.Conn]*client),
		logger:  logger,
	}
}

// Register adds a connection and starts its dedicated writer goroutine.
func (h *Hub) Register(conn *websocket.Conn) {
	c := &client{
		conn: conn,
		send: make(chan []byte, clientSendBuffer),
		done: make(chan struct{}),
	}

	h.mu.Lock()
	h.clients[conn] = c
	h.mu.Unlock()

	h.logger.Info("[hub] connection registered", "remote_addr", conn.RemoteAddr().String())
	go h.writeLoop(c)
}

// Unregister removes a connection and closes it safely.
func (h *Hub) Unregister(conn *websocket.Conn) {
	h.mu.Lock()
	c, ok := h.clients[conn]
	if ok {
		delete(h.clients, conn)
	}
	h.mu.Unlock()

	if !ok {
		return
	}

	c.close()
	h.logger.Info("[hub] connection unregistered", "remote_addr", conn.RemoteAddr().String())
}

func (h *Hub) writeLoop(c *client) {
	defer h.Unregister(c.conn)

	for {
		select {
		case payload := <-c.send:
			if err := c.conn.SetWriteDeadline(time.Now().Add(writeWait)); err != nil {
				h.logger.Error("[hub] failed to set write deadline", "error", err)
				c.close()
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, payload); err != nil {
				h.logger.Error("[hub] write failed", "error", err)
				c.close()
				return
			}
			h.logger.Debug("[hub] message written", "bytes", len(payload))
		case <-c.done:
			return
		}
	}
}

// Send queues a raw payload for a single registered connection.
func (h *Hub) Send(conn *websocket.Conn, payload []byte) error {
	h.mu.RLock()
	c, ok := h.clients[conn]
	h.mu.RUnlock()
	if !ok {
		return fmt.Errorf("send to %v: %w", conn.RemoteAddr(), errConnectionNotRegistered)
	}

	if err := c.enqueue(payload); err != nil {
		return fmt.Errorf("send to %v: %w", conn.RemoteAddr(), err)
	}
	h.logger.Debug("[hub] message routed", "remote_addr", conn.RemoteAddr().String(), "bytes", len(payload))
	return nil
}

// SendJSON marshals v and queues it for a single registered connection.
func (h *Hub) SendJSON(conn *websocket.Conn, v any) error {
	payload, err := json.Marshal(v)
	if err != nil {
		h.logger.Error("[hub] failed to encode outbound message", "error", err)
		return fmt.Errorf("encode outbound message: %w", err)
	}
	return h.Send(conn, payload)
}

// SendError queues a structured error frame for a single connection.
func (h *Hub) SendError(conn *websocket.Conn, message string) {
	if err := h.SendJSON(conn, model.NewErrorResponse(message)); err != nil {
		h.logger.Error("[hub] failed to send error frame", "error", err, "message", message)
	}
}

// Broadcast queues a raw payload for every registered connection.
func (h *Hub) Broadcast(payload []byte) {
	h.mu.RLock()
	clients := make([]*client, 0, len(h.clients))
	for _, c := range h.clients {
		clients = append(clients, c)
	}
	h.mu.RUnlock()

	for _, c := range clients {
		if err := c.enqueue(payload); err != nil {
			h.logger.Warn("[hub] broadcast skipped connection", "remote_addr", c.conn.RemoteAddr().String(), "error", err)
			continue
		}
		h.logger.Debug("[hub] broadcast message queued", "remote_addr", c.conn.RemoteAddr().String(), "bytes", len(payload))
	}
}

// ClientCount returns the number of registered connections.
func (h *Hub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}
