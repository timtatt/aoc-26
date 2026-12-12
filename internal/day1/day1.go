package day1

import (
	"cmp"
	"errors"
	"fmt"
)

type IdCnt struct {
	Id    int
	Count int

	// creates a double linked list with the Count order
	Next *IdCnt
	Prev *IdCnt
}

func constructLinkedList(ids []int) (*IdCnt, *IdCnt) {
	idCnts := make(map[int]*IdCnt, len(ids)/2)

	var root *IdCnt
	var top *IdCnt

	for _, id := range ids {
		// count the id if not exists
		idCnt, found := idCnts[id]
		if !found {
			idCnt = &IdCnt{
				Id:    id,
				Count: 1,
				Next:  root,
				Prev:  nil,
			}

			// set prev ptr for prev root
			if root != nil {
				root.Prev = idCnt
			}

			// set new root
			root = idCnt
			idCnts[id] = idCnt
		} else {
			idCnt.Count += 1

			if newRoot := moveIdInLinkedListIfNeeded(idCnt); newRoot != nil {
				root = newRoot
			}
		}

		// update top value
		if idCnt.Next == nil {
			top = idCnt
		}
	}

	return top, root
}

func Day1Part1(ids []int) (int, error) {
	// calculate top 3 values

	top, _ := constructLinkedList(ids)

	target := top
	res := 1
	for range 3 {
		if target == nil {
			return 0, errors.New("target cannot be nil")
		}
		fmt.Printf("%d ", target.Id)
		res *= target.Id

		target = target.Prev
	}
	fmt.Printf("\n")

	return res, nil
}

func Day1Part2(ids []int) (int, error) {
	// calculate bottom 3 values

	_, root := constructLinkedList(ids)

	target := root
	res := 1
	for range 3 {
		if target == nil {
			return 0, errors.New("target cannot be nil")
		}
		fmt.Printf("%d ", target.Id)
		res *= target.Id

		target = target.Next
	}
	fmt.Printf("\n")

	return res, nil
}

func moveIdInLinkedListIfNeeded(idCnt *IdCnt) (newRoot *IdCnt) {
	// id has just had its count incremented
	// we need to check if it needs to move up the list

	// TODO: may not need this
	if idCnt.Next == nil {
		// it is already at the top
		return
	}

	targetToLeft := idCnt.Next
	targetToRight := idCnt.Prev

	// TODO: check off by oen here
	for targetToLeft != nil {
		if targetToLeft.Count >= idCnt.Count {
			// we've found our target spot
			break
		}

		targetToRight = targetToLeft
		targetToLeft = targetToLeft.Next
	}

	if targetToLeft == idCnt.Next {
		// nothing to do, already in place
		return
	}

	// move the node to the left of target

	// take idCnt out of its current pos
	if idCnt.Next != nil {
		idCnt.Next.Prev = idCnt.Prev
	}
	if idCnt.Prev != nil {
		idCnt.Prev.Next = idCnt.Next
	} else {
		// idCnt is currently root
		newRoot = idCnt.Next
	}

	// slot to the left of targetToLeft
	idCnt.Next = targetToLeft
	idCnt.Prev = targetToRight

	if targetToLeft != nil {
		targetToLeft.Prev = idCnt
	}
	if targetToRight != nil {
		targetToRight.Next = idCnt
	}

	return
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

func printLinkedList(root *IdCnt) {

	fmt.Printf("list: ")
	target := root
	for target != nil {
		fmt.Printf("%d: %d, ", target.Id, target.Count)

		target = target.Prev
	}

	fmt.Printf("\n")
}
