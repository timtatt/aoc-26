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
	fmt.Printf("Result: %d\n", res)
}

func TestDay2_Example(t *testing.T) {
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
