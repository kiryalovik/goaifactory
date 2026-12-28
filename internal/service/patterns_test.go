package service

import (
	"errors"
	"math"
	"math/rand"
	"testing"

	"github.com/kiryalovik/goaifactory/internal/model"
)

func TestPatternCatalog(t *testing.T) {
	catalog := PatternCatalog()
	if len(catalog) != 6 {
		t.Fatalf("len(PatternCatalog()) = %d, want 6", len(catalog))
	}

	wantKeys := map[string]bool{
		"glider":         true,
		"gosper":         true,
		"pulsar":         true,
		"lwss":           true,
		"pentadecathlon": true,
		"rpentomino":     true,
	}
	seen := map[string]bool{}
	for _, pattern := range catalog {
		t.Logf("checking pattern %s (%s)", pattern.Key, pattern.Name)
		if err := pattern.Validate(); err != nil {
			t.Errorf("pattern %+v invalid: %v", pattern, err)
		}
		if !wantKeys[pattern.Key] {
			t.Errorf("unexpected pattern key %q", pattern.Key)
		}
		if seen[pattern.Key] {
			t.Errorf("duplicate pattern key %q", pattern.Key)
		}
		seen[pattern.Key] = true
	}
	for key := range wantKeys {
		if !seen[key] {
			t.Errorf("pattern catalog missing key %q", key)
		}
	}

	// Returned catalog must not share row slices with internal catalog.
	catalog[0].Rows[0] = "XXX"
	again := PatternCatalog()
	if again[0].Rows[0] == "XXX" {
		t.Error("PatternCatalog returned shared row slice")
	}
}

func TestPatternLookupAndValidation(t *testing.T) {
	if pattern, ok := PatternByKey("glider"); !ok || pattern.Name != "Glider" {
		t.Errorf("PatternByKey(glider) = %+v, %v", pattern, ok)
	}
	if _, ok := PatternByKey("random"); ok {
		t.Error("PatternByKey(random) should not return a preset")
	}
	if err := ValidatePatternKey(RandomPatternKey); err != nil {
		t.Errorf("ValidatePatternKey(random) = %v, want nil", err)
	}
	if err := ValidatePatternKey("glider"); err != nil {
		t.Errorf("ValidatePatternKey(glider) = %v, want nil", err)
	}
	if err := ValidatePatternKey("missing"); !errors.Is(err, ErrUnknownPattern) {
		t.Errorf("ValidatePatternKey(missing) = %v, want ErrUnknownPattern", err)
	}
	if got := PatternName("random"); got != "Random (~30%)" {
		t.Errorf("PatternName(random) = %q", got)
	}
	if got := PatternName("glider"); got != "Glider" {
		t.Errorf("PatternName(glider) = %q", got)
	}
}

func TestStampCentered(t *testing.T) {
	t.Log("stamping glider centered on 7x7 grid")
	pattern, ok := PatternByKey("glider")
	if !ok {
		t.Fatal("glider pattern missing")
	}

	grid := Stamp(7, 7, pattern)
	wantRows := []string{
		".......",
		".......",
		"...O...",
		"....O..",
		"..OOO..",
		".......",
		".......",
	}
	assertRows(t, grid, wantRows)

	alive := countAlive(grid)
	if alive != 5 {
		t.Errorf("glider alive count = %d, want 5", alive)
	}
}

func TestStampClipsOutOfBounds(t *testing.T) {
	pattern, ok := PatternByKey("glider")
	if !ok {
		t.Fatal("glider pattern missing")
	}

	grid := Stamp(2, 2, pattern)
	if grid.Width != 2 || grid.Height != 2 {
		t.Fatalf("stamped grid = %dx%d, want 2x2", grid.Width, grid.Height)
	}
	// Offset is effectively (-1,-1): visible cells are (1,0),(0,1),(1,1).
	if grid.At(1, 0) != model.CellAlive || grid.At(0, 1) != model.CellAlive || grid.At(1, 1) != model.CellAlive {
		t.Errorf("clipped glider cells mismatch: %v", grid.Cells)
	}
	if alive := countAlive(grid); alive != 3 {
		t.Errorf("clipped glider alive count = %d, want 3", alive)
	}
}

func TestRandomFillDeterministic(t *testing.T) {
	allAlive := randomFillWith(3, 2, func() float64 { return 0.0 })
	if alive := countAlive(allAlive); alive != 6 {
		t.Errorf("all alive fill count = %d, want 6", alive)
	}

	allDead := randomFillWith(3, 2, func() float64 { return 0.3 })
	if alive := countAlive(allDead); alive != 0 {
		t.Errorf("threshold fill count = %d, want 0 (strictly less than 0.3)", alive)
	}
}

func TestRandomFillDensity(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	grid := randomFillWith(100, 100, rng.Float64)
	if grid.Width != 100 || grid.Height != 100 || len(grid.Cells) != 10000 {
		t.Fatalf("grid shape = %dx%d len=%d, want 100x100 len=10000", grid.Width, grid.Height, len(grid.Cells))
	}
	density := float64(countAlive(grid)) / float64(len(grid.Cells))
	t.Logf("random fill density = %.4f", density)
	if math.Abs(density-RandomFillDensity) > 0.03 {
		t.Errorf("random fill density = %.4f, want ~%.2f ±0.03", density, RandomFillDensity)
	}
}

func TestFillGrid(t *testing.T) {
	grid, err := FillGrid(20, 20, "glider")
	if err != nil {
		t.Fatalf("FillGrid(glider): %v", err)
	}
	if alive := countAlive(grid); alive != 5 {
		t.Errorf("glider fill alive = %d, want 5", alive)
	}

	randomGrid, err := FillGrid(20, 20, RandomPatternKey)
	if err != nil {
		t.Fatalf("FillGrid(random): %v", err)
	}
	if len(randomGrid.Cells) != 400 {
		t.Errorf("random grid cell count = %d, want 400", len(randomGrid.Cells))
	}

	if _, err := FillGrid(20, 20, "unknown"); !errors.Is(err, ErrUnknownPattern) {
		t.Errorf("FillGrid(unknown) error = %v, want ErrUnknownPattern", err)
	}
}

func countAlive(grid model.Grid) int {
	count := 0
	for _, cell := range grid.Cells {
		if cell == model.CellAlive {
			count++
		}
	}
	return count
}
