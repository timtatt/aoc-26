package day3

import (
	"math"
	"strings"
)

type Grid struct {
	grid string
	size int
}

func Day3Part2(input string) (int, error) {
	gridStr := strings.TrimSpace(input)

	grid := Grid{
		grid: gridStr,
		size: getGridSize(gridStr),
	}

	// we'll loop through the x and y coords
	// look for any grids to the bottom right of the point
	// no need to look left or above as these will be captured by previous checks if present

	squareCount := 0

	for x := range grid.size {
		for y := range grid.size {
			if grid.hasTree(x, y) {
				squareCount += grid.checkTreeGridWithRotation(x, y)
			}
		}
	}

	return squareCount, nil
}

func Day3Part1(input string) (int, error) {

	gridStr := strings.TrimSpace(input)

	grid := Grid{
		grid: gridStr,
		size: getGridSize(gridStr),
	}

	// we'll loop through the x and y coords
	// look for any grids to the bottom right of the point
	// no need to look left or above as these will be captured by previous checks if present

	squareCount := 0

	for x := range grid.size {
		for y := range grid.size {
			if grid.hasTree(x, y) {
				squareCount += grid.checkTreeGrid(x, y)
			}
		}
	}

	return squareCount, nil
}

func (g Grid) checkTreeGrid(x int, y int) int {
	// search count can only be as big as the smallest of the grid dist left over
	searchCount := math.Min(float64(g.size-x-1), float64(g.size-y-1))

	if searchCount == 0 {
		return 0
	}

	// how many tree squares did we find
	squareCount := 0
	for i := 1; i <= int(searchCount); i++ {
		// check right, check bottom, check bottom right
		if g.hasTree(x+i, y) && g.hasTree(x, y+i) && g.hasTree(x+i, y+i) {
			squareCount += 1
		}
	}

	return squareCount
}

func (g Grid) checkTreeGridWithRotation(x int, y int) int {
	squareCount := 0

	if x == g.size-1 || y == g.size-1 {
		// last row or col, no need to check
		return 0
	}

	// find any trees to the right and bottom of x, y
	// x2 and y2 are the positions of the right point of the square
	for y2 := y; y2 < g.size; y2++ {
		for x2 := x + 1; x2 < g.size; x2++ {
			if g.hasTree(x2, y2) {
				// tranform coords into the bottom right and bottom left corners of the grid
				dx, dy := x2-x, y2-y

				if g.hasTree(x2-dy, y2+dx) && g.hasTree(x-dy, y+dx) {
					squareCount += 1
				}
			}
		}
	}

	return squareCount
}

func getGridSize(grid string) int {
	// count the size of the grid from first row
	gridLen := 0
	for gridLen < len(grid) {
		if grid[gridLen] != '\n' {
			gridLen += 1
		} else {
			return gridLen
		}
	}

	panic("no line break found")
}

func (g Grid) hasTree(x int, y int) bool {
	if x < 0 || y < 0 || y >= g.size || x >= g.size {
		return false
	}

	// add 1 to gridLen for linebreak
	idx := y*(g.size+1) + x

	return g.grid[idx] == '#'
}
