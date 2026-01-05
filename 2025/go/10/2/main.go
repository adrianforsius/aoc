package main

import (
	"fmt"
	"math"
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

func sub(a, b []int) []int {
	tmp := make([]int, len(a))
	copy(tmp, a)
	for _, v := range b {
		tmp[v]--
	}
	return tmp
}

func check(a []int) bool {
	for _, v := range a {
		if v%2 == 1 {
			return false
		}
		if v < 0 {
			return false
		}
	}
	return true
}

func div(a []int) ([]int, int) {
	count := 0
	for {
		next := make([]int, len(a))
		for i := 0; i < len(a); i++ {
			if a[i] == 1 {
				// if count == 0 {
				// 	return a, count + 1
				// }
				return a, count
			}
			next[i] = a[i] / 2
		}
		a = next
		count++
	}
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

		var f func(t try)
		count := 0
		vals := []int{}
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

				a := sub(v.value, b.value)
				// fmt.Println("i", i, "val", b, "a", a)

				if check(a) {
					count = v.count + 1
					vals = a
					// fmt.Println("i", i, "val", b, "a", a)
					// fmt.Println("count", count)
					return
				}

				tmp := make([]button, len(v.buttons))
				copy(tmp, v.buttons)
				f(try{a, v.count + 1, tmp})
			}
		}
		f(try{m.power, 0, buttons})
		fmt.Println("buttons", m.buttons)

		firstCount := count
		// fmt.Println("vals", vals, "power", m.power)
		top, mul := div(vals)
		count = 0
		f(try{top, 0, buttons})
		add := (count * int(math.Pow(2, float64(mul)))) + firstCount
		// fmt.Println("add", add, "first", firstCount, "top", top, "mul", mul, "count", count, "pow", (int(math.Pow(2, float64(mul)))))
		fmt.Println("out", out)
		out += add
	}
	return out
}
