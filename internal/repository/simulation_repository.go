package repository

import (
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/kiryalovik/goaifactory/internal/model"
)

// ErrSimulationNotFound is returned when a connection-keyed simulation is absent.
var ErrSimulationNotFound = errors.New("simulation not found")

// ErrSimulationAlreadyExists is returned when creating a duplicate connection key.
var ErrSimulationAlreadyExists = errors.New("simulation already exists")

// SimulationRepository provides concurrency-safe per-connection simulation state.
type SimulationRepository interface {
	Create(sim model.Simulation) (model.Simulation, error)
	Get(id string) (model.Simulation, error)
	Update(sim model.Simulation) (model.Simulation, error)
	Delete(id string) error
}

// InMemorySimulationRepository stores simulations in a mutex-guarded map.
type InMemorySimulationRepository struct {
	mu          sync.RWMutex
	simulations map[string]model.Simulation
	logger      *slog.Logger
}

// NewInMemorySimulationRepository creates an empty in-memory simulation store.
func NewInMemorySimulationRepository(logger *slog.Logger) *InMemorySimulationRepository {
	if logger == nil {
		logger = slog.Default()
	}
	return &InMemorySimulationRepository{
		simulations: make(map[string]model.Simulation),
		logger:      logger,
	}
}

// Create stores a new simulation keyed by its connection ID.
func (r *InMemorySimulationRepository) Create(sim model.Simulation) (model.Simulation, error) {
	if err := sim.Validate(); err != nil {
		return model.Simulation{}, fmt.Errorf("validate simulation for create: %w", err)
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.simulations[sim.ID]; exists {
		r.logger.Warn("[repository] simulation already exists", "connection_id", sim.ID)
		return model.Simulation{}, fmt.Errorf("create simulation %q: %w", sim.ID, ErrSimulationAlreadyExists)
	}

	stored := sim.Clone()
	r.simulations[stored.ID] = stored
	r.logger.Info("[repository] simulation created",
		"connection_id", stored.ID,
		"width", stored.Grid.Width,
		"height", stored.Grid.Height,
		"generation", stored.Generation,
	)
	return stored.Clone(), nil
}

// Get returns a copy of the simulation for the given connection ID.
func (r *InMemorySimulationRepository) Get(id string) (model.Simulation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	sim, ok := r.simulations[id]
	if !ok {
		r.logger.Warn("[repository] simulation not found on get", "connection_id", id)
		return model.Simulation{}, fmt.Errorf("get simulation %q: %w", id, ErrSimulationNotFound)
	}
	return sim.Clone(), nil
}

// Update replaces an existing simulation and returns a copy of the stored state.
func (r *InMemorySimulationRepository) Update(sim model.Simulation) (model.Simulation, error) {
	if err := sim.Validate(); err != nil {
		return model.Simulation{}, fmt.Errorf("validate simulation for update: %w", err)
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.simulations[sim.ID]; !ok {
		r.logger.Warn("[repository] simulation not found on update", "connection_id", sim.ID)
		return model.Simulation{}, fmt.Errorf("update simulation %q: %w", sim.ID, ErrSimulationNotFound)
	}

	stored := sim.Clone()
	r.simulations[stored.ID] = stored
	return stored.Clone(), nil
}

// Delete removes the simulation for the given connection ID.
func (r *InMemorySimulationRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.simulations[id]; !ok {
		r.logger.Warn("[repository] simulation not found on delete", "connection_id", id)
		return fmt.Errorf("delete simulation %q: %w", id, ErrSimulationNotFound)
	}

	delete(r.simulations, id)
	r.logger.Info("[repository] simulation deleted", "connection_id", id)
	return nil
}
