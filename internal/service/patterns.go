package service

import (
	"errors"
	"fmt"
	"log/slog"
	"math/rand"

	"github.com/kiryalovik/goaifactory/internal/model"
)

const (
	// RandomPatternKey selects a randomized initial field.
	RandomPatternKey = "random"
	// RandomFillDensity is the probability that a cell starts alive for random pattern.
	RandomFillDensity = 0.3
)

// ErrUnknownPattern is returned when a pattern key is not in the catalog.
var ErrUnknownPattern = errors.New("unknown pattern")

var presetPatterns = []model.Pattern{
	{
		Key:  "glider",
		Name: "Glider",
		Rows: []string{
			".O.",
			"..O",
			"OOO",
		},
	},
	{
		Key:  "gosper",
		Name: "Gosper Glider Gun",
		Rows: []string{
			"........................O...........",
			"......................O.O...........",
			"............OO......OO............OO",
			"...........O...O....OO............OO",
			"OO........O.....O...OO..............",
			"OO........O...O.OO....O.O...........",
			"..........O.....O.......O...........",
			"...........O...O.....................",
			"............OO.......................",
		},
	},
	{
		Key:  "pulsar",
		Name: "Pulsar",
		Rows: []string{
			"..OOO...OOO..",
			".............",
			"O....O.O....O",
			"O....O.O....O",
			"O....O.O....O",
			"..OOO...OOO..",
			".............",
			"..OOO...OOO..",
			"O....O.O....O",
			"O....O.O....O",
			"O....O.O....O",
			".............",
			"..OOO...OOO..",
		},
	},
	{
		Key:  "lwss",
		Name: "Lightweight Spaceship",
		Rows: []string{
			".O..O",
			"O....",
			"O...O",
			"OOOO.",
		},
	},
	{
		Key:  "pentadecathlon",
		Name: "Pentadecathlon",
		Rows: []string{
			".O.",
			"OOO",
			".O.",
			".O.",
			"OOO",
			".O.",
			".O.",
			"OOO",
			".O.",
		},
	},
	{
		Key:  "rpentomino",
		Name: "R-pentomino",
		Rows: []string{
			".OO",
			"OO.",
			".O.",
		},
	},
}

// PatternCatalog returns a copy of the preset pattern definitions.
func PatternCatalog() []model.Pattern {
	catalog := make([]model.Pattern, len(presetPatterns))
	for i, pattern := range presetPatterns {
		catalog[i] = model.Pattern{
			Key:  pattern.Key,
			Name: pattern.Name,
			Rows: append([]string(nil), pattern.Rows...),
		}
	}
	return catalog
}

// PatternByKey looks up a preset pattern by key.
func PatternByKey(key string) (model.Pattern, bool) {
	for _, pattern := range presetPatterns {
		if pattern.Key == key {
			return pattern, true
		}
	}
	return model.Pattern{}, false
}

// PatternName returns a display name for a pattern key (including random).
func PatternName(key string) string {
	if key == RandomPatternKey {
		return "Random (~30%)"
	}
	if pattern, ok := PatternByKey(key); ok {
		return pattern.Name
	}
	return key
}

// ValidatePatternKey checks that a pattern key is either random or a preset.
func ValidatePatternKey(key string) error {
	if key == RandomPatternKey {
		return nil
	}
	if _, ok := PatternByKey(key); ok {
		return nil
	}
	return fmt.Errorf("validate pattern %q: %w", key, ErrUnknownPattern)
}

// FillGrid builds a grid for the given pattern key at the requested dimensions.
func FillGrid(width, height int, patternKey string) (model.Grid, error) {
	if err := ValidatePatternKey(patternKey); err != nil {
		return model.Grid{}, err
	}
	if patternKey == RandomPatternKey {
		return RandomFill(width, height), nil
	}
	pattern, ok := PatternByKey(patternKey)
	if !ok {
		return model.Grid{}, fmt.Errorf("fill grid with pattern %q: %w", patternKey, ErrUnknownPattern)
	}
	return Stamp(width, height, pattern), nil
}

// Stamp centers a preset pattern on a new empty grid. Cells falling outside the
// grid bounds are clipped.
func Stamp(width, height int, pattern model.Pattern) model.Grid {
	grid := model.NewGrid(width, height)
	if len(pattern.Rows) == 0 {
		return grid
	}

	patternWidth := 0
	for _, row := range pattern.Rows {
		if len(row) > patternWidth {
			patternWidth = len(row)
		}
	}
	patternHeight := len(pattern.Rows)

	offsetX := floorHalf(width - patternWidth)
	offsetY := floorHalf(height - patternHeight)

	for y, row := range pattern.Rows {
		for x, ch := range row {
			if ch != 'O' {
				continue
			}
			cx := offsetX + x
			cy := offsetY + y
			if cx < 0 || cy < 0 || cx >= width || cy >= height {
				continue
			}
			grid.Cells[cy*width+cx] = model.CellAlive
		}
	}

	slog.Default().Debug("[service] pattern stamped",
		"pattern", pattern.Key,
		"width", width,
		"height", height,
		"offset_x", offsetX,
		"offset_y", offsetY,
	)
	return grid
}

// RandomFill creates a grid where each cell is alive with ~30% probability.
func RandomFill(width, height int) model.Grid {
	return randomFillWith(width, height, rand.Float64)
}

func randomFillWith(width, height int, nextFloat func() float64) model.Grid {
	grid := model.NewGrid(width, height)
	aliveCount := 0
	for i := range grid.Cells {
		if nextFloat() < RandomFillDensity {
			grid.Cells[i] = model.CellAlive
			aliveCount++
		}
	}
	slog.Default().Debug("[service] grid randomly filled",
		"width", width,
		"height", height,
		"density", RandomFillDensity,
		"alive", aliveCount,
	)
	return grid
}

func floorHalf(value int) int {
	if value >= 0 {
		return value / 2
	}
	return (value - 1) / 2
}
