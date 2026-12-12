package day2

import (
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDay2(t *testing.T) {
	program, err := os.ReadFile("day2_input.txt")
	require.NoError(t, err)

	res, err := Day2Part1(string(program))
	require.NoError(t, err)

	fmt.Printf("Part 1: %d\n", res)
	assert.Equal(t, 3672, res)

	res2, err := Day2Part2(string(program))
	require.NoError(t, err)

	fmt.Printf("Part 2: %d\n", res2)
	assert.Equal(t, 5959, res2)
}

func TestRearranging(t *testing.T) {

	cases := []struct {
		program  string
		expected string
	}{
		{
			program:  "vrvbvg",
			expected: "rvvvbg",
		},
		{
			program:  "rybryb",
			expected: "rrbbyy",
		},
	}

	for _, tc := range cases {
		t.Run(tc.program, func(t *testing.T) {
			res, _ := rearrangeProgram(tc.program)
			assert.Equal(t, tc.expected, res)
		})
	}

}

func TestDay2Part2_Example(t *testing.T) {
	cases := []struct {
		program  string
		expected int
	}{
		{
			program:  "groovyyoyo",
			expected: 55,
		},
		{
			program:  "roygbvroygbvroygbv",
			expected: 103,
		},
	}

	for _, tc := range cases {
		t.Run(tc.program, func(t *testing.T) {
			res, err := Day2Part2(tc.program)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, res)
		})
	}

}

func TestDay2Part1_Example(t *testing.T) {
	cases := []struct {
		program  string
		expected int
	}{
		{
			program:  "obbvb",
			expected: 16,
		},
		{
			program:  "roygbv",
			expected: 11,
		},
		{
			program:  "vbgyor",
			expected: 30,
		},
		{
			program:  "vvvvvv",
			expected: 35,
		},
	}

	for _, tc := range cases {
		t.Run(tc.program, func(t *testing.T) {
			res, err := Day2Part1(tc.program)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, res)
		})
	}

}
