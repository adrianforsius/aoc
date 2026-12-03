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
				topLeft := []Point{{y - i, x}, {y - i, x - i}, {y, x - i}}
				topRight := []Point{{y, x + i}, {y - i, x + i}, {y - i, x}}
				bottomLeft := []Point{{y + i, x}, {y + i, x - i}, {y, x - i}}
				bottomRight := []Point{{y, x + i}, {y + i, x + i}, {y + i, x}}

				for _, place := range [][]Point{topLeft, topRight, bottomLeft, bottomRight} {
					count := 0
					for _, c := range place {
						if c.Y < 0 || c.Y >= length || c.X < 0 || c.X >= width {
							break
						}
						if in[c.Y][c.X] != "#" {
							break
						}
						count++
					}
					if count == 3 {
						// val := in[y][x]
						// in[y][x] = "X"
						// for _, line := range in {
						// 	fmt.Println(line)
						// }
						// fmt.Println("====================")
						// in[y][x] = val

						squareCount[normalize(Square{Point{y, x}, place[0], place[1], place[2]})] = 1
					}
				}

			}
		}
	}
	return len(squareCount)
}
