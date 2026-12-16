package day4

import (
	"math"
	"strings"
)

func Day4Part2(input string) int {
	barcode := strings.ReplaceAll(input, "\n", "")
	total := len(fixBarcode(barcode))

	return total

}
func Day4Part1(input string) int {
	total := 0
	for barcode := range strings.SplitSeq(input, "\n") {
		total += len(fixBarcode(barcode))
	}

	return total
}

func fixBarcode(barcode string) string {

	if len(barcode) == 0 {
		return ""
	}

	// find the first non-? char
	// capture the sequence
	// check for repeats
	// backfill the starting '?'s

	seq := make([]rune, 0, len(barcode))
	seqStartIdx := 0
	seqCheckIdx := 0

	for codeIdx := 0; codeIdx < len(barcode); codeIdx++ {
		code := rune(barcode[codeIdx])

		// ignore the first '?'s
		if len(seq) == 0 && code == '?' {
			continue
		} else if len(seq) == 0 {
			// capture when our seq is starting within the barcode
			seqStartIdx = codeIdx
			seq = append(seq, code)
			continue
		}

		if seq[seqCheckIdx] == '?' {
			// fmt.Printf("matched wildcard: %s idx: %d, char: %s, seqIdx: %d\n", string(seq), codeIdx, string(code), seqCheckIdx)
			// we need to update the seq to use our defined code for future loop checks
			if code != '?' {
				seq[seqCheckIdx] = code
			}

			seqCheckIdx = mod(seqCheckIdx+1, len(seq))
		} else if code == '?' || code == seq[seqCheckIdx] {
			// fmt.Printf("matched: %s idx: %d, char: %s, seqIdx: %d\n", string(seq), codeIdx, string(code), seqCheckIdx)

			// we're still matching the seq, check the next value matches
			seqCheckIdx = mod(seqCheckIdx+1, len(seq))
		} else {
			// fmt.Printf("didn't match: %s codeIdx: %d, seqCheckIdx: %d, char: %s, ", string(seq), codeIdx, seqCheckIdx, string(code))

			// iterate through the values we're adding,
			for i := seqStartIdx + len(seq); i <= codeIdx; i++ {
				// if there are any new '?' or where the next char starts with the first char in the sequence, we need to send the codeIdx back to that point and recheck. there may be opportunities to shorten the code as it is wild
				if barcode[i] == '?' || rune(barcode[i]) == seq[0] {
					// this will be incremented by one in the for loop
					// need to reset seq where we've made '?' concrete values
					seq = []rune(barcode[seqStartIdx : i+1])
					codeIdx = i
					break
				}

				if i == codeIdx {
					seq = []rune(barcode[seqStartIdx : i+1])
				}
			}

			// reset the seq checker
			seqCheckIdx = 0
		}
	}

	// we need to rotate out sequence by the number of '?' at the start i.e. seqStartIdx
	// fmt.Printf("rotating %s by %d\n", string(seq), seqStartIdx)
	finalSeq := rotate(seq, seqStartIdx)

	// if the sequence is empty, they must all be '?'
	if len(seq) == 0 {
		return "r"
	}

	return string(finalSeq)

}

func rotate(seq []rune, n int) []rune {
	if n == 0 {
		return seq
	}
	if n > len(seq) {
		n = mod(n, len(seq))
	}
	rotatedSeq := append(seq[len(seq)-n:], seq[:len(seq)-n]...)
	return rotatedSeq
}

func mod(x, y int) int {
	res := math.Mod(float64(x), float64(y))
	return int(res)
}
