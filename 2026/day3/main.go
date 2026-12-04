package main

import (
	"fmt"

	"go-aoc/pkg/in"
)

func main() {
	input := in.ReadFileAsRuneMatrix("/2026/day3/part1.input")
	fmt.Printf("P1: %v\n", part1(input))
	fmt.Printf("P2: %v\n", part2(input))
}

func part1(input [][]rune) any {
	var (
		coords = func(i1, j1 int, i2, j2 int) (i3, j3 int, i4, j4 int) {
			i3 = i1 + j2 - j1
			j3 = j1

			i4 = i3
			j4 = j2

			return i3, j3, i4, j4
		}

		at = func(i, j int) rune {
			if i >= 0 && i < len(input) && j >= 0 && j < len(input[i]) {
				return input[i][j]
			}

			return '.'
		}
	)

	var count int

	for i := 0; i < len(input); i++ {
		for j := 0; j < len(input[i]); j++ {
			if input[i][j] == '#' {
				for j2 := j + 1; j2 < len(input[i]); j2++ {
					if input[i][j2] == '#' {
						i3, j3, i4, j4 := coords(i, j, i, j2)
						if at(i3, j3) == '#' && at(i4, j4) == '#' {
							count++
						}
					}
				}
			}
		}
	}

	return count
}

func part2(input [][]rune) any {
	var (
		coords = func(i1, j1 int, i2, j2 int) (i3, j3 int, i4, j4 int) {
			i3 = i1 + (j2 - j1)
			j3 = j1 - (i2 - i1)

			i4 = i2 + (j2 - j1)
			j4 = j2 - (i2 - i1)

			return i3, j3, i4, j4
		}

		at = func(i, j int) rune {
			if i >= 0 && i < len(input) && j >= 0 && j < len(input[i]) {
				return input[i][j]
			}

			return '.'
		}
	)

	var count int

	for i := 0; i < len(input); i++ {
		for j := 0; j < len(input[i]); j++ {
			if input[i][j] == '#' {
				for i2 := i; i2 < len(input); i2++ {
					for j2 := j + 1; j2 < len(input[i]); j2++ {
						if at(i2, j2) == '#' {
							i3, j3, i4, j4 := coords(i, j, i2, j2)

							if at(i3, j3) == '#' && at(i4, j4) == '#' {
								count++
							}
						}
					}
				}
			}
		}
	}

	return count
}
