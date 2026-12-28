package service

import (
	"errors"
	"testing"

	"github.com/kiryalovik/goaifactory/internal/model"
	"github.com/kiryalovik/goaifactory/internal/repository"
)

func newTestGameService(t *testing.T) (*GameService, *repository.InMemorySimulationRepository) {
	t.Helper()
	repo := repository.NewInMemorySimulationRepository(discardLogger())
	return NewGameService(repo, discardLogger()), repo
}

func TestCreateSimulationDefaults(t *testing.T) {
	svc, repo := newTestGameService(t)

	sim, err := svc.CreateSimulation("conn-1")
	if err != nil {
		t.Fatalf("CreateSimulation: %v", err)
	}

	if sim.ID != "conn-1" {
		t.Errorf("ID = %q, want conn-1", sim.ID)
	}
	if sim.Rule.Code != "B3/S23" || sim.Rule.Name != "Conway's Life" {
		t.Errorf("rule = %+v, want Conway's Life (B3/S23)", sim.Rule)
	}
	if sim.Border != model.BorderToroid {
		t.Errorf("border = %q, want toroid", sim.Border)
	}
	if sim.Pattern != RandomPatternKey {
		t.Errorf("pattern = %q, want random", sim.Pattern)
	}
	if sim.Generation != 0 {
		t.Errorf("generation = %d, want 0", sim.Generation)
	}
	if sim.Grid.Width != 60 || sim.Grid.Height != 60 {
		t.Errorf("grid = %dx%d, want 60x60", sim.Grid.Width, sim.Grid.Height)
	}
	if len(sim.Grid.Cells) != 3600 {
		t.Errorf("cell count = %d, want 3600", len(sim.Grid.Cells))
	}

	density := float64(countAlive(sim.Grid)) / float64(len(sim.Grid.Cells))
	t.Logf("initial random density = %.4f", density)
	if density < 0.2 || density > 0.4 {
		t.Errorf("initial density = %.4f, want around 0.3", density)
	}

	stored, err := repo.Get("conn-1")
	if err != nil {
		t.Fatalf("repo.Get after create: %v", err)
	}
	if len(stored.Grid.Cells) != len(sim.Grid.Cells) {
		t.Error("stored simulation cell count mismatch")
	}
}

func TestControlSemanticsGenerationResetAndContinuation(t *testing.T) {
	svc, _ := newTestGameService(t)
	const id = "conn-semantics"

	if _, err := svc.CreateSimulation(id); err != nil {
		t.Fatalf("CreateSimulation: %v", err)
	}

	// Rule and border changes apply immediately, generation continues.
	sim, err := svc.Step(id)
	if err != nil {
		t.Fatalf("Step 1: %v", err)
	}
	if sim.Generation != 1 {
		t.Fatalf("generation after step 1 = %d, want 1", sim.Generation)
	}

	sim, err = svc.Step(id)
	if err != nil {
		t.Fatalf("Step 2: %v", err)
	}
	if sim.Generation != 2 {
		t.Fatalf("generation after step 2 = %d, want 2", sim.Generation)
	}

	sim, err = svc.SetRule(id, "HighLife")
	if err != nil {
		t.Fatalf("SetRule: %v", err)
	}
	if sim.Rule.Code != "B36/S23" || sim.Rule.Name != "HighLife" {
		t.Errorf("rule after SetRule = %+v", sim.Rule)
	}
	if sim.Generation != 2 {
		t.Errorf("generation after SetRule = %d, want 2 (continues)", sim.Generation)
	}

	sim, err = svc.SetBorder(id, model.BorderDeath)
	if err != nil {
		t.Fatalf("SetBorder: %v", err)
	}
	if sim.Border != model.BorderDeath {
		t.Errorf("border after SetBorder = %q, want death", sim.Border)
	}
	if sim.Generation != 2 {
		t.Errorf("generation after SetBorder = %d, want 2 (continues)", sim.Generation)
	}

	sim, err = svc.Step(id)
	if err != nil {
		t.Fatalf("Step 3: %v", err)
	}
	if sim.Generation != 3 {
		t.Errorf("generation after step 3 = %d, want 3", sim.Generation)
	}

	// Pattern change replaces the field, resets generation, and keeps size/rule/border.
	sim, err = svc.SetPattern(id, "glider")
	if err != nil {
		t.Fatalf("SetPattern: %v", err)
	}
	if sim.Pattern != "glider" {
		t.Errorf("pattern after SetPattern = %q, want glider", sim.Pattern)
	}
	if sim.Generation != 0 {
		t.Errorf("generation after SetPattern = %d, want 0 (reset)", sim.Generation)
	}
	if sim.Rule.Code != "B36/S23" || sim.Border != model.BorderDeath {
		t.Errorf("SetPattern changed rule/border: %+v %q", sim.Rule, sim.Border)
	}
	if sim.Grid.Width != 60 || sim.Grid.Height != 60 {
		t.Errorf("SetPattern changed grid size: %dx%d", sim.Grid.Width, sim.Grid.Height)
	}
	if alive := countAlive(sim.Grid); alive != 5 {
		t.Errorf("glider alive count = %d, want 5", alive)
	}

	stepSim, err := svc.Step(id)
	if err != nil {
		t.Fatalf("Step after pattern: %v", err)
	}
	if stepSim.Generation != 1 {
		t.Errorf("generation after step following pattern reset = %d, want 1", stepSim.Generation)
	}

	// Size change resizes and refills with current pattern, resets generation.
	sim, err = svc.SetSize(id, 20, 20)
	if err != nil {
		t.Fatalf("SetSize: %v", err)
	}
	if sim.Grid.Width != 20 || sim.Grid.Height != 20 {
		t.Errorf("grid after SetSize = %dx%d, want 20x20", sim.Grid.Width, sim.Grid.Height)
	}
	if sim.Generation != 0 {
		t.Errorf("generation after SetSize = %d, want 0 (reset)", sim.Generation)
	}
	if sim.Pattern != "glider" {
		t.Errorf("pattern after SetSize = %q, want glider preserved", sim.Pattern)
	}
	if sim.Rule.Code != "B36/S23" || sim.Border != model.BorderDeath {
		t.Errorf("SetSize changed rule/border: %+v %q", sim.Rule, sim.Border)
	}
	if alive := countAlive(sim.Grid); alive != 5 {
		t.Errorf("glider alive count after size change = %d, want 5", alive)
	}
	// 20x20 glider offset is floor((20-3)/2) = 8.
	for _, cell := range [][2]int{{9, 8}, {10, 9}, {8, 10}, {9, 10}, {10, 10}} {
		if sim.Grid.At(cell[0], cell[1]) != model.CellAlive {
			t.Errorf("glider cell (%d,%d) should be alive after resize", cell[0], cell[1])
		}
	}
}

