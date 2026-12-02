package main

import (
	"strings"
)

func Parse(in []byte) []string {
	line := strings.Split(string(in), "\n")[0]
	return strings.Split(line, "")
}

var order = []string{"r", "o", "y", "g", "b", "v"}

func Puzzle(in []string) int {
	count := map[string]int{}
	for _, char := range in {
		count[char]++
	}

	step := 0
	if val, ok := count["r"]; ok {
		step += val * 6
		count["r"] = 0
	}
	pos := 0
	for e := 0; e < len(count); e++ {
		for i := 1; i < 6; i++ {
			newPos := ((i * -1 % 6) + 6) % 6
			char := order[newPos]
			if val, ok := count[char]; ok && val > 0 {
				diff := ((newPos-pos)%6 + 6) % 6
				step += diff
				pos = newPos

				step += (val - 1) * 6
				count[char] = 0
				break
			}
		}
	}

	return step
}
