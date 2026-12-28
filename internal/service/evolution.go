package service

import (
	"log/slog"

	"github.com/kiryalovik/goaifactory/internal/model"
)

// Next computes the next generation of the grid using the given rule and border mode.
func Next(grid model.Grid, rule RuleSet, border model.Border) model.Grid {
	next := model.NewGrid(grid.Width, grid.Height)

	for y := 0; y < grid.Height; y++ {
		for x := 0; x < grid.Width; x++ {
			neighbors := countNeighbors(grid, x, y, border)
			idx := y*grid.Width + x
			alive := grid.Cells[idx] == model.CellAlive

			if alive {
				if rule.Survive[neighbors] {
					next.Cells[idx] = model.CellAlive
				}
			} else if rule.Birth[neighbors] {
				next.Cells[idx] = model.CellAlive
			}
		}
	}

	slog.Default().Debug("[service] evolution computed",
		"width", grid.Width,
		"height", grid.Height,
		"border", border,
	)
	return next
}

func countNeighbors(grid model.Grid, x, y int, border model.Border) int {
	count := 0
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}

			nx := x + dx
			ny := y + dy

			switch border {
			case model.BorderToroid:
				if nx < 0 {
					nx += grid.Width
				} else if nx >= grid.Width {
					nx -= grid.Width
				}
				if ny < 0 {
					ny += grid.Height
				} else if ny >= grid.Height {
					ny -= grid.Height
				}
				if grid.Cells[ny*grid.Width+nx] == model.CellAlive {
					count++
				}
			default:
				if nx < 0 || ny < 0 || nx >= grid.Width || ny >= grid.Height {
					continue
				}
				if grid.Cells[ny*grid.Width+nx] == model.CellAlive {
					count++
				}
			}
		}
	}
	return count
}
