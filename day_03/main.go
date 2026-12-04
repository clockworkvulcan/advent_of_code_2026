package main

import (
	"fmt"
	"os"
	"strings"
)

type point struct {
	row, col int
}

func parseTrees(input string) map[point]bool {
	trees := make(map[point]bool)
	lines := strings.Split(strings.TrimSpace(input), "\n")
	for row, line := range lines {
		for col, ch := range strings.TrimSpace(line) {
			if ch == '#' {
				trees[point{row, col}] = true
			}
		}
	}
	return trees
}

func countSquares(trees map[point]bool) int {
	count := 0
	for p1 := range trees {
		for p2 := range trees {
			if p2.row == p1.row && p2.col > p1.col {
				d := p2.col - p1.col
				bottomLeft := point{p1.row + d, p1.col}
				bottomRight := point{p2.row + d, p2.col}
				if trees[bottomLeft] && trees[bottomRight] {
					count++
				}
			}
		}
	}
	return count
}

func countAllSquares(trees map[point]bool) int {
	count := 0
	for p1 := range trees {
		for p2 := range trees {
			if p1 == p2 {
				continue
			}
			dr := p2.row - p1.row
			dc := p2.col - p1.col
			p3 := point{p1.row + dc, p1.col - dr}
			p4 := point{p2.row + dc, p2.col - dr}
			if trees[p3] && trees[p4] {
				count++
			}
		}
	}
	return count / 4
}

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading input: %v\n", err)
		os.Exit(1)
	}

	trees := parseTrees(string(data))
	fmt.Printf("Total trees: %d\n", len(trees))
	fmt.Printf("Total squares (axis-aligned): %d\n", countSquares(trees))
	fmt.Printf("Total squares (including tilted): %d\n", countAllSquares(trees))
}
