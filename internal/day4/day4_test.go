package day4

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDay4_Real(t *testing.T) {
	input, err := os.ReadFile("day4_input.txt")
	require.NoError(t, err)

	res := Day4Part1(strings.TrimSpace(string(input)))

	fmt.Printf("Part 1: %d\n", res)
	assert.Equal(t, 7971, res)

	res2 := Day4Part2(strings.TrimSpace(string(input)))
	fmt.Printf("Part 2: %d\n", res2)

}

func TestDay4_Examples(t *testing.T) {
	cases := []struct {
		input    string
		expected int
	}{
		{
			input:    "o??v???y",
			expected: 5,
		},
		{
			input:    "??bg?v??",
			expected: 4,
		},
		{
			input:    "??b?????",
			expected: 1,
		},
		{
			input:    "rgbrgbrgbr",
			expected: 3,
		},
		{
			input:    "?rv",
			expected: 2,
		},
		{
			input:    "???",
			expected: 1,
		},
		{
			input:    "rgrr",
			expected: 3,
		},
		{
			input:    "r?rrg",
			expected: 3,
		},
		{
			input:    "rro???g?g?????r???????g???yy?v?o???vb?g???y??v?or????r?o????????r??v?r",
			expected: 16,
		},
	}

	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			res := Day4Part1(tc.input)
			assert.Equal(t, tc.expected, res)
		})
	}

}

func TestFixBarcode(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{
			input:    "o??v???y",
			expected: "o?yv?",
		},
		{
			input:    "??bg?v??",
			expected: "?vbg",
		},
		{
			input:    "??b?????",
			expected: "b",
		},
		{
			input:    "rgbrgbrgbr",
			expected: "rgb",
		},
		{
			input:    "?rv",
			expected: "vr",
		},
		{
			input:    "???",
			expected: "r",
		},
		{
			input:    "rgrr",
			expected: "rgr",
		},
		{
			input:    "r?rrg",
			expected: "rgr",
		},
		{
			input:    "rro???g?g?????r???????g???yy?v?o???vb?g???y??v?or????r?o????????r??v?r",
			expected: "rrovbrgog?yy?vro",
		},
	}

	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			res := fixBarcode(tc.input)
			assert.Equal(t, tc.expected, res)
		})
	}
}

func TestRotate(t *testing.T) {
	cases := []struct {
		input    string
		n        int
		expected string
	}{
		{
			input:    "abc",
			n:        1,
			expected: "cab",
		},
		{
			input:    "abc",
			n:        2,
			expected: "bca",
		},
		{
			input:    "b",
			n:        3,
			expected: "b",
		},
	}

	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			res := rotate([]rune(tc.input), tc.n)
			assert.Equal(t, tc.expected, string(res))
		})
	}
}
