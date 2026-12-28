package controller_test

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/kiryalovik/goaifactory/internal/controller"
	"github.com/kiryalovik/goaifactory/internal/middleware"
	"github.com/kiryalovik/goaifactory/internal/model"
	"github.com/kiryalovik/goaifactory/internal/repository"
	"github.com/kiryalovik/goaifactory/internal/route"
	"github.com/kiryalovik/goaifactory/internal/service"
)

type testEnv struct {
	server *httptest.Server
	repo   *repository.InMemorySimulationRepository
	hub    *controller.Hub
	wsURL  string
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelError}))
	repo := repository.NewInMemorySimulationRepository(logger)
	svc := service.NewGameService(repo, logger)
	hub := controller.NewHub(logger)
	originChecker := middleware.NewOriginChecker(nil, logger)
	wsController := controller.NewWebSocketController(svc, hub, originChecker.Check, logger)

	mux := http.NewServeMux()
	route.Register(mux, wsController)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return &testEnv{
		server: server,
		repo:   repo,
		hub:    hub,
		wsURL:  "ws" + strings.TrimPrefix(server.URL, "http") + "/ws",
	}
}

func dial(t *testing.T, wsURL string, header http.Header) *websocket.Conn {
	t.Helper()
	conn, resp, err := websocket.DefaultDialer.Dial(wsURL, header)
	if err != nil {
		status := 0
		if resp != nil {
			status = resp.StatusCode
		}
		t.Fatalf("dial %s: %v (http status %d)", wsURL, err, status)
	}
	t.Cleanup(func() {
		_ = conn.Close()
	})
	return conn
}

func readFrame(t *testing.T, conn *websocket.Conn) []byte {
	t.Helper()
	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("set read deadline: %v", err)
	}
	_, payload, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("read message: %v", err)
	}
	return payload
}

func readState(t *testing.T, conn *websocket.Conn) model.StateResponse {
	t.Helper()
	payload := readFrame(t, conn)
	var frame model.StateResponse
	if err := json.Unmarshal(payload, &frame); err != nil {
		t.Fatalf("decode state frame %q: %v", string(payload), err)
	}
	if frame.Type != model.MessageTypeState {
		t.Fatalf("frame type = %q, want state (payload %s)", frame.Type, string(payload))
	}
	return frame
}

func readError(t *testing.T, conn *websocket.Conn) model.ErrorResponse {
	t.Helper()
	payload := readFrame(t, conn)
	var frame model.ErrorResponse
	if err := json.Unmarshal(payload, &frame); err != nil {
		t.Fatalf("decode error frame %q: %v", string(payload), err)
	}
	if frame.Type != model.MessageTypeError {
		t.Fatalf("frame type = %q, want error (payload %s)", frame.Type, string(payload))
	}
	if frame.Message == "" {
		t.Error("error frame message is empty")
	}
	return frame
}

func sendRequest(t *testing.T, conn *websocket.Conn, request model.Request) {
	t.Helper()
	if err := conn.WriteJSON(request); err != nil {
		t.Fatalf("write request %+v: %v", request, err)
	}
}

func countAliveCells(cells []model.Cell) int {
	count := 0
	for _, cell := range cells {
		if cell == model.CellAlive {
			count++
		}
	}
	return count
}

