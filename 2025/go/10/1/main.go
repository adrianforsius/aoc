package main

import (
	"strconv"
	"strings"
)

type machine struct {
	lights  []bool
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
				lights := []bool{}
				for _, v := range p[1 : len(p)-1] {
					if v == '#' {
						lights = append(lights, false)
					} else {
						lights = append(lights, true)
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

func sum(a []bool, b []int) []bool {
	tmp := make([]bool, len(a))
	copy(tmp, a)
	for _, v := range b {
		tmp[v] = !a[v]
	}
	return tmp
}

func check(a []bool) bool {
	for _, v := range a {
		if !v {
			return false
		}
	}
	return true
}

type try struct {
	value [][]bool
	count int
}

func Puzzle(in []machine) int {
	out := 0

	for _, m := range in {
		queue := []try{{[][]bool{m.lights}, 0}}

		for len(queue) > 0 {
			v, rest := queue[0], queue[1:]
			queue = rest

			for _, b := range m.buttons {
				a := sum(v.value[0], b)
				if check(a) {
					out += v.count + 1
					goto cont
				}
				queue = append(queue, try{append([][]bool{a}, v.value...), v.count + 1})
			}
		}
	cont:
	}
	return out
}