func TestSetSizeWithRandomPatternRefills(t *testing.T) {
	svc, _ := newTestGameService(t)
	const id = "conn-size-random"
	if _, err := svc.CreateSimulation(id); err != nil {
		t.Fatalf("CreateSimulation: %v", err)
	}

	sim, err := svc.SetSize(id, 30, 40)
	if err != nil {
		t.Fatalf("SetSize: %v", err)
	}
	if sim.Grid.Width != 30 || sim.Grid.Height != 40 {
		t.Errorf("grid = %dx%d, want 30x40", sim.Grid.Width, sim.Grid.Height)
	}
	if sim.Pattern != RandomPatternKey {
		t.Errorf("pattern = %q, want random", sim.Pattern)
	}
	if sim.Generation != 0 {
		t.Errorf("generation = %d, want 0", sim.Generation)
	}
	density := float64(countAlive(sim.Grid)) / float64(len(sim.Grid.Cells))
	if density < 0.2 || density > 0.4 {
		t.Errorf("random refill density = %.4f, want around 0.3", density)
	}
}

func TestSetRuleByNameAndErrors(t *testing.T) {
	svc, _ := newTestGameService(t)
	const id = "conn-rule"
	if _, err := svc.CreateSimulation(id); err != nil {
		t.Fatalf("CreateSimulation: %v", err)
	}

	sim, err := svc.SetRule(id, "Seeds")
	if err != nil {
		t.Fatalf("SetRule by name: %v", err)
	}
	if sim.Rule.Code != "B2/S" {
		t.Errorf("rule code = %q, want B2/S", sim.Rule.Code)
	}

	if _, err := svc.SetRule(id, "B0/S0"); !errors.Is(err, ErrUnknownRule) {
		t.Errorf("SetRule unknown error = %v, want ErrUnknownRule", err)
	}
	if _, err := svc.SetBorder(id, model.Border("invalid")); err == nil {
		t.Error("SetBorder invalid error = nil, want error")
	}
	if _, err := svc.SetSize(id, 1, 1); !errors.Is(err, ErrInvalidSize) {
		t.Errorf("SetSize too small error = %v, want ErrInvalidSize", err)
	}
	if _, err := svc.SetSize(id, model.MaxFieldSize+1, 10); !errors.Is(err, ErrInvalidSize) {
		t.Errorf("SetSize too large error = %v, want ErrInvalidSize", err)
	}
	if _, err := svc.SetPattern(id, "unknown"); !errors.Is(err, ErrUnknownPattern) {
		t.Errorf("SetPattern unknown error = %v, want ErrUnknownPattern", err)
	}

	// Failed controls must not mutate state.
	stateAfter, err := svc.Step(id)
	if err != nil {
		t.Fatalf("Step after failures: %v", err)
	}
	if stateAfter.Rule.Code != "B2/S" || stateAfter.Grid.Width != 60 {
		t.Errorf("failed controls mutated state: rule=%q width=%d", stateAfter.Rule.Code, stateAfter.Grid.Width)
	}
}

func TestStepAndDeleteErrors(t *testing.T) {
	svc, repo := newTestGameService(t)

	if _, err := svc.Step("missing"); !errors.Is(err, repository.ErrSimulationNotFound) {
		t.Errorf("Step missing error = %v, want ErrSimulationNotFound", err)
	}

	const id = "conn-delete"
	if _, err := svc.CreateSimulation(id); err != nil {
		t.Fatalf("CreateSimulation: %v", err)
	}
	if err := svc.DeleteSimulation(id); err != nil {
		t.Fatalf("DeleteSimulation: %v", err)
	}
	if _, err := repo.Get(id); !errors.Is(err, repository.ErrSimulationNotFound) {
		t.Errorf("repo.Get after delete error = %v, want ErrSimulationNotFound", err)
	}
	if err := svc.DeleteSimulation(id); !errors.Is(err, repository.ErrSimulationNotFound) {
		t.Errorf("second DeleteSimulation error = %v, want ErrSimulationNotFound", err)
	}
}
