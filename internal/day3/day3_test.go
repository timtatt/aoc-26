package day3

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDay3Part1_Input(t *testing.T) {

	input, err := os.ReadFile("day3_input.txt")
	require.NoError(t, err)

	res, err := Day3Part1(string(input))
	require.NoError(t, err)

	fmt.Printf("Part 1 Result: %d\n", res)
	assert.Equal(t, 334, res)

	res2, err := Day3Part2(string(input))
	require.NoError(t, err)

	fmt.Printf("Part 2 Result: %d\n", res2)
	assert.Equal(t, 1620, res2)

}

func TestDay3Part1_Sample(t *testing.T) {
	cases := []struct {
		input    string
		expected int
	}{
		{
			input: `
#...#
.....
.....
.....
#...#`,
			expected: 1,
		},
		{
			input: `
.#..#
.....
.....
.#..#
.....`,
			expected: 1,
		},
		{
			input: `
.....
.....
.##..
.##..
.....`,
			expected: 1,
		},
		{
			input: `
#.###
.##.#
##.##
.#.#.
.##.#`,
			expected: 1,
		},
		{
			input: `
#..#
.##.
.##.
#..#`,
			expected: 2,
		},
		{
			input: `
#...#
.....
..#.#
.....
#.#.#`,
			expected: 2,
		},
		{
			input: `
#...#..
.......
..#...#
.......
#...#..
.......
..#...#`,
			expected: 2,
		},
		{
			input: `
.##..
.##.#
.....
#.##.
..##.`,
			expected: 2,
		},
		{
			input: `
#.#.#
.....
#.#.#
.....
#.#.#`,
			expected: 5,
		},
		{
			input: `
#####
#####
#####
#####
#####`,
			expected: 30,
		},
	}

	for _, tc := range cases {
		testName := strings.ReplaceAll(tc.input, "\n", "")
		t.Run(testName, func(t *testing.T) {

			res, err := Day3Part1(tc.input)
			require.NoError(t, err)

			assert.Equal(t, tc.expected, res)

		})
	}

}

func TestHasTree(t *testing.T) {
	input := `
#...#
.....
.....
.....
#...#`

	cases := []struct {
		x        int
		y        int
		expected bool
	}{
		{
			x:        0,
			y:        0,
			expected: true,
		},
		{
			x:        1,
			y:        0,
			expected: false,
		},
		{
			x:        0,
			y:        4,
			expected: true,
		},
		{
			x:        4,
			y:        4,
			expected: true,
		},
	}

	grid := Grid{
		grid: strings.TrimSpace(input),
		size: 5,
	}

	for _, tc := range cases {
		t.Run("has tree in x y", func(t *testing.T) {

			assert.Equal(t, tc.expected, grid.hasTree(tc.x, tc.y))
		})
	}
}

func TestGetGridLen(t *testing.T) {
	assert.Equal(t, getGridSize("######\n"), 6)
	assert.Equal(t, getGridSize("#...#\n"), 5)
}

func TestDay3Part2_Sample(t *testing.T) {
	cases := []struct {
		input    string
		expected int
	}{
		{
			input: `
#...#
.....
.....
.....
#...#`,
			expected: 1,
		},
		{
			input: `
....#..
.......
#......
.......
......#
.......
..#....`,
			expected: 1,
		},
		{
			input: `
..#..
.....
#...#
.....
..#..`,
			expected: 1,
		},
		{
			input: `
.#...
....#
.....
#....
...#.`,
			expected: 1,
		},
		{
			input: `
#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`,
			expected: 6,
		},
		{
			input: `
..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`,
			expected: 6,
		},
		{
			input: `
#.###
.##.#
##.##
.#.#.
.##.#
`,
			expected: 5,
		},
		{
			input: `
#######
#######
#######
#######
#######
#######
#######`,
			expected: 196,
		},
	}

	for _, tc := range cases {
		testName := strings.ReplaceAll(tc.input, "\n", "")
		t.Run(testName, func(t *testing.T) {

			res, err := Day3Part2(tc.input)
			require.NoError(t, err)

			assert.Equal(t, tc.expected, res)

		})
	}

}
