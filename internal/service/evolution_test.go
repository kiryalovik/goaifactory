package service

import (
	"io"
	"log/slog"
	"testing"

	"github.com/kiryalovik/goaifactory/internal/model"
)

func TestEvolutionAllRulesAndBorders(t *testing.T) {
	// Vertical blinker centered away from edges. Both border modes produce the
	// same neighbor counts for this configuration, while each rule has its own
	// expected next generation.
	inputRows := []string{
		".....",
		"..O..",
		"..O..",
		"..O..",
		".....",
	}

	tests := []struct {
		ruleCode string
		wantRows []string
	}{
		{
			ruleCode: "B3/S23",
			wantRows: []string{
				".....",
				".....",
				".OOO.",
				".....",
				".....",
			},
		},
		{
			ruleCode: "B36/S23",
			wantRows: []string{
				".....",
				".....",
				".OOO.",
				".....",
				".....",
			},
		},
		{
			ruleCode: "B3678/S34678",
			wantRows: []string{
				".....",
				".....",
				".O.O.",
				".....",
				".....",
			},
		},
		{
			ruleCode: "B2/S",
			wantRows: []string{
				".....",
				".O.O.",
				".....",
				".O.O.",
				".....",
			},
		},
		{
			ruleCode: "B3/S012345678",
			wantRows: []string{
				".....",
				"..O..",
				".OOO.",
				"..O..",
				".....",
			},
		},
		{
			ruleCode: "B1357/S1357",
			wantRows: []string{
				".OOO.",
				"..O..",
				".O.O.",
				"..O..",
				".OOO.",
			},
		},
	}

	borders := []model.Border{model.BorderToroid, model.BorderDeath}

	for _, tc := range tests {
		for _, border := range borders {
			name := tc.ruleCode + "/" + string(border)
			t.Run(name, func(t *testing.T) {
				t.Logf("evolving rule=%s border=%s", tc.ruleCode, border)
				ruleSet, err := ParseRuleCode(tc.ruleCode)
				if err != nil {
					t.Fatalf("ParseRuleCode(%q): %v", tc.ruleCode, err)
				}
				got := Next(gridFromRows(t, inputRows), ruleSet, border)
				assertRows(t, got, tc.wantRows)
			})
		}
	}
}

func TestEvolutionToroidVsDeathBorders(t *testing.T) {
	ruleSet, err := ParseRuleCode("B3/S23")
	if err != nil {
		t.Fatalf("ParseRuleCode: %v", err)
	}

	input := gridFromRows(t, []string{
		"O..O",
		"....",
		"....",
		"O...",
	})

	toroid := Next(input, ruleSet, model.BorderToroid)
	// Corner cell (0,0) has two wrapped neighbors (3,0) and (0,3) and survives.
	if toroid.At(0, 0) != model.CellAlive {
		t.Error("toroid: cell (0,0) should survive via wrapped neighbors")
	}
	// Dead corner (3,3) has three wrapped neighbors and is born.
	if toroid.At(3, 3) != model.CellAlive {
		t.Error("toroid: dead cell (3,3) should be born from wrapped neighbors")
	}

	death := Next(input, ruleSet, model.BorderDeath)
	if death.At(0, 0) != model.CellDead {
		t.Error("death: cell (0,0) should die with zero in-bounds neighbors")
	}
	if death.At(3, 3) != model.CellDead {
		t.Error("death: cell (3,3) should stay dead with zero in-bounds neighbors")
	}
}

func TestEvolutionHighLifeSixNeighborBirth(t *testing.T) {
	highLife, err := ParseRuleCode("B36/S23")
	if err != nil {
		t.Fatalf("ParseRuleCode HighLife: %v", err)
	}
	conway, err := ParseRuleCode("B3/S23")
	if err != nil {
		t.Fatalf("ParseRuleCode Conway: %v", err)
	}

	// Dead center (2,2) has exactly six live neighbors: (1,1),(2,1),(3,1),
	// (1,2),(2,3),(3,3).
	input := gridFromRows(t, []string{
		".....",
		".OOO.",
		".O...",
		"..OO.",
		".....",
	})

	if next := Next(input, highLife, model.BorderDeath); next.At(2, 2) != model.CellAlive {
		t.Error("HighLife: dead cell with 6 neighbors should be born")
	}
	if next := Next(input, conway, model.BorderDeath); next.At(2, 2) != model.CellDead {
		t.Error("Conway: dead cell with 6 neighbors should stay dead")
	}
}

func TestEvolutionSingleCellDiesForConway(t *testing.T) {
	ruleSet, _ := ParseRuleCode("B3/S23")
	input := gridFromRows(t, []string{
		".....",
		".....",
		"..O..",
		".....",
		".....",
	})
	next := Next(input, ruleSet, model.BorderDeath)
	for i, cell := range next.Cells {
		if cell != model.CellDead {
			t.Fatalf("single cell should die; cell %d is alive", i)
		}
	}
}

func gridFromRows(t *testing.T, rows []string) model.Grid {
	t.Helper()
	height := len(rows)
	if height == 0 {
		t.Fatal("gridFromRows requires at least one row")
	}
	width := 0
	for _, row := range rows {
		if len(row) > width {
			width = len(row)
		}
	}
	grid := model.NewGrid(width, height)
	for y, row := range rows {
		for x, ch := range row {
			switch ch {
			case 'O':
				grid.Cells[y*width+x] = model.CellAlive
			case '.':
			default:
				t.Fatalf("invalid test grid character %q at (%d,%d)", ch, x, y)
			}
		}
	}
	return grid
}

func assertRows(t *testing.T, grid model.Grid, wantRows []string) {
	t.Helper()
	want := gridFromRows(t, wantRows)
	if grid.Width != want.Width || grid.Height != want.Height {
		t.Fatalf("grid dimensions = %dx%d, want %dx%d", grid.Width, grid.Height, want.Width, want.Height)
	}
	for i := range want.Cells {
		if grid.Cells[i] != want.Cells[i] {
			t.Errorf("cell %d (%d,%d) = %d, want %d", i, i%grid.Width, i/grid.Width, grid.Cells[i], want.Cells[i])
		}
	}
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelError}))
}
