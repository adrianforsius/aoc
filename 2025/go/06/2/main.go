package main

import (
	"fmt"
	"strconv"
	"strings"
)

type Index struct {
	index []int
	sign  string
}

func Parse(in []byte) []string {
	str := strings.TrimSpace(string(in))
	return strings.Split(str, "\n")
}

func calc(vals []string, sign string) int {
	sum := 0
	for _, val := range vals {
		v, _ := strconv.Atoi(val)
		if sign == "+" {
			sum += v
		}
		if sign == "*" {
			if sum == 0 {
				sum += v
			} else {
				sum *= v
			}
		}
	}
	return sum
}

func Puzzle(lines []string) int {
	sum := 0
	for count := 0; count < len(lines[0]); count++ {
		groups := []string{}
		start, end := count*4, count*4+4
		for e := 0; e < len(lines)-1; e++ {
			group := lines[e][start:end]
			groups = append(groups, group)
		}
		fmt.Println(groups)

		nums := []string{}
		for i := 0; i < len(groups[0]); i++ {
			num := ""
			for e := 0; e < len(groups); e++ {
				val := string(groups[e][i])
				if val != " " {
					num += val
				}
			}
			nums = append(nums, num)
		}
		sum += calc(nums, string(lines[len(lines)-1][count*4]))
	}
	return sum
}
