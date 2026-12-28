package model

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Cell represents a single grid cell state. It uses int (not uint8) so that
// JSON encoding produces a numeric array instead of a base64 byte string.
type Cell int

const (
	CellDead  Cell = 0
	CellAlive Cell = 1
)

// Validate ensures the cell is either dead (0) or alive (1).
func (c Cell) Validate() error {
	if c != CellDead && c != CellAlive {
		return fmt.Errorf("invalid cell value %d: must be 0 or 1", c)
	}
	return nil
}

// Border describes how cells at grid edges are handled.
type Border string

const (
	BorderToroid Border = "toroid"
	BorderDeath  Border = "death"
)

// Validate ensures the border mode is supported.
func (b Border) Validate() error {
	switch b {
	case BorderToroid, BorderDeath:
		return nil
	default:
		return fmt.Errorf("invalid border %q: must be %q or %q", b, BorderToroid, BorderDeath)
	}
}

// Rule is a named cellular automaton rule in Bx/Sy notation.
type Rule struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

// Validate checks that the rule has a name and a syntactically valid B/S code.
func (r Rule) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("rule name must not be empty")
	}
	if err := ValidateRuleCode(r.Code); err != nil {
		return err
	}
	return nil
}

// ValidateRuleCode checks the B[0-8]*/S[0-8]* syntax.
func ValidateRuleCode(code string) error {
	parts := strings.Split(code, "/")
	if len(parts) != 2 {
		return fmt.Errorf("invalid rule code %q: expected B.../S... format", code)
	}
	if !strings.HasPrefix(parts[0], "B") || !strings.HasPrefix(parts[1], "S") {
		return fmt.Errorf("invalid rule code %q: expected B.../S... format", code)
	}
	if err := validateDigitSet(parts[0][1:], "birth"); err != nil {
		return fmt.Errorf("invalid rule code %q: %w", code, err)
	}
	if err := validateDigitSet(parts[1][1:], "survival"); err != nil {
		return fmt.Errorf("invalid rule code %q: %w", code, err)
	}
	return nil
}

func validateDigitSet(digits, label string) error {
	seen := [9]bool{}
	for _, r := range digits {
		if r < '0' || r > '8' {
			return fmt.Errorf("%s digit %q out of range 0-8", label, r)
		}
		idx := int(r - '0')
		if seen[idx] {
			return fmt.Errorf("duplicate %s digit %q", label, r)
		}
		seen[idx] = true
	}
	return nil
}

// Pattern is a named preset figure definition.
type Pattern struct {
	Key  string   `json:"key"`
	Name string   `json:"name"`
	Rows []string `json:"rows,omitempty"`
}

// Validate checks pattern metadata and row characters.
func (p Pattern) Validate() error {
	if strings.TrimSpace(p.Key) == "" {
		return errors.New("pattern key must not be empty")
	}
	if strings.TrimSpace(p.Name) == "" {
		return errors.New("pattern name must not be empty")
	}
	for y, row := range p.Rows {
		for x, ch := range row {
			if ch != '.' && ch != 'O' {
				return fmt.Errorf("invalid pattern cell %q at row %d col %d: must be '.' or 'O'", ch, y, x)
			}
		}
	}
	return nil
}

// Grid is a row-major rectangular field of cells.
type Grid struct {
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Cells  []Cell `json:"cells"`
}

// NewGrid creates an empty grid with the given dimensions.
func NewGrid(width, height int) Grid {
	return Grid{
		Width:  width,
		Height: height,
		Cells:  make([]Cell, width*height),
	}
}

// Validate ensures dimensions are positive and cells match dimensions.
func (g Grid) Validate() error {
	if g.Width <= 0 {
		return fmt.Errorf("grid width must be positive, got %d", g.Width)
	}
	if g.Height <= 0 {
		return fmt.Errorf("grid height must be positive, got %d", g.Height)
	}
	expected := g.Width * g.Height
	if len(g.Cells) != expected {
		return fmt.Errorf("grid has %d cells, expected %d for %dx%d", len(g.Cells), expected, g.Width, g.Height)
	}
	for i, c := range g.Cells {
		if err := c.Validate(); err != nil {
			return fmt.Errorf("grid cell %d: %w", i, err)
		}
	}
	return nil
}

// Clone returns a deep copy of the grid.
func (g Grid) Clone() Grid {
	return Grid{
		Width:  g.Width,
		Height: g.Height,
		Cells:  slices.Clone(g.Cells),
	}
}

// At returns the cell at (x, y); out-of-bounds coordinates are treated as dead.
func (g Grid) At(x, y int) Cell {
	if x < 0 || y < 0 || x >= g.Width || y >= g.Height {
		return CellDead
	}
	return g.Cells[y*g.Width+x]
}

// Simulation is the full per-connection simulation state.
type Simulation struct {
	ID         string
	Grid       Grid
	Rule       Rule
	Border     Border
	Pattern    string
	Generation int
}

// Validate checks all simulation fields.
func (s Simulation) Validate() error {
	if strings.TrimSpace(s.ID) == "" {
		return errors.New("simulation id must not be empty")
	}
	if err := s.Grid.Validate(); err != nil {
		return fmt.Errorf("simulation grid: %w", err)
	}
	if err := s.Rule.Validate(); err != nil {
		return fmt.Errorf("simulation rule: %w", err)
	}
	if err := s.Border.Validate(); err != nil {
		return fmt.Errorf("simulation border: %w", err)
	}
	if strings.TrimSpace(s.Pattern) == "" {
		return errors.New("simulation pattern must not be empty")
	}
	if s.Generation < 0 {
		return fmt.Errorf("simulation generation must not be negative, got %d", s.Generation)
	}
	return nil
}

// Clone returns a deep copy of the simulation.
func (s Simulation) Clone() Simulation {
	s.Grid = s.Grid.Clone()
	return s
}
