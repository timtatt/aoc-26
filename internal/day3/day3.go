package day3

import (
	"math"
	"strings"
)

type Grid struct {
	grid string
	size int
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
	// add 1 to gridLen for linebreak
	idx := y*(g.size+1) + x

	return g.grid[idx] == '#'
}
