// Package candidate holds a solution written under interview pressure. It fails one test.
package candidate

type cell struct{ row, column int }

var moves = [4]cell{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

// StepsToGoal returns the fewest steps from the top-left to the bottom-right cell, or -1.
func StepsToGoal(grid []string) int {
	height := len(grid)
	if height == 0 || len(grid[0]) == 0 {
		return -1
	}
	width := len(grid[0])
	goal := cell{height - 1, width - 1}
	if grid[0][0] == '#' || grid[goal.row][goal.column] == '#' {
		return -1
	}
	steps := map[cell]int{{0, 0}: 0}
	queue := []cell{{0, 0}}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if current == goal {
			return steps[current]
		}
		for _, move := range moves {
			next := cell{current.row + move.row, current.column + move.column}
			if next.row < 0 || next.row >= height || next.column < 0 || next.column >= height {
				continue
			}
			if _, seen := steps[next]; seen || grid[next.row][next.column] == '#' {
				continue
			}
			steps[next] = steps[current] + 1
			queue = append(queue, next)
		}
	}
	return -1
}
