package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func parseGraph(input string) map[int]map[int]bool {
	adj := make(map[int]map[int]bool)
	addEdge := func(a, b int) {
		if adj[a] == nil {
			adj[a] = make(map[int]bool)
		}
		if adj[b] == nil {
			adj[b] = make(map[int]bool)
		}
		adj[a][b] = true
		adj[b][a] = true
	}

	for _, line := range strings.Split(strings.TrimSpace(input), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "-", 2)
		u, _ := strconv.Atoi(strings.TrimSpace(parts[0]))
		for _, tok := range strings.Split(parts[1], ",") {
			v, _ := strconv.Atoi(strings.TrimSpace(tok))
			addEdge(u, v)
		}
	}
	return adj
}

func reconstructGrid(adj map[int]map[int]bool) [][]int {
	// Find any corner (a light with exactly 2 neighbors).
	var start int
	for light, neighbors := range adj {
		if len(neighbors) == 2 {
			start = light
			break
		}
	}

	visited := make(map[int]bool)

	// Walk along the top edge from the starting corner to the next corner.
	var firstRow []int
	curr := start
	visited[curr] = true
	firstRow = append(firstRow, curr)

	for {
		next := -1
		for n := range adj[curr] {
			// Border lights have degree 2 (corner) or 3 (edge).
			if !visited[n] && len(adj[n]) <= 3 {
				next = n
				break
			}
		}
		if next == -1 {
			break
		}
		visited[next] = true
		firstRow = append(firstRow, next)
		curr = next
		// Stop once we reach the next corner.
		if len(adj[curr]) == 2 {
			break
		}
	}

	grid := [][]int{firstRow}

	// Build each subsequent row: each cell is the single unvisited neighbor
	// of the cell directly above it.
	for {
		prevRow := grid[len(grid)-1]
		var nextRow []int
		for _, above := range prevRow {
			below := -1
			for n := range adj[above] {
				if !visited[n] {
					below = n
					break
				}
			}
			if below == -1 {
				break
			}
			visited[below] = true
			nextRow = append(nextRow, below)
		}
		if len(nextRow) == 0 {
			break
		}
		grid = append(grid, nextRow)
	}

	return grid
}

func rotate90(grid [][]int) [][]int {
	rows := len(grid)
	cols := len(grid[0])
	res := make([][]int, cols)
	for r := 0; r < cols; r++ {
		res[r] = make([]int, rows)
		for c := 0; c < rows; c++ {
			res[r][c] = grid[rows-1-c][r]
		}
	}
	return res
}

func flipHorizontal(grid [][]int) [][]int {
	rows := len(grid)
	cols := len(grid[0])
	res := make([][]int, rows)
	for r := 0; r < rows; r++ {
		res[r] = make([]int, cols)
		for c := 0; c < cols; c++ {
			res[r][c] = grid[r][cols-1-c]
		}
	}
	return res
}

func findLight(grid [][]int, target int) (int, int) {
	for r, row := range grid {
		for c, val := range row {
			if val == target {
				return r, c
			}
		}
	}
	return -1, -1
}

func orientGrid(grid [][]int) ([][]int, int, int, bool) {
	// Check all 8 orientations (4 rotations, plus 4 rotations of the flipped grid).
	candidates := [][][]int{grid, flipHorizontal(grid)}
	for _, base := range candidates {
		g := base
		for rot := 0; rot < 4; rot++ {
			r1, c1 := findLight(g, 1)
			r2, c2 := findLight(g, 2)
			r3, c3 := findLight(g, 3)

			// Check if (r, c) matches (47, 30), (29, 59), (56, 35) up to a constant offset.
			dr1, dc1 := 47-r1, 30-c1
			dr2, dc2 := 29-r2, 59-c2
			dr3, dc3 := 56-r3, 35-c3
			if dr1 == dr2 && dr2 == dr3 && dc1 == dc2 && dc2 == dc3 {
				return g, dr1, dc1, true
			}
			g = rotate90(g)
		}
	}
	return nil, 0, 0, false
}

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading input: %v\n", err)
		os.Exit(1)
	}

	adj := parseGraph(string(data))
	grid := reconstructGrid(adj)

	rows := len(grid)
	cols := len(grid[0])
	fmt.Printf("Total lights: %d, Grid size: %d x %d\n", len(adj), rows, cols)
	fmt.Printf("Center light (%d, %d): %d\n", rows/2, cols/2, grid[rows/2][cols/2])

	oriented, dr, dc, ok := orientGrid(grid)
	if !ok {
		fmt.Println("Could not find matching orientation!")
		return
	}
	r2026, c2026 := findLight(oriented, 2026)
	fmt.Printf("Matched orientation! Offset: (%d, %d)\n", dr, dc)
	fmt.Printf("Light 2026 is at: (%d, %d)\n", r2026+dr, c2026+dc)
}
