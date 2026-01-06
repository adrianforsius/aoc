package main

import (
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
	addPath := func(dev target, name, path string) (target, bool) {
		if dev.path == path {
			if _, ok := paths[path][name]; ok {
				for i, v := range dev.visited {
					paths[path][i] = v
				}
				counts[path]++
				return dev, true
			}
		}
		return dev, false
	}

	var f func(target, string)
	count := 0
	f = func(t target, name string) {
		count++
		t.visited[name] = name
		// if count%100 == 0 {
		// 	fmt.Println(paths)
		// 	// time.Sleep(time.Second * 3)
		// }
		// fmt.Println("track", t)
		// time.Sleep(time.Second * 1)
		// in[name] = dev
		for _, out := range in[name].outputs {
			// if out == "out" && s.dac && s.fft {
			if t.path == "" {
				if _, ok := paths["svr-dac"][out]; ok {
					for i, v := range t.visited {
						paths["svr-dac"][i] = v
					}
					t.path = "dac-fft"
					counts["svr-dac"]++
					continue
				}
				if _, ok := paths["svr-fft"][out]; ok {
					for i, v := range t.visited {
						paths["svr-fft"][i] = v
					}
					t.path = "fft-dac"
					counts["svr-fft"]++
					continue
				}
			}

			_, added := addPath(t, out, "fft-dac")
			if added {
				continue
			}

			_, added = addPath(t, out, "dac-fft")
			if added {
				continue
			}

			_, added = addPath(t, out, "fft-out")
			if added {
				continue
			}

			_, added = addPath(t, out, "dac-out")
			if added {
				continue
			}

			_, added = addPath(t, out, "svr-out")
			if added {
				continue
			}

			if out == "dac" {
				// fmt.Println("first dac", t)
				if t.path == "" {
					for i, v := range t.visited {
						paths["svr-dac"][i] = v
					}
					t.path = "dac-fft"
					t.visited = map[string]string{}
					counts["svr-dac"]++
				}
				if t.path == "fft-dac" {
					for i, v := range t.visited {
						paths["fft-dac"][i] = v
					}
					t.path = "dac-out"
					t.visited = map[string]string{}
					counts["fft-dac"]++
				}
			}

			if out == "fft" {
				// fmt.Println("first fft", t)
				if t.path == "" {
					for i, v := range t.visited {
						paths["svr-fft"][i] = v
					}
					t.path = "fft-dac"
					t.visited = map[string]string{}
					counts["svr-fft"]++
				}
				if t.path == "dac-fft" {
					for i, v := range t.visited {
						paths["dac-fft"][i] = v
					}
					t.path = "fft-out"
					t.visited = map[string]string{}
					counts["dac-fft"]++
				}
			}
			if out == "out" {
				// fmt.Println("first out", t.path)
				if t.path == "fft-out" {
					for i, v := range t.visited {
						paths["fft-out"][i] = v
					}
					counts["fft-out"]++
					continue
				}
				if t.path == "dac-out" {
					for i, v := range t.visited {
						paths["dac-out"][i] = v
					}
					counts["dac-out"]++
					continue
				}
				if t.path == "" {
					for i, v := range t.visited {
						paths["svr-out"][i] = v
					}
					continue
				}
			}
			f(t, out)
		}
	}
	f(target{map[string]string{}, ""}, "svr")

	dac := counts["svr-dac"] * counts["dac-fft"] * counts["fft-out"]
	fft := counts["svr-fft"] * counts["fft-dac"] * counts["dac-out"]
	return dac + fft
}
