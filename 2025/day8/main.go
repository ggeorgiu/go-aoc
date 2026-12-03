package main

import (
	"fmt"
	"go-aoc/pkg/conv"
	"math"
	"strings"

	"go-aoc/pkg/in"
)

func main() {
	input := in.ReadFileAsStringSlice("/2025/day8/part1.test")
	fmt.Printf("P1: %v\n", part1(input))
	// fmt.Printf("P2: %v\n", part2(input))
}

type point struct {
	x int
	y int
	z int
}

func (p point) distanceTo(o point) float64 {
	p1 := float64(p.x - o.x)
	p2 := float64(p.y - o.y)
	p3 := float64(p.z - o.z)
	return math.Sqrt(p1*p1 + p2*p2 + p3*p3)
}

type node struct {
	p     point
	edges []*node
}

func (n *node) distanceTo(o *node) float64 {
	return n.p.distanceTo(o.p)
}

func part1(input []string) any {
	nodes := make([]*node, 0, len(input))
	for _, line := range input {
		parts := strings.Split(line, ",")
		x := conv.ToInt(parts[0])
		y := conv.ToInt(parts[1])
		z := conv.ToInt(parts[2])
		nodes = append(nodes, &node{p: point{x, y, z}})
	}

	var minDist = math.MaxFloat64
	var mini, minj int
	for i := 0; i < len(nodes); i++ {
		for j := i + 1; j < len(nodes); j++ {
			dist := nodes[i].distanceTo(nodes[j])
			if dist < minDist {
				minDist = dist
				mini = i
				minj = j
			}
		}
	}

	nodes[mini].edges = append(nodes[mini].edges, nodes[minj])
	fmt.Println(minDist, ":", nodes[mini].p, nodes[minj].p)
	deleteAt(nodes, minj)

	return 0
}

func deleteAt(slice []*node, idx int) {
	copy(slice[idx:], slice[idx+1:])
	slice[len(slice)-1] = nil
	slice = slice[:len(slice)-1]
}

func part2(input []string) any {
	return ""
}
