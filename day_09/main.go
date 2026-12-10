package main

import (
	"fmt"
	"os"
	"strings"
)

const (
	dirUp    = 1 << 0
	dirDown  = 1 << 1
	dirLeft  = 1 << 2
	dirRight = 1 << 3
)

var tileDirs = map[byte]int{
	'|': dirUp | dirDown,
	'-': dirLeft | dirRight,
	'F': dirDown | dirRight,
	'7': dirDown | dirLeft,
	'L': dirUp | dirRight,
	'J': dirUp | dirLeft,
}

var dirsToTile = map[int]byte{
	dirUp | dirDown:    '|',
	dirLeft | dirRight: '-',
	dirDown | dirRight: 'F',
	dirDown | dirLeft:  '7',
	dirUp | dirRight:   'L',
	dirUp | dirLeft:    'J',
}

var baseTime = map[byte]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

var neighbors = []struct {
	dr, dc int
	bit    int
	opp    int
}{
	{-1, 0, dirUp, dirDown},
	{1, 0, dirDown, dirUp},
	{0, -1, dirLeft, dirRight},
	{0, 1, dirRight, dirLeft},
}

func parseGrid(input string) [][]byte {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	grid := make([][]byte, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			grid = append(grid, []byte(line))
		}
	}
	return grid
}

func cloneGrid(grid [][]byte) [][]byte {
	cp := make([][]byte, len(grid))
	for i, row := range grid {
		cp[i] = make([]byte, len(row))
		copy(cp[i], row)
	}
	return cp
}

func scoreGrid(grid [][]byte) int {
	total := 0
	for r, row := range grid {
		for c, tile := range row {
			if t, ok := baseTime[tile]; ok {
				factor := 1 + r + 1000*c
				total += t * factor
			}
		}
	}
	return total
}

func tileConstraints(grid [][]byte, r, c int) (yesMask, yesCount, maybeMask, maybeCount int, ok bool) {
	rows := len(grid)
	cols := len(grid[0])

	for _, d := range neighbors {
		nr, nc := r+d.dr, c+d.dc
		if nr < 0 || nr >= rows || nc < 0 || nc >= cols || grid[nr][nc] == '#' {
			continue
		}
		adj := grid[nr][nc]
		if adj == '.' {
			maybeMask |= d.bit
			maybeCount++
		} else if tileDirs[adj]&d.opp != 0 {
			yesMask |= d.bit
			yesCount++
		}
	}

	if yesCount > 2 || yesCount+maybeCount < 2 {
		return 0, 0, 0, 0, false
	}
	return yesMask, yesCount, maybeMask, maybeCount, true
}

func deduceTile(grid [][]byte, r, c int) (byte, bool, bool) {
	yesMask, yesCount, maybeMask, maybeCount, ok := tileConstraints(grid, r, c)
	if !ok {
		return 0, false, false
	}
	if yesCount == 2 {
		return dirsToTile[yesMask], true, true
	}
	if yesCount+maybeCount == 2 {
		return dirsToTile[yesMask|maybeMask], true, true
	}
	return 0, false, true
}

func solvePart1(grid [][]byte) int {
	for {
		changed := false
		for r := range grid {
			for c := range grid[r] {
				if grid[r][c] != '.' {
					continue
				}
				if deduced, found, _ := deduceTile(grid, r, c); found {
					grid[r][c] = deduced
					changed = true
				}
			}
		}
		if !changed {
			break
		}
	}
	return scoreGrid(grid)
}

