package main

import (
	"strings"
)

func Parse(in []byte) []string {
	line := strings.Split(string(in), "\n")[0]
	return strings.Split(line, "")
}

// roygbv
var colors = map[string]int{
	"r": 1,
	"o": 2,
	"y": 3,
	"g": 4,
	"b": 5,
	"v": 6,
}

func Puzzle(in []string) int {
	step := 0
	pos := 1
	for _, char := range in {
		val := colors[char]
		rest := val - pos
		if rest <= 0 {
			rest += 6
		}
		step += rest
		pos = val
	}
	return step
}
