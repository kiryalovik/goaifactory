package model

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Protocol message types.
const (
	MessageTypeStep       = "step"
	MessageTypeSetRule    = "set_rule"
	MessageTypeSetBorder  = "set_border"
	MessageTypeSetSize    = "set_size"
	MessageTypeSetPattern = "set_pattern"

	MessageTypeState = "state"
	MessageTypeError = "error"
)

// Field size bounds accepted by set_size validation.
const (
	MinFieldSize = 4
	MaxFieldSize = 500
)

// Request is a client-to-server command frame.
type Request struct {
	Type    string `json:"type"`
	Rule    string `json:"rule,omitempty"`
	Border  string `json:"border,omitempty"`
	Width   int    `json:"width,omitempty"`
	Height  int    `json:"height,omitempty"`
	Pattern string `json:"pattern,omitempty"`
}

// Validate performs syntactic validation for the request type.
func (r Request) Validate() error {
	switch r.Type {
	case MessageTypeStep:
		return nil
	case MessageTypeSetRule:
		if strings.TrimSpace(r.Rule) == "" {
			return errors.New("rule is required for set_rule")
		}
		return nil
	case MessageTypeSetBorder:
		if strings.TrimSpace(r.Border) == "" {
			return errors.New("border is required for set_border")
		}
		return Border(r.Border).Validate()
	case MessageTypeSetSize:
		if r.Width == 0 && r.Height == 0 {
			return errors.New("width and height are required for set_size")
		}
		if r.Width < MinFieldSize || r.Width > MaxFieldSize {
			return fmt.Errorf("width must be between %d and %d, got %d", MinFieldSize, MaxFieldSize, r.Width)
		}
		if r.Height < MinFieldSize || r.Height > MaxFieldSize {
			return fmt.Errorf("height must be between %d and %d, got %d", MinFieldSize, MaxFieldSize, r.Height)
		}
		return nil
	case MessageTypeSetPattern:
		if strings.TrimSpace(r.Pattern) == "" {
			return errors.New("pattern is required for set_pattern")
		}
		return nil
	case "":
		return errors.New("message type is required")
	default:
		return fmt.Errorf("unknown message type %q", r.Type)
	}
}

// StateResponse is a server-to-client full simulation snapshot.
type StateResponse struct {
	Type       string `json:"type"`
	Rule       string `json:"rule"`
	Border     string `json:"border"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	Pattern    string `json:"pattern"`
	Generation int    `json:"generation"`
	Cells      []Cell `json:"cells"`
}

// NewStateResponse builds a state snapshot DTO from a simulation.
func NewStateResponse(sim Simulation) StateResponse {
	return StateResponse{
		Type:       MessageTypeState,
		Rule:       sim.Rule.Code,
		Border:     string(sim.Border),
		Width:      sim.Grid.Width,
		Height:     sim.Grid.Height,
		Pattern:    sim.Pattern,
		Generation: sim.Generation,
		Cells:      slices.Clone(sim.Grid.Cells),
	}
}

// ErrorResponse is a server-to-client structured error frame.
type ErrorResponse struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

// NewErrorResponse builds an error frame with the given message.
func NewErrorResponse(message string) ErrorResponse {
	return ErrorResponse{
		Type:    MessageTypeError,
		Message: message,
	}
}
