package day1

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
)

type IdCnt struct {
	Id    int
	Count int
}

func Day1(ids []int) (int, error) {

	idCnts := make(map[int]*IdCnt, len(ids)/2)

	topIds := []*IdCnt{nil, nil, nil}

	for _, id := range ids {
		// count the id if not exists
		idCnt, found := idCnts[id]
		if !found {
			idCnt = &IdCnt{
				Id:    id,
				Count: 1,
			}
			idCnts[id] = idCnt
		} else {
			idCnt.Count += 1
		}

		// keep track of top 3 ids
		// ensure that we dont have the same id in there twice
		// keep them in order of count

		// id already in the top
		if slices.Contains(topIds, idCnt) {
			// just reorder as needed
			slices.SortFunc(topIds, sortIdByCnt)
		} else {
			for idx := 2; idx >= 0; idx-- {
				topId := topIds[idx]
				if topId == nil || idCnt.Count > topId.Count {
					topIds[idx] = idCnt
					break
				}
			}
		}

	}

	// check if any nil
	for _, topId := range topIds {
		if topId == nil {
			return 0, errors.New("topId with nil value")
		}
	}

	fmt.Printf("%d %d %d\n", topIds[0].Id, topIds[1].Id, topIds[2].Id)

	res := topIds[0].Id * topIds[1].Id * topIds[2].Id

	return res, nil
}

func sortIdByCnt(a, b *IdCnt) int {
	if a == nil {
		return 1
	}
	if b == nil {
		return -1
	}
	return cmp.Compare(b.Count, a.Count)
}

func printIds(ids map[int]*IdCnt) {
	for _, id := range ids {
		fmt.Printf("%d: %d\n", id.Id, id.Count)
	}
}
