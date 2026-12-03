package main

import (
	"cmp"
	"slices"
	"strings"
)

func Parse(in []byte) [][]string {
	lines := strings.Split(string(in), "\n")
	lines = lines[:len(lines)-1]
	out := make([][]string, 0, len(lines))
	for _, line := range lines {
		out = append(out, strings.Split(line, ""))
	}
	return out
}

type Point struct{ Y, X int }

type Square [4]Point

func normalize(s Square) Square {
	slices.SortFunc(s[:], func(a, b Point) int {
		return cmp.Or(
			cmp.Compare(a.Y, b.Y),
			cmp.Compare(a.X, b.X),
		)
	})
	return s
}

func Puzzle(in [][]string) int {
	width := len(in[0])
	length := len(in)
	sizeMax := max(width, length)

	squareCount := map[Square]int{}
	for y, line := range in {
		for x, char := range line {
			if char == "." {
				continue
			}

			for i := 1; i < sizeMax; i++ {
				topLeft := []Point{{y, x}, {y - i, x}, {y - i, x - i}, {y, x - i}}
				topRight := []Point{{y, x}, {y, x + i}, {y - i, x + i}, {y - i, x}}
				bottomLeft := []Point{{y, x}, {y + i, x}, {y + i, x - i}, {y, x - i}}
				bottomRight := []Point{{y, x}, {y, x + i}, {y + i, x + i}, {y + i, x}}

				for _, place := range [][]Point{topLeft, topRight, bottomLeft, bottomRight} {
					count := 0
					for _, c := range place {
						if !check([]Point{c}, in) {
							break
						}
						if in[c.Y][c.X] != "#" {
							break
						}
						count++
					}
					if count == 4 {
						squareCount[normalize(Square{place[0], place[1], place[2], place[3]})] = 1
					}
				}
			}

			start := Point{y, x}
			for i := 1; i < sizeMax; i++ {
				// a := start

				// b := start
				// b.Y = b.Y + i/2
				// b.X = b.X - i/2

				// c := start
				// c.Y = c.Y + i

				// d := start
				// d.Y = d.Y + i/2
				// d.X = d.X + i/2

				// count := 0
				// for _, c := range []Point{b, c, d} {
				// 	if !check([]Point{c}, in) {
				// 		break
				// 	}
				// 	if in[c.Y][c.X] != "#" {
				// 		break
				// 	}
				// 	count++
				// }
				// if count == 3 {
				// 	squareCount[normalize(Square{a, b, c, d})] = 1
				// }

				coms := combinations(in, start, i)
				for _, s := range coms {
					// b = rotate(b, a)
					// c = rotate(c, a)
					// d = rotate(d, a)

					count := 0
					for _, c := range s {
						if in[c.Y][c.X] != "#" {
							break
						}
						count++
					}

					// valA := in[a.Y][a.X]
					// valB := in[b.Y][b.X]
					// valC := in[c.Y][c.X]
					// valD := in[d.Y][d.X]
					// in[a.Y][a.X] = "a"
					// in[b.Y][b.X] = "b"
					// in[c.Y][c.X] = "c"
					// in[d.Y][d.X] = "d"
					// for _, line := range in {
					// 	fmt.Println(line)
					// }
					// in[a.Y][a.X] = valA
					// in[b.Y][b.X] = valB
					// in[c.Y][c.X] = valC
					// in[d.Y][d.X] = valD
					// fmt.Println("====================", count)

					if count == 4 {
						squareCount[normalize(s)] = 1
					}

				}
			}

		}
	}
	return len(squareCount)
}

func check(p []Point, in [][]string) bool {
	width := len(in[0])
	length := len(in)
	for _, c := range p {
		if c.Y < 0 || c.Y >= length || c.X < 0 || c.X >= width {
			return false
		}

	}
	return true
}
func squareFrom(p Point, dy, dx int) Square {
	return Square{
		p,
		{Y: p.Y + dy, X: p.X + dx},
		{Y: p.Y + dy + dx, X: p.X + dx - dy},
		{Y: p.Y + dx, X: p.X - dy},
	}
}

func combinations(in [][]string, p Point, n int) []Square {
	var out []Square
	for turn := range 4 {
		for k := range n {
			dy, dx := k, n-k
			for range turn {
				dy, dx = dx, -dy // quarter turn clockwise
			}

			s := squareFrom(p, dy, dx)
			if !check([]Point{s[0], s[1], s[2], s[3]}, in) {
				continue
			}
			out = append(out, s)
		}
	}
	return out
}
