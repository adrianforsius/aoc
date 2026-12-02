package main

import (
	"fmt"
	"strconv"
	"strings"
)

func Parse(in []byte) []int {
	lines := strings.Split(string(in), "\n")
	out := []int{}
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		num, err := strconv.Atoi(line)
		if err != nil {
			fmt.Println("error parsing line", i, ":", line)
			continue
		}
		out = append(out, num)
	}
	return out
}

func Puzzle(in []int) int {
	count := map[int]int{}

	for _, chars := range in {
		count[chars]++
	}

	out := [][]int{}
	for num, val := range count {
		if len(out) == 0 {
			out = append(out, []int{num, val})
		} else {
			for i := range out {
				if val < out[i][1] {
					out = append(out[:i], append([][]int{{num, val}}, out[i:]...)...)
					break
				}
			}
		}

	}

	return out[0][0] * out[1][0] * out[2][0]
}