func TestWebSocketInitialStateAndControls(t *testing.T) {
	env := newTestEnv(t)
	conn := dial(t, env.wsURL, nil)

	initial := readState(t, conn)
	t.Logf("initial state: rule=%s border=%s %dx%d pattern=%s gen=%d cells=%d",
		initial.Rule, initial.Border, initial.Width, initial.Height, initial.Pattern, initial.Generation, len(initial.Cells))
	if initial.Rule != "B3/S23" {
		t.Errorf("initial rule = %q, want B3/S23", initial.Rule)
	}
	if initial.Border != string(model.BorderToroid) {
		t.Errorf("initial border = %q, want toroid", initial.Border)
	}
	if initial.Width != 60 || initial.Height != 60 {
		t.Errorf("initial size = %dx%d, want 60x60", initial.Width, initial.Height)
	}
	if initial.Pattern != "random" {
		t.Errorf("initial pattern = %q, want random", initial.Pattern)
	}
	if initial.Generation != 0 {
		t.Errorf("initial generation = %d, want 0", initial.Generation)
	}
	if len(initial.Cells) != 60*60 {
		t.Errorf("initial cells len = %d, want 3600", len(initial.Cells))
	}

	sendRequest(t, conn, model.Request{Type: model.MessageTypeStep})
	stepped := readState(t, conn)
	if stepped.Generation != 1 {
		t.Errorf("generation after step = %d, want 1", stepped.Generation)
	}
	if len(stepped.Cells) != 3600 {
		t.Errorf("stepped cells len = %d, want 3600", len(stepped.Cells))
	}

	sendRequest(t, conn, model.Request{Type: model.MessageTypeSetRule, Rule: "B36/S23"})
	ruleState := readState(t, conn)
	if ruleState.Rule != "B36/S23" {
		t.Errorf("rule after set_rule = %q, want B36/S23", ruleState.Rule)
	}
	if ruleState.Generation != 1 {
		t.Errorf("generation after set_rule = %d, want 1 (continues)", ruleState.Generation)
	}

	sendRequest(t, conn, model.Request{Type: model.MessageTypeSetBorder, Border: string(model.BorderDeath)})
	borderState := readState(t, conn)
	if borderState.Border != string(model.BorderDeath) {
		t.Errorf("border after set_border = %q, want death", borderState.Border)
	}
	if borderState.Generation != 1 {
		t.Errorf("generation after set_border = %d, want 1 (continues)", borderState.Generation)
	}

	sendRequest(t, conn, model.Request{Type: model.MessageTypeSetSize, Width: 30, Height: 30})
	sizeState := readState(t, conn)
	if sizeState.Width != 30 || sizeState.Height != 30 {
		t.Errorf("size after set_size = %dx%d, want 30x30", sizeState.Width, sizeState.Height)
	}
	if len(sizeState.Cells) != 900 {
		t.Errorf("cells after set_size = %d, want 900", len(sizeState.Cells))
	}
	if sizeState.Generation != 0 {
		t.Errorf("generation after set_size = %d, want 0 (reset)", sizeState.Generation)
	}
	if sizeState.Rule != "B36/S23" || sizeState.Border != string(model.BorderDeath) || sizeState.Pattern != "random" {
		t.Errorf("set_size did not preserve controls: rule=%s border=%s pattern=%s",
			sizeState.Rule, sizeState.Border, sizeState.Pattern)
	}

	sendRequest(t, conn, model.Request{Type: model.MessageTypeSetPattern, Pattern: "glider"})
	patternState := readState(t, conn)
	if patternState.Pattern != "glider" {
		t.Errorf("pattern after set_pattern = %q, want glider", patternState.Pattern)
	}
	if patternState.Generation != 0 {
		t.Errorf("generation after set_pattern = %d, want 0 (reset)", patternState.Generation)
	}
	if alive := countAliveCells(patternState.Cells); alive != 5 {
		t.Errorf("glider alive cells = %d, want 5", alive)
	}
	// Centered glider on 30x30 has offset floor(27/2)=13.
	for _, cell := range [][2]int{{14, 13}, {15, 14}, {13, 15}, {14, 15}, {15, 15}} {
		idx := cell[1]*30 + cell[0]
		if patternState.Cells[idx] != model.CellAlive {
			t.Errorf("glider cell (%d,%d) not alive", cell[0], cell[1])
		}
	}

	sendRequest(t, conn, model.Request{Type: model.MessageTypeStep})
	afterPatternStep := readState(t, conn)
	if afterPatternStep.Generation != 1 {
		t.Errorf("generation after step = %d, want 1", afterPatternStep.Generation)
	}
	if afterPatternStep.Rule != "B36/S23" || afterPatternStep.Border != string(model.BorderDeath) {
		t.Errorf("step changed controls: rule=%s border=%s", afterPatternStep.Rule, afterPatternStep.Border)
	}
}

func TestWebSocketStateCellsEncodeAsNumericArray(t *testing.T) {
	env := newTestEnv(t)
	conn := dial(t, env.wsURL, nil)

	payload := readFrame(t, conn)
	var raw struct {
		Type   string          `json:"type"`
		Width  int             `json:"width"`
		Height int             `json:"height"`
		Cells  json.RawMessage `json:"cells"`
	}
	if err := json.Unmarshal(payload, &raw); err != nil {
		t.Fatalf("decode state frame: %v", err)
	}
	if raw.Type != model.MessageTypeState {
		t.Fatalf("frame type = %q, want state", raw.Type)
	}

	var cells []int
	if err := json.Unmarshal(raw.Cells, &cells); err != nil {
		t.Fatalf("cells must encode as a numeric array, got %s: %v", string(raw.Cells), err)
	}
	if len(cells) != raw.Width*raw.Height {
		t.Errorf("cells len = %d, want %d", len(cells), raw.Width*raw.Height)
	}
	for i, cell := range cells {
		if cell != 0 && cell != 1 {
			t.Fatalf("cell %d = %d, want 0 or 1", i, cell)
		}
	}
}

