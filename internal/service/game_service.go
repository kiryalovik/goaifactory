package service

import (
	"errors"
	"log/slog"

	"github.com/kiryalovik/goaifactory/internal/model"
	"github.com/kiryalovik/goaifactory/internal/repository"
)

var errNotImplemented = errors.New("not implemented")

// GameService orchestrates per-connection Game of Life simulations.
type GameService struct {
	repo   repository.SimulationRepository
	logger *slog.Logger
}

// NewGameService creates a game service backed by the given repository.
func NewGameService(repo repository.SimulationRepository, logger *slog.Logger) *GameService {
	if logger == nil {
		logger = slog.Default()
	}
	return &GameService{
		repo:   repo,
		logger: logger,
	}
}

// CreateSimulation creates a fresh simulation for a connection.
func (s *GameService) CreateSimulation(connectionID string) (model.Simulation, error) {
	return model.Simulation{}, errNotImplemented
}

// Step advances the simulation by one generation.
func (s *GameService) Step(connectionID string) (model.Simulation, error) {
	return model.Simulation{}, errNotImplemented
}

// SetRule applies a rule immediately without resetting the generation.
func (s *GameService) SetRule(connectionID string, rule string) (model.Simulation, error) {
	return model.Simulation{}, errNotImplemented
}

// SetBorder applies a border mode immediately without resetting the generation.
func (s *GameService) SetBorder(connectionID string, border model.Border) (model.Simulation, error) {
	return model.Simulation{}, errNotImplemented
}

// SetSize resizes the field, refills with the current pattern, and resets generation.
func (s *GameService) SetSize(connectionID string, width, height int) (model.Simulation, error) {
	return model.Simulation{}, errNotImplemented
}

// SetPattern replaces the field with the selected pattern and resets generation.
func (s *GameService) SetPattern(connectionID string, pattern string) (model.Simulation, error) {
	return model.Simulation{}, errNotImplemented
}

// DeleteSimulation discards a connection's simulation state.
func (s *GameService) DeleteSimulation(connectionID string) error {
	return errNotImplemented
}
