package day2

import (
	"math"
	"strings"
)

const CMD_COUNT = 6

func Day2Part1(program string) (int, error) {

	totalDist := 0.0

	for _, cmd := range strings.TrimSpace(program) {
		pos := int(math.Mod(totalDist, CMD_COUNT))

		cmdPos := cmdToPos(cmd)

		if cmdPos <= pos {
			totalDist += CMD_COUNT
		}

		if cmdPos != pos {
			totalDist += float64(cmdPos - pos)
		}

	}

	return int(totalDist), nil

}

func cmdToPos(cmd rune) int {
	switch cmd {
	case 'r':
		return 0
	case 'o':
		return 1
	case 'y':
		return 2
	case 'g':
		return 3
	case 'b':
		return 4
	case 'v':
		return 5
	}

	panic("non supported cmd: " + string(cmd))
}
