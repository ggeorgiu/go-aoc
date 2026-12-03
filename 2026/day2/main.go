package main

import (
	"fmt"
	"strings"

	"go-aoc/pkg/in"
)

func main() {
	input := in.ReadFileAsStringSlice("/2026/day2/part1.input")

	fmt.Println("--- V1 ---")
	for _, s := range input {
		fmt.Printf("P1(%s): %v\n", s, part1(s))
	}

	fmt.Println("--- V2 ---")
	for _, s := range input {
		fmt.Printf("P2(%s): %v\n", s, part2(s))
	}
}

func part1(input string) any {
	cfg := "roygbv"
	count := 0
	at := 1
	for _, r := range input {
		step := 1
		for string(r) != string(cfg[at]) {
			at++
			step++
			if at == len(cfg) {
				at = 0
			}
		}
		at++
		if at == len(cfg) {
			at = 0
		}

		count += step

	}

	return count
}

func part1v2(input string) any {
	//roygbv
	cfg := "roygbv"
	cfgMap := map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

	at := 0
	total := 0

	for _, r := range input {
		steps := cfgMap[r] - cfgMap[rune(cfg[at])]

		if steps == 0 {
			steps = len(cfg)
		}
		if steps <= 0 {
			steps = len(cfg) + steps
		}

		total += steps
		at = cfgMap[r]
	}

	return total
}

func part2(input string) any {
	//roygbv
	reversed := "rvbgyo"
	var sb strings.Builder

	for _, r := range reversed {
		for i := 0; i < len(input); i++ {
			if rune(input[i]) == r {
				sb.WriteRune(rune(input[i]))
			}
		}
	}
	fmt.Println(sb.String())
	return part1(sb.String())
}
