package main

import (
	"fmt"
	"sort"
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

func sum(a, b []int) []int {
	tmp := make([]int, len(a))
	copy(tmp, a)
	for _, v := range b {
		tmp[v]++
	}
	return tmp
}

func check(a, want []int) bool {
	for i, v := range a {
		if v != want[i] {
			return false
		}
	}
	return true
}

func invalid(a, want []int) bool {
	for i, v := range a {
		if v > want[i] {
			return true
		}
	}
	return false
}

type button struct {
	value []int
	count int
}

type try struct {
	value   []int
	count   int
	buttons []button
}

func Puzzle(in []machine) int {
	out := 0

	for _, m := range in {
		fmt.Println(m)

		buttons := []button{}
		sort.Slice(m.buttons, func(i, j int) bool {
			return len(m.buttons[i]) > len(m.buttons[j])
		})
		for _, b := range m.buttons {
			mi := m.power[0]
			for _, v := range b {
				if m.power[v] < mi {
					mi = m.power[v]
				}
			}
			buttons = append(buttons, button{b, mi})
		}

		start := make([]int, len(m.power))
		var f func(t try)
		// fmt.Println("buttons", m.buttons)
		count := 0
		f = func(v try) {
			if count > 0 {
				return
			}
			for i, b := range v.buttons {
				if b.count <= 0 {
					continue
				}

				btn := v.buttons[i]
				btn.count--
				v.buttons[i] = btn

				a := sum(v.value, b.value)
				// fmt.Println("i", i, "val", b, "a", a)

				if check(a, m.power) {
					count = v.count + 1
					fmt.Println("i", i, "val", b, "a", a)
					fmt.Println("count", count)
					return
				}

				tmp := make([]button, len(v.buttons))
				copy(tmp, v.buttons)
				f(try{a, v.count + 1, tmp})
			}
		}
		f(try{start, 0, buttons})
		out += count
	}
	return out
}
