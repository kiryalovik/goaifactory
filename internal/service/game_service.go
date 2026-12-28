package service

import (
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/kiryalovik/goaifactory/internal/model"
	"github.com/kiryalovik/goaifactory/internal/repository"
)

const (
	// DefaultWidth and DefaultHeight define the initial field size.
	DefaultWidth  = 60
	DefaultHeight = 60
	// DefaultRuleCode is Conway's Life.
	DefaultRuleCode = "B3/S23"
	// DefaultBorder is toroidal wrapping.
	DefaultBorder = model.BorderToroid
)

// ErrInvalidSize is returned when requested field dimensions are out of bounds.
var ErrInvalidSize = errors.New("invalid field size")

// GameService orchestrates per-connection Game of Life simulations.
type GameService struct {
	repo   repository.SimulationRepository
	logger *slog.Logger
	mu     sync.Mutex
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

// CreateSimulation creates a fresh simulation with defaults for a connection.
func (s *GameService) CreateSimulation(connectionID string) (model.Simulation, error) {
	s.logger.Debug("[service] creating simulation", "connection_id", connectionID)

	rule, ok := RuleByCode(DefaultRuleCode)
	if !ok {
		return model.Simulation{}, fmt.Errorf("default rule %q missing from catalog", DefaultRuleCode)
	}

	grid, err := FillGrid(DefaultWidth, DefaultHeight, RandomPatternKey)
	if err != nil {
		return model.Simulation{}, fmt.Errorf("create initial grid: %w", err)
	}

	sim := model.Simulation{
		ID:         connectionID,
		Grid:       grid,
		Rule:       rule,
		Border:     DefaultBorder,
		Pattern:    RandomPatternKey,
		Generation: 0,
	}
	if err := sim.Validate(); err != nil {
		return model.Simulation{}, fmt.Errorf("validate initial simulation: %w", err)
	}

	saved, err := s.repo.Create(sim)
	if err != nil {
		return model.Simulation{}, fmt.Errorf("create simulation %q: %w", connectionID, err)
	}

	s.logger.Info("[service] simulation created",
		"connection_id", connectionID,
		"width", saved.Grid.Width,
		"height", saved.Grid.Height,
		"rule", saved.Rule.Code,
		"border", saved.Border,
		"pattern", saved.Pattern,
	)
	return saved, nil
}

// Step advances the simulation by one generation.
func (s *GameService) Step(connectionID string) (model.Simulation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	sim, err := s.repo.Get(connectionID)
	if err != nil {
		return model.Simulation{}, fmt.Errorf("step: load simulation %q: %w", connectionID, err)
	}

	ruleSet, err := ParseRuleCode(sim.Rule.Code)
	if err != nil {
		return model.Simulation{}, fmt.Errorf("step: parse rule %q: %w", sim.Rule.Code, err)
	}

	sim.Grid = Next(sim.Grid, ruleSet, sim.Border)
	sim.Generation++

	updated, err := s.repo.Update(sim)
	if err != nil {
		return model.Simulation{}, fmt.Errorf("step: update simulation %q: %w", connectionID, err)
	}

	s.logger.Debug("[service] simulation stepped",
		"connection_id", connectionID,
		"generation", updated.Generation,
		"rule", updated.Rule.Code,
		"border", updated.Border,
	)
	return updated, nil
}

// SetRule applies a rule immediately without resetting the generation.
func (s *GameService) SetRule(connectionID string, ruleIdentifier string) (model.Simulation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	rule, _, err := ResolveRule(ruleIdentifier)
	if err != nil {
		return model.Simulation{}, fmt.Errorf("set rule: %w", err)
	}

	sim, err := s.repo.Get(connectionID)
	if err != nil {
		return model.Simulation{}, fmt.Errorf("set rule: load simulation %q: %w", connectionID, err)
	}

	previous := sim.Rule.Code
	sim.Rule = rule

	updated, err := s.repo.Update(sim)
	if err != nil {
		return model.Simulation{}, fmt.Errorf("set rule: update simulation %q: %w", connectionID, err)
	}

	s.logger.Info("[service] rule changed",
		"connection_id", connectionID,
		"previous_rule", previous,
		"rule", updated.Rule.Code,
		"rule_name", updated.Rule.Name,
		"generation", updated.Generation,
	)
	return updated, nil
}

// SetBorder applies a border mode immediately without resetting the generation.
func (s *GameService) SetBorder(connectionID string, border model.Border) (model.Simulation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := border.Validate(); err != nil {
		return model.Simulation{}, fmt.Errorf("set border: %w", err)
	}

	sim, err := s.repo.Get(connectionID)
	if err != nil {
		return model.Simulation{}, fmt.Errorf("set border: load simulation %q: %w", connectionID, err)
	}

	previous := sim.Border
	sim.Border = border

	updated, err := s.repo.Update(sim)
	if err != nil {
		return model.Simulation{}, fmt.Errorf("set border: update simulation %q: %w", connectionID, err)
	}

	s.logger.Info("[service] border changed",
		"connection_id", connectionID,
		"previous_border", previous,
		"border", updated.Border,
		"generation", updated.Generation,
	)
	return updated, nil
}

// SetSize resizes the field, refills with the current pattern, and resets generation.
func (s *GameService) SetSize(connectionID string, width, height int) (model.Simulation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := validateFieldSize(width, height); err != nil {
		return model.Simulation{}, fmt.Errorf("set size: %w", err)
	}

	sim, err := s.repo.Get(connectionID)
	if err != nil {
		return model.Simulation{}, fmt.Errorf("set size: load simulation %q: %w", connectionID, err)
	}

	grid, err := FillGrid(width, height, sim.Pattern)
	if err != nil {
		return model.Simulation{}, fmt.Errorf("set size: refill pattern %q: %w", sim.Pattern, err)
	}

	previousWidth := sim.Grid.Width
	previousHeight := sim.Grid.Height
	previousGeneration := sim.Generation

	sim.Grid = grid
	sim.Generation = 0

	updated, err := s.repo.Update(sim)
	if err != nil {
		return model.Simulation{}, fmt.Errorf("set size: update simulation %q: %w", connectionID, err)
	}

	s.logger.Info("[service] field size changed",
		"connection_id", connectionID,
		"previous_width", previousWidth,
		"previous_height", previousHeight,
		"width", updated.Grid.Width,
		"height", updated.Grid.Height,
		"pattern", updated.Pattern,
		"previous_generation", previousGeneration,
		"generation", updated.Generation,
	)
	return updated, nil
}

// SetPattern replaces the field with the selected pattern and resets generation.
func (s *GameService) SetPattern(connectionID string, pattern string) (model.Simulation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := ValidatePatternKey(pattern); err != nil {
		return model.Simulation{}, fmt.Errorf("set pattern: %w", err)
	}

	sim, err := s.repo.Get(connectionID)
	if err != nil {
		return model.Simulation{}, fmt.Errorf("set pattern: load simulation %q: %w", connectionID, err)
	}

	grid, err := FillGrid(sim.Grid.Width, sim.Grid.Height, pattern)
	if err != nil {
		return model.Simulation{}, fmt.Errorf("set pattern: fill grid: %w", err)
	}

	previousPattern := sim.Pattern
	previousGeneration := sim.Generation

	sim.Pattern = pattern
	sim.Grid = grid
	sim.Generation = 0

	updated, err := s.repo.Update(sim)
	if err != nil {
		return model.Simulation{}, fmt.Errorf("set pattern: update simulation %q: %w", connectionID, err)
	}

	s.logger.Info("[service] pattern changed",
		"connection_id", connectionID,
		"previous_pattern", previousPattern,
		"pattern", updated.Pattern,
		"pattern_name", PatternName(updated.Pattern),
		"previous_generation", previousGeneration,
		"generation", updated.Generation,
	)
	return updated, nil
}

// DeleteSimulation discards a connection's simulation state.
func (s *GameService) DeleteSimulation(connectionID string) error {
	if err := s.repo.Delete(connectionID); err != nil {
		return fmt.Errorf("delete simulation %q: %w", connectionID, err)
	}
	s.logger.Debug("[service] simulation discarded", "connection_id", connectionID)
	return nil
}

func validateFieldSize(width, height int) error {
	if width < model.MinFieldSize || width > model.MaxFieldSize {
		return fmt.Errorf("width %d must be between %d and %d: %w", width, model.MinFieldSize, model.MaxFieldSize, ErrInvalidSize)
	}
	if height < model.MinFieldSize || height > model.MaxFieldSize {
		return fmt.Errorf("height %d must be between %d and %d: %w", height, model.MinFieldSize, model.MaxFieldSize, ErrInvalidSize)
	}
	return nil
}