func TestWebSocketInvalidPayloads(t *testing.T) {
	env := newTestEnv(t)
	conn := dial(t, env.wsURL, nil)
	readState(t, conn)

	if err := conn.WriteMessage(websocket.TextMessage, []byte("{invalid-json")); err != nil {
		t.Fatalf("write malformed payload: %v", err)
	}
	if frame := readError(t, conn); frame.Message != "invalid message payload" {
		t.Errorf("malformed JSON error = %q, want invalid message payload", frame.Message)
	}

	sendRequest(t, conn, model.Request{Type: model.MessageTypeStep})
	if state := readState(t, conn); state.Generation != 1 {
		t.Fatalf("generation after malformed payload = %d, want 1", state.Generation)
	}

	invalidRequests := []model.Request{
		{Type: "unknown"},
		{Type: model.MessageTypeSetRule, Rule: ""},
		{Type: model.MessageTypeSetRule, Rule: "B0/S0"},
		{Type: model.MessageTypeSetBorder, Border: "bogus"},
		{Type: model.MessageTypeSetSize, Width: 0, Height: 0},
		{Type: model.MessageTypeSetSize, Width: 1000, Height: 1000},
		{Type: model.MessageTypeSetPattern, Pattern: "no-such-pattern"},
	}
	for _, req := range invalidRequests {
		t.Run(req.Type, func(t *testing.T) {
			sendRequest(t, conn, req)
			readError(t, conn)
		})
	}

	sendRequest(t, conn, model.Request{Type: model.MessageTypeStep})
	if state := readState(t, conn); state.Generation != 2 {
		t.Errorf("generation after invalid requests = %d, want 2", state.Generation)
	}
}

func TestWebSocketStepResponsesAreSequentialAndComplete(t *testing.T) {
	env := newTestEnv(t)
	conn := dial(t, env.wsURL, nil)
	initial := readState(t, conn)

	for i := 1; i <= 5; i++ {
		sendRequest(t, conn, model.Request{Type: model.MessageTypeStep})
		state := readState(t, conn)
		if state.Generation != i {
			t.Fatalf("step %d generation = %d, want %d", i, state.Generation, i)
		}
		if state.Type != model.MessageTypeState {
			t.Fatalf("step %d frame type = %q", i, state.Type)
		}
		if len(state.Cells) != initial.Width*initial.Height {
			t.Fatalf("step %d cells len = %d, want %d", i, len(state.Cells), initial.Width*initial.Height)
		}
	}
}

func TestWebSocketStateDiscardedOnDisconnect(t *testing.T) {
	env := newTestEnv(t)
	conn := dial(t, env.wsURL, nil)
	readState(t, conn)

	sendRequest(t, conn, model.Request{Type: model.MessageTypeSetPattern, Pattern: "glider"})
	readState(t, conn)
	sendRequest(t, conn, model.Request{Type: model.MessageTypeStep})
	if state := readState(t, conn); state.Generation != 1 {
		t.Fatalf("generation before close = %d, want 1", state.Generation)
	}

	if err := conn.Close(); err != nil {
		t.Fatalf("close first connection: %v", err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for {
		if _, err := env.repo.Get("conn-1"); errors.Is(err, repository.ErrSimulationNotFound) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("simulation state for conn-1 was not deleted after disconnect")
		}
		time.Sleep(10 * time.Millisecond)
	}

	fresh := dial(t, env.wsURL, nil)
	state := readState(t, fresh)
	if state.Generation != 0 {
		t.Errorf("fresh connection generation = %d, want 0", state.Generation)
	}
	if state.Pattern != "random" {
		t.Errorf("fresh connection pattern = %q, want random", state.Pattern)
	}
	if state.Width != 60 || state.Height != 60 {
		t.Errorf("fresh connection size = %dx%d, want 60x60", state.Width, state.Height)
	}
	if len(state.Cells) != 3600 {
		t.Errorf("fresh connection cells len = %d, want 3600", len(state.Cells))
	}
}

func TestWebSocketOriginValidation(t *testing.T) {
	env := newTestEnv(t)

	evilHeader := http.Header{"Origin": []string{"http://evil.example"}}
	conn, resp, err := websocket.DefaultDialer.Dial(env.wsURL, evilHeader)
	if err == nil {
		_ = conn.Close()
		t.Fatal("dial with disallowed origin succeeded, want rejection")
	}
	if resp == nil || resp.StatusCode != http.StatusForbidden {
		status := 0
		if resp != nil {
			status = resp.StatusCode
		}
		t.Errorf("disallowed origin status = %d, want 403", status)
	}

	sameOriginHeader := http.Header{"Origin": []string{env.server.URL}}
	allowed := dial(t, env.wsURL, sameOriginHeader)
	state := readState(t, allowed)
	if state.Type != model.MessageTypeState {
		t.Errorf("allowed origin frame type = %q, want state", state.Type)
	}
}
