package repository

import (
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"

	"github.com/kiryalovik/goaifactory/internal/model"
)

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelError}))
}

func newTestSimulation(id string) model.Simulation {
	grid := model.NewGrid(5, 5)
	grid.Cells[0] = model.CellAlive
	return model.Simulation{
		ID:         id,
		Grid:       grid,
		Rule:       model.Rule{Name: "Conway's Life", Code: "B3/S23"},
		Border:     model.BorderToroid,
		Pattern:    "random",
		Generation: 0,
	}
}

func TestInMemorySimulationRepositoryLifecycle(t *testing.T) {
	repo := NewInMemorySimulationRepository(testLogger())
	sim := newTestSimulation("conn-1")

	created, err := repo.Create(sim)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID != "conn-1" {
		t.Errorf("created ID = %q", created.ID)
	}

	// Copy-on-create: mutating original must not change stored state.
	sim.Grid.Cells[0] = model.CellDead
	stored, err := repo.Get("conn-1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if stored.Grid.Cells[0] != model.CellAlive {
		t.Error("repository stored shared slice from Create input")
	}

	// Copy-on-read: mutating returned value must not change stored state.
	stored.Grid.Cells[0] = model.CellDead
	again, err := repo.Get("conn-1")
	if err != nil {
		t.Fatalf("Get second: %v", err)
	}
	if again.Grid.Cells[0] != model.CellAlive {
		t.Error("repository returned shared slice from Get")
	}

	// Duplicate create rejected.
	if _, err := repo.Create(sim); !errors.Is(err, ErrSimulationAlreadyExists) {
		t.Errorf("duplicate Create error = %v, want ErrSimulationAlreadyExists", err)
	}

	// Update persists new values.
	again.Generation = 7
	updated, err := repo.Update(again)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Generation != 7 {
		t.Errorf("updated generation = %d, want 7", updated.Generation)
	}
	reloaded, _ := repo.Get("conn-1")
	if reloaded.Generation != 7 {
		t.Errorf("reloaded generation = %d, want 7", reloaded.Generation)
	}

	// Delete removes the simulation.
	if err := repo.Delete("conn-1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := repo.Get("conn-1"); !errors.Is(err, ErrSimulationNotFound) {
		t.Errorf("Get after delete error = %v, want ErrSimulationNotFound", err)
	}
	if err := repo.Delete("conn-1"); !errors.Is(err, ErrSimulationNotFound) {
		t.Errorf("second Delete error = %v, want ErrSimulationNotFound", err)
	}
	if _, err := repo.Update(newTestSimulation("conn-1")); !errors.Is(err, ErrSimulationNotFound) {
		t.Errorf("Update missing error = %v, want ErrSimulationNotFound", err)
	}
}

func TestInMemorySimulationRepositoryConcurrentAccess(t *testing.T) {
	repo := NewInMemorySimulationRepository(testLogger())
	for i := 0; i < 8; i++ {
		sim := newTestSimulation("conn")
		sim.ID = sim.ID + string(rune('A'+i))
		if _, err := repo.Create(sim); err != nil {
			t.Fatalf("Create %d: %v", i, err)
		}
	}

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			id := "conn" + string(rune('A'+idx))
			for j := 0; j < 50; j++ {
				sim, err := repo.Get(id)
				if err != nil {
					t.Errorf("concurrent Get %s: %v", id, err)
					return
				}
				sim.Generation++
				if _, err := repo.Update(sim); err != nil {
					t.Errorf("concurrent Update %s: %v", id, err)
					return
				}
			}
		}(i)
	}
	wg.Wait()

	for i := 0; i < 8; i++ {
		id := "conn" + string(rune('A'+i))
		sim, err := repo.Get(id)
		if err != nil {
			t.Fatalf("final Get %s: %v", id, err)
		}
		if sim.Generation != 50 {
			t.Errorf("final generation %s = %d, want 50", id, sim.Generation)
		}
	}
}
