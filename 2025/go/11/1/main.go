package main

import (
	"strings"
)

type device struct {
	name    string
	outputs []string
}

func Parse(in []byte) map[string]device {
	str := strings.TrimSpace(string(in))
	lines := strings.Split(str, "\n")

	out := map[string]device{}
	for _, line := range lines {
		part := strings.Split(line, ": ")
		out[part[0]] = device{part[0], strings.Split(part[1], " ")}
	}
	return out
}

func Puzzle(in map[string]device) int {
	count := 0

	var f func(string)
	f = func(s string) {
		for _, out := range in[s].outputs {
			if out == "out" {
				count++
			}
			f(out)
		}
	}
	f("you")
	return count
}
