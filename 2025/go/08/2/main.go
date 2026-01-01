package main

import (
	"container/heap"
	"fmt"
	"math"
	"strconv"
	"strings"
)

func Parse(in []byte) []node {
	str := strings.TrimSpace(string(in))
	lines := strings.Split(str, "\n")
	out := []node{}
	for _, line := range lines {
		parts := strings.Split(line, ",")
		o := []int{}
		for _, part := range parts {
			p, _ := strconv.Atoi(part)
			o = append(o, p)
		}
		out = append(out, node{name: line, val: o})
	}

	return out
}

func CalculateDistance3D(p1, p2 []int) (float64, error) {
	// Ensure both points have exactly 3 coordinates
	if len(p1) < 3 || len(p2) < 3 {
		return 0, fmt.Errorf("both points must have at least 3 coordinates")
	}

	// Calculate the difference for each axis
	dx := float64(p2[0] - p1[0])
	dy := float64(p2[1] - p1[1])
	dz := float64(p2[2] - p1[2])

	// Return the square root
	return math.Pow(dx, 2) + math.Pow(dy, 2) + math.Pow(dz, 2), nil
}

type node struct {
	name     string
	val      []int
	distance float64
}

type edge struct {
	name     string
	distance float64

	node1 node
	node2 node

	index int // The index of the item in the heap.
}

// A PriorityQueue implements heap.Interface and holds Items.
type PriorityQueue []*edge

func (pq PriorityQueue) Len() int { return len(pq) }

func (pq PriorityQueue) Less(i, j int) bool {
	// We want Pop to give us the highest, not lowest, priority so we use greater than here.
	return pq[i].distance < pq[j].distance
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}

func (pq *PriorityQueue) Push(x any) {
	n := len(*pq)
	item := x.(*edge)
	item.index = n
	*pq = append(*pq, item)
}

func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil  // don't stop the GC from reclaiming the item eventually
	item.index = -1 // for safety
	*pq = old[0 : n-1]
	return item
}

func Puzzle(in []node) int {
	pq := PriorityQueue{}

	for i, point := range in {
		for _, other := range in[1+i:] {
			distance, _ := CalculateDistance3D(point.val, other.val)
			heap.Push(&pq, &edge{
				distance: distance,
				node1:    point,
				node2:    other,
				index:    i,
			})
		}
	}

	visited := map[string]int{}
	for pq.Len() > 0 {
		ed := heap.Pop(&pq).(*edge)
		visited[ed.node1.name] = 1
		visited[ed.node2.name] = 1
		if len(visited) == len(in) {
			return ed.node1.val[0] * ed.node2.val[0]
		}
	}

	return 0
}