func propagateAndValidate(grid [][]byte, totalTraces int) (solved bool, valid bool) {
	rows := len(grid)
	cols := len(grid[0])

	for {
		changed := false
		for r := range grid {
			for c := range grid[r] {
				if grid[r][c] != '.' {
					continue
				}
				deduced, found, ok := deduceTile(grid, r, c)
				if !ok {
					return false, false
				}
				if found {
					grid[r][c] = deduced
					changed = true
				}
			}
		}
		if !changed {
			break
		}
	}

	// Verify all known traces are consistent with their neighbors and check for premature closed loops.
	visited := make([][]bool, rows)
	for r := range visited {
		visited[r] = make([]bool, cols)
	}

	type pos struct{ r, c int }
	undecided := 0

	for r := range grid {
		for c := range grid[r] {
			tile := grid[r][c]
			if tile == '#' {
				continue
			}
			if tile == '.' {
				undecided++
				continue
			}

			mask := tileDirs[tile]
			for _, d := range neighbors {
				if mask&d.bit == 0 {
					continue
				}
				nr, nc := r+d.dr, c+d.dc
				if nr < 0 || nr >= rows || nc < 0 || nc >= cols || grid[nr][nc] == '#' {
					return false, false
				}
				adj := grid[nr][nc]
				if adj != '.' && tileDirs[adj]&d.opp == 0 {
					return false, false
				}
			}

			if !visited[r][c] {
				// BFS this connected component of known traces.
				queue := []pos{{r, c}}
				visited[r][c] = true
				compSize := 0
				openEnds := false

				for len(queue) > 0 {
					curr := queue[0]
					queue = queue[1:]
					compSize++

					cmask := tileDirs[grid[curr.r][curr.c]]
					for _, d := range neighbors {
						if cmask&d.bit == 0 {
							continue
						}
						nr, nc := curr.r+d.dr, curr.c+d.dc
						if grid[nr][nc] == '.' {
							openEnds = true
						} else if !visited[nr][nc] {
							visited[nr][nc] = true
							queue = append(queue, pos{nr, nc})
						}
					}
				}

				if !openEnds && compSize < totalTraces {
					return false, false
				}
			}
		}
	}

	return undecided == 0, true
}

func backtrackLoop(grid [][]byte, totalTraces int) ([][]byte, bool) {
	solved, valid := propagateAndValidate(grid, totalTraces)
	if !valid {
		return nil, false
	}
	if solved {
		return grid, true
	}

	// Pick the '.' tile with the fewest valid candidate shapes (MRV).
	bestR, bestC := -1, -1
	var bestChoices []byte

	for r := range grid {
		for c := range grid[r] {
			if grid[r][c] != '.' {
				continue
			}
			yesMask, _, maybeMask, _, ok := tileConstraints(grid, r, c)
			if !ok {
				return nil, false
			}
			allowed := yesMask | maybeMask
			var choices []byte
			for mask, tile := range dirsToTile {
				if mask&yesMask == yesMask && mask&allowed == mask {
					choices = append(choices, tile)
				}
			}
			if len(choices) == 0 {
				return nil, false
			}
			if bestR == -1 || len(choices) < len(bestChoices) {
				bestR, bestC = r, c
				bestChoices = choices
				if len(bestChoices) == 1 {
					break
				}
			}
		}
		if len(bestChoices) == 1 {
			break
		}
	}

	for _, tile := range bestChoices {
		next := cloneGrid(grid)
		next[bestR][bestC] = tile
		if res, ok := backtrackLoop(next, totalTraces); ok {
			return res, true
		}
	}
	return nil, false
}

func solvePart2(grid [][]byte) int {
	totalTraces := 0
	for _, row := range grid {
		for _, ch := range row {
			if ch != '#' {
				totalTraces++
			}
		}
	}

	solved, ok := backtrackLoop(grid, totalTraces)
	if !ok {
		fmt.Fprintln(os.Stderr, "no single-loop solution found!")
		return -1
	}
	return scoreGrid(solved)
}

func main() {
	examples := []struct {
		name string
		grid string
		want int
	}{
		{"ex1", "...#..\n......\nF...F.\nL..7..\n......\n...#..", 290521},
		{"ex2", "F-7\n|#|\nL-J", 50104},
		{"ex3", "..........\n.|.F..|...\n..|....-..\n...L.F-..J\nL...#...-.\n.....-...|\n..7#L..|..\n|.........\n..||..-.-.\n..........", 1853455},
	}
	for _, ex := range examples {
		got := solvePart1(parseGrid(ex.grid))
		fmt.Printf("%s: got %d (want %d)\n", ex.name, got, ex.want)
	}

	data, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading input: %v\n", err)
		os.Exit(1)
	}

	part1 := solvePart1(parseGrid(string(data)))
	fmt.Printf("Part 1 total print time: %d\n", part1)

	part2 := solvePart2(parseGrid(string(data)))
	fmt.Printf("Part 2 total print time: %d\n", part2)
}
