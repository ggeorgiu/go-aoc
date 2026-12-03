package main

import (
	"fmt"
	"math"

	"go-aoc/pkg/in"
)

func main() {
	input := in.ReadFileAsIntSlice("/2026/day1/part1.input")
	fmt.Printf("P1: %v\n", part1(input))
	fmt.Printf("P2: %v\n", part2(input))
}

func part1(input []int) any {
	cfg := make(map[int]int)

	for _, nr := range input {
		cfg[nr] = cfg[nr] + 1
	}

	var (
		max1, max2, max3    = math.MinInt, math.MinInt, math.MinInt
		maxi1, maxi2, maxi3 int
	)

	for k, v := range cfg {
		if v > max1 {
			max3 = max2
			max2 = max1

			maxi3 = maxi2
			maxi2 = maxi1

			max1 = v
			maxi1 = k
			continue
		}

		if v > max2 {
			max3 = max2
			maxi3 = maxi2

			max2 = v
			maxi2 = k
			continue
		}

		if v > max3 {
			max3 = v
			maxi3 = k
		}
	}

	fmt.Println(cfg)
	fmt.Println(maxi1, maxi2, maxi3)
	return maxi1 * maxi2 * maxi3
}

func part2(input []int) any {
	cfg := make(map[int]int)

	for _, nr := range input {
		cfg[nr] = cfg[nr] + 1
	}

	var (
		min1, min2, min3    = math.MaxInt, math.MaxInt, math.MaxInt
		mini1, mini2, mini3 int
	)

	for k, v := range cfg {
		if v < min1 {
			min3 = min2
			min2 = min1

			mini3 = mini2
			mini2 = mini1

			min1 = v
			mini1 = k
			continue
		}

		if v < min2 {
			min3 = min2
			mini3 = mini2

			min2 = v
			mini2 = k
			continue
		}

		if v < min3 {
			min3 = v
			mini3 = k
		}
	}

	fmt.Println(cfg)
	fmt.Println(mini1, mini2, mini3)
	return mini1 * mini2 * mini3
}
