package main

import (
	"fmt"
	"strings"
)

type device struct {
	outputs []string
}

func Parse(in []byte) map[string]device {
	str := strings.TrimSpace(string(in))
	lines := strings.Split(str, "\n")

	out := map[string]device{}
	for _, line := range lines {
		part := strings.Split(line, ": ")
		out[part[0]] = device{strings.Split(part[1], " ")}
	}
	return out
}

type target struct {
	visited map[string]string
	path    string
	name    string
}

func Puzzle(in map[string]device) int {
	paths := map[string]map[string]string{
		"svr-dac": {},
		"svr-fft": {},
		"fft-out": {},
		"dac-out": {},
		"fft-dac": {},
		"dac-fft": {},
		"svr-out": {},
	}

	counts := map[string]int{
		"svr-dac": 0,
		"svr-fft": 0,
		"fft-out": 0,
		"dac-out": 0,
		"fft-dac": 0,
		"dac-fft": 0,
	}

	q := []target{
		{map[string]string{}, "svr", "svr"},
		{map[string]string{}, "fft", "fft"},
		{map[string]string{}, "dac", "dac"},
	}
	visited := map[string]string{}

	for len(q) > 0 {
		t, rest := q[0], q[1:]
		q = rest
		t.visited[t.name] = t.name

		fmt.Println("item", t, "counts", counts)
		if path, ok := visited[t.name]; ok {
			if t.path == "svr" && path == "fft" {
				path := "svr-fft"
				for i, v := range t.visited {
					paths[path][i] = v
				}
				counts[path]++
			}
			if t.path == "fft" && path == "svr" {
				path := "svr-fft"
				for i, v := range t.visited {
					paths[path][i] = v
				}
				counts[path]++
			}
			if t.path == "svr" && path == "dac" {
				path := "svr-dac"
				for i, v := range t.visited {
					paths[path][i] = v
				}
				counts[path]++
			}
			if t.path == "dac" && path == "svr" {
				path := "svr-dac"
				for i, v := range t.visited {
					paths[path][i] = v
				}
				counts[path]++
			}
			if t.path == "out" {
				path := fmt.Sprint(path, "-out")
				for i, v := range t.visited {
					paths[path][i] = v
				}
				counts[path]++
			}
			if path == "out" {
				path := fmt.Sprint(t.path, "-out")
				for i, v := range t.visited {
					paths[path][i] = v
				}
				counts[path]++
			}
			continue
		}

		// if t.name == "fft" && t.path != "fft" || t.name == "dac" && t.path != "dac" {
		// 	path := fmt.Sprint(t.name, t.path)
		// 	for i, v := range t.visited {
		// 		paths[path][i] = v
		// 	}
		//
		// }
		visited[t.name] = t.path
		if t.name == "out" {
			path := fmt.Sprint(t.path, "-out")
			for i, v := range t.visited {
				paths[path][i] = v
			}
			continue
		}

		q = rest
		for _, out := range in[t.name].outputs {
			t.name = out
			q = append(q, t)
		}
	}

	dac := counts["svr-dac"] * counts["dac-fft"] * counts["fft-out"]
	fft := counts["svr-fft"] * counts["fft-dac"] * counts["dac-out"]
	return dac + fft
}
