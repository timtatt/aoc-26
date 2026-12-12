package day2

import (
	"math"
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

	_, res := rearrangeProgram(prog)

	return res, nil
}

func calculateDistance(program string) int {

	totalDist := 0.0

	for _, cmd := range program {
		pos := int(math.Mod(totalDist, CMD_COUNT))

		cmdPos := cmdToPos(cmd)

		totalDist += float64(cmdDist(pos, cmdPos))
	}

	return int(totalDist)
}

func cmdDist(pos, cmdPos int) int {
	dist := 0

	if cmdPos <= pos {
		dist += CMD_COUNT
	}

	if cmdPos != pos {
		dist += cmdPos - pos
	}

	return dist

}

var CMDS = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

func rearrangeProgram(program string) (string, int) {

	cmdCounts := [6]int{0, 0, 0, 0, 0, 0}

	for _, cmd := range program {
		cmdPos := cmdToPos(cmd)
		cmdCounts[cmdPos] += 1
	}

	// we build the rearranged program and total at the same time
	totalDist := 0
	lastCmd := 0
	rearrProg := strings.Builder{}

	// custom order, red goes first
	for _, idx := range []int{0, 5, 4, 3, 2, 1} {
		cmd := CMDS[idx]
		count := cmdCounts[idx]

		for range count {
			// determine how far we have travelled from the last cmd we placed
			totalDist += cmdDist(lastCmd, idx)

			lastCmd = idx
			rearrProg.WriteRune(cmd)
		}
	}

	return rearrProg.String(), totalDist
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
