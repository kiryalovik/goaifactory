package controller

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sync/atomic"

	"github.com/gorilla/websocket"

	"github.com/kiryalovik/goaifactory/internal/model"
)

const maxIncomingMessageBytes = 16 * 1024

// GameService is the service-layer contract consumed by the WebSocket controller.
type GameService interface {
	CreateSimulation(connectionID string) (model.Simulation, error)
	Step(connectionID string) (model.Simulation, error)
	SetRule(connectionID string, rule string) (model.Simulation, error)
	SetBorder(connectionID string, border model.Border) (model.Simulation, error)
	SetSize(connectionID string, width, height int) (model.Simulation, error)
	SetPattern(connectionID string, pattern string) (model.Simulation, error)
	DeleteSimulation(connectionID string) error
}

// WebSocketController upgrades connections, decodes commands, calls the game
// service, and queues state/error frames through the hub.
type WebSocketController struct {
	service     GameService
	hub         *Hub
	checkOrigin func(*http.Request) bool
	logger      *slog.Logger
	nextConnID  atomic.Uint64
}

// NewWebSocketController creates a controller wired to the provided dependencies.
func NewWebSocketController(
	gameService GameService,
	hub *Hub,
	checkOrigin func(*http.Request) bool,
	logger *slog.Logger,
) *WebSocketController {
	if logger == nil {
		logger = slog.Default()
	}
	if checkOrigin == nil {
		checkOrigin = func(*http.Request) bool { return true }
	}
	return &WebSocketController{
		service:     gameService,
		hub:         hub,
		checkOrigin: checkOrigin,
		logger:      logger,
	}
}

// HandleWebSocket upgrades an HTTP request and serves its message loop.
func (c *WebSocketController) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	upgrader := websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin:     c.checkOrigin,
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		c.logger.Warn("[controller] websocket upgrade failed", "remote_addr", r.RemoteAddr, "error", err)
		return
	}
	conn.SetReadLimit(maxIncomingMessageBytes)

	connectionID := fmt.Sprintf("conn-%d", c.nextConnID.Add(1))
	c.logger.Info("[controller] websocket connection upgraded",
		"connection_id", connectionID,
		"remote_addr", conn.RemoteAddr().String(),
	)

	c.hub.Register(conn)
	defer func() {
		c.hub.Unregister(conn)
		if err := c.service.DeleteSimulation(connectionID); err != nil {
			c.logger.Warn("[controller] failed to discard simulation on close",
				"connection_id", connectionID,
				"error", err,
			)
		}
		c.logger.Info("[controller] websocket connection closed",
			"connection_id", connectionID,
			"remote_addr", conn.RemoteAddr().String(),
		)
	}()

	sim, err := c.service.CreateSimulation(connectionID)
	if err != nil {
		c.logger.Error("[controller] failed to create simulation",
			"connection_id", connectionID,
			"error", err,
		)
		c.hub.SendError(conn, "failed to initialize simulation")
		return
	}

	if err := c.hub.SendJSON(conn, model.NewStateResponse(sim)); err != nil {
		c.logger.Error("[controller] failed to send initial state",
			"connection_id", connectionID,
			"error", err,
		)
		return
	}

	for {
		_, payload, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				c.logger.Warn("[controller] websocket read failed",
					"connection_id", connectionID,
					"error", err,
				)
			} else {
				c.logger.Info("[controller] websocket reader closed",
					"connection_id", connectionID,
					"error", err,
				)
			}
			return
		}

		c.handleMessage(conn, connectionID, payload)
	}
}

func (c *WebSocketController) handleMessage(conn *websocket.Conn, connectionID string, payload []byte) {
	var req model.Request
	if err := json.Unmarshal(payload, &req); err != nil {
		c.logger.Warn("[controller] invalid JSON payload",
			"connection_id", connectionID,
			"error", err,
		)
		c.hub.SendError(conn, "invalid message payload")
		return
	}

	if err := req.Validate(); err != nil {
		c.logger.Warn("[controller] request validation failed",
			"connection_id", connectionID,
			"type", req.Type,
			"error", err,
		)
		c.hub.SendError(conn, err.Error())
		return
	}

	sim, err := c.dispatch(connectionID, req)
	if err != nil {
		c.logger.Warn("[controller] request failed",
			"connection_id", connectionID,
			"type", req.Type,
			"error", err,
		)
		c.hub.SendError(conn, err.Error())
		return
	}

	if err := c.hub.SendJSON(conn, model.NewStateResponse(sim)); err != nil {
		c.logger.Error("[controller] failed to send state response",
			"connection_id", connectionID,
			"type", req.Type,
			"error", err,
		)
		return
	}

	c.logger.Debug("[controller] message handled",
		"connection_id", connectionID,
		"type", req.Type,
		"generation", sim.Generation,
	)
}

func (c *WebSocketController) dispatch(connectionID string, req model.Request) (model.Simulation, error) {
	switch req.Type {
	case model.MessageTypeStep:
		return c.service.Step(connectionID)
	case model.MessageTypeSetRule:
		return c.service.SetRule(connectionID, req.Rule)
	case model.MessageTypeSetBorder:
		return c.service.SetBorder(connectionID, model.Border(req.Border))
	case model.MessageTypeSetSize:
		return c.service.SetSize(connectionID, req.Width, req.Height)
	case model.MessageTypeSetPattern:
		return c.service.SetPattern(connectionID, req.Pattern)
	default:
		return model.Simulation{}, fmt.Errorf("unsupported message type %q", req.Type)
	}
}
