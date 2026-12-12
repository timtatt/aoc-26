package day2

import (
	"cmp"
	"math"
	"slices"
	"strings"
)

const CMD_COUNT = 6

func Day2Part1(program string) (int, error) {
	prog := strings.TrimSpace(program)

	res := calculateDistance(prog)

	return res, nil
}

func Day2Part2(program string) (int, error) {
	prog := strings.TrimSpace(program)

	// could totally optimise this to reorder and calculate dist at the same time but can't be fucked
	optProg := rearrangeProgram(prog)

	res := calculateDistance(optProg)

	return res, nil
}

func calculateDistance(program string) int {

	totalDist := 0.0

	for _, cmd := range program {
		pos := int(math.Mod(totalDist, CMD_COUNT))

		cmdPos := cmdToPos(cmd)

		if cmdPos <= pos {
			totalDist += CMD_COUNT
		}

		if cmdPos != pos {
			totalDist += float64(cmdPos - pos)
		}

	}

	return int(totalDist)
}

func rearrangeProgram(program string) string {
	progRunes := []rune(program)

	sortedRunes := slices.SortedFunc(slices.Values(progRunes), func(a, b rune) int {
		aPos := cmdToPos(a)
		// set 'r' as the highest
		if aPos == 0 {
			aPos = 6
		}

		bPos := cmdToPos(b)
		if bPos == 0 {
			bPos = 6
		}

		return cmp.Compare(bPos, aPos)
	})

	return string(sortedRunes)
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
