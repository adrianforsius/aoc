package main

import (
	"fmt"
	"strconv"
	"strings"
)

type machine struct {
	lights  []int
	buttons [][]int
	power   []int
}

func Parse(in []byte) []machine {
	str := strings.TrimSpace(string(in))
	lines := strings.Split(str, "\n")

	out := []machine{}
	for _, line := range lines {
		m := machine{}
		part := strings.Split(line, " ")
		for _, p := range part {
			if p[0] == '[' {
				lights := []int{}
				for _, v := range p[1 : len(p)-1] {
					if v == '#' {
						lights = append(lights, 1)
					} else {
						lights = append(lights, 0)
					}
				}
				m.lights = lights
			}
			if p[0] == '(' {
				button := []int{}
				for _, v := range strings.Split(p[1:len(p)-1], ",") {
					i, _ := strconv.Atoi(v)
					button = append(button, i)
				}
				m.buttons = append(m.buttons, button)
			}
			if p[0] == '{' {
				power := []int{}
				for _, v := range strings.Split(p[1:len(p)-1], ",") {
					i, _ := strconv.Atoi(v)
					power = append(power, i)
				}
				m.power = power

			}
		}
		out = append(out, m)
	}

	return out
}

func Puzzle(in []machine) int {
	sum := 0
	fmt.Printf("%+v", in)
	return sum
}
