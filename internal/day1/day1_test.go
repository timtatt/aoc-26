package day1

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDay1_Real(t *testing.T) {
	input, err := os.ReadFile("day1_input.txt")
	require.NoError(t, err)

	ids, err := toIdStr(string(input))
	require.NoError(t, err)

	res, err := Day1(ids)
	require.NoError(t, err)

	fmt.Printf("Result: %d\n", res)
}

func TestDay1_Sample(t *testing.T) {
	input := `
57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

	ids, err := toIdStr(input)
	require.NoError(t, err)

	res, err := Day1(ids)
	require.NoError(t, err)

	require.Equal(t, 186276, res)
}

func toIdStr(idLst string) ([]int, error) {
	ids := make([]int, 0)
	for idStr := range strings.SplitSeq(strings.TrimSpace(idLst), "\n") {
		id, err := strconv.Atoi(idStr)

		if err != nil {
			return nil, err
		}

		ids = append(ids, id)
	}

	return ids, nil
}

func TestSortIdByCnt(t *testing.T) {
	ids := []*IdCnt{
		{Id: 1, Count: 2},
		{Id: 2, Count: 4},
	}

	slices.SortFunc(ids, sortIdByCnt)

	require.Equal(t, ids[0].Id, 2)
	require.Equal(t, ids[1].Id, 1)
}

func TestSortIdByCntWithNil(t *testing.T) {
	ids := []*IdCnt{
		nil,
		{Id: 2, Count: 4},
	}

	slices.SortFunc(ids, sortIdByCnt)

	require.NotNil(t, ids[0])
	require.Nil(t, ids[1])
}
