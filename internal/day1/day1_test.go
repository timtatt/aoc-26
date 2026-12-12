package day1

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDay1_Real(t *testing.T) {
	input, err := os.ReadFile("day1_input.txt")
	require.NoError(t, err)

	ids, err := toIdStr(string(input))
	require.NoError(t, err)

	res, err := Day1Part1(ids)
	require.NoError(t, err)

	fmt.Printf("Part 1 Result: %d\n", res)
	require.Equal(t, res, 609261609)

	res2, err := Day1Part2(ids)
	require.NoError(t, err)

	fmt.Printf("Part 2 Result: %d\n", res2)
	require.Equal(t, res2, 136550880)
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

	res, err := Day1Part1(ids)
	require.NoError(t, err)

	require.Equal(t, 186276, res)

	res2, err := Day1Part2(ids)
	require.NoError(t, err)

	require.Equal(t, 193050, res2)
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

func TestMoveIdInLinkedList(t *testing.T) {

	id1 := &IdCnt{
		Id:    1,
		Count: 10,
	}
	id2 := &IdCnt{
		Id:    2,
		Count: 5,
	}
	id3 := &IdCnt{
		Id:    3,
		Count: 7,
	}

	id1.Prev = id2
	id2.Next = id1
	id2.Prev = id3
	id3.Next = id2

	moveIdInLinkedListIfNeeded(id3)

	assert.Nil(t, id1.Next)
	assert.Equal(t, id1.Prev, id3)
	assert.Equal(t, id3.Next, id1)
	assert.Equal(t, id3.Prev, id2)
	assert.Equal(t, id2.Next, id3)
	assert.Nil(t, id2.Prev)
}

func TestMoveIdInLinkedListAtTop(t *testing.T) {

	id1 := &IdCnt{
		Id:    1,
		Count: 10,
	}
	id2 := &IdCnt{
		Id:    2,
		Count: 5,
	}
	id3 := &IdCnt{
		Id:    3,
		Count: 15,
	}

	id1.Prev = id2
	id2.Next = id1
	id2.Prev = id3
	id3.Next = id2

	moveIdInLinkedListIfNeeded(id3)

	assert.Nil(t, id3.Next)
	assert.Equal(t, id3.Prev, id1)
	assert.Equal(t, id1.Next, id3)
	assert.Equal(t, id1.Prev, id2)
	assert.Equal(t, id2.Next, id1)
	assert.Nil(t, id2.Prev)
}
