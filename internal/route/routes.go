package route

import (
	"net/http"

	"github.com/kiryalovik/goaifactory/internal/controller"
)

// Register attaches the WebSocket endpoint to the given mux.
func Register(mux *http.ServeMux, wsController *controller.WebSocketController) {
	mux.HandleFunc("/ws", wsController.HandleWebSocket)
}
