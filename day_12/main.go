package main

import (
	"container/heap"
	"fmt"
	"math"
	"os"
	"strings"
)

const (
	sideTop    = 0
	sideBottom = 1
	sideLeft   = 2
	sideRight  = 3
)

const inf = math.MaxInt64 / 4

type room struct {
	name      byte
	recursive []string
	mundane   []string
}

type distMatrix [4][4]int64

func parseRooms(input string) (map[byte]room, int) {
	rooms := make(map[byte]room)
	lines := strings.Split(input, "\n")
	n := 0

	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(line, "Room \"") {
			continue
		}
		name := line[len("Room \"")]

		// Skip blank line(s) before recursive grid
		i++
		for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
			i++
		}
		var rec []string
		for i < len(lines) && strings.TrimSpace(lines[i]) != "" {
			rec = append(rec, strings.TrimSpace(lines[i]))
			i++
		}

		// Skip blank line(s) before mundane grid
		for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
			i++
		}
		var mun []string
		for i < len(lines) && strings.TrimSpace(lines[i]) != "" {
			mun = append(mun, strings.TrimSpace(lines[i]))
			i++
		}

		n = len(rec)
		rooms[name] = room{
			name:      name,
			recursive: rec,
			mundane:   mun,
		}
	}
	return rooms, n
}

func computeMundaneDist(grid []string) distMatrix {
	n := len(grid)
	type pos struct{ r, c int }

	var doors [4]pos
	for i := 0; i < n; i++ {
		if grid[0][i] == '.' {
			doors[sideTop] = pos{0, i}
		}
		if grid[n-1][i] == '.' {
			doors[sideBottom] = pos{n - 1, i}
		}
		if grid[i][0] == '.' {
			doors[sideLeft] = pos{i, 0}
		}
		if grid[i][n-1] == '.' {
			doors[sideRight] = pos{i, n - 1}
		}
	}

	var dm distMatrix
	dirs := [4]pos{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

	for s := 0; s < 4; s++ {
		dist := make([][]int64, n)
		for r := range dist {
			dist[r] = make([]int64, n)
			for c := range dist[r] {
				dist[r][c] = inf
			}
		}
		start := doors[s]
		dist[start.r][start.c] = 0
		queue := []pos{start}

		for len(queue) > 0 {
			curr := queue[0]
			queue = queue[1:]
			d := dist[curr.r][curr.c]
			for _, dir := range dirs {
				nr, nc := curr.r+dir.r, curr.c+dir.c
				if nr < 0 || nr >= n || nc < 0 || nc >= n {
					continue
				}
				if grid[nr][nc] == '#' || dist[nr][nc] != inf {
					continue
				}
				dist[nr][nc] = d + 1
				queue = append(queue, pos{nr, nc})
			}
		}

		for t := 0; t < 4; t++ {
			dm[s][t] = dist[doors[t].r][doors[t].c]
		}
	}

	return dm
}

type pqItem struct {
	r, c, side int
	dist       int64
}

type minHeap []pqItem

func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return h[i].dist < h[j].dist }
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *minHeap) Push(x any)        { *h = append(*h, x.(pqItem)) }
func (h *minHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

func computeRecursiveDist(rec []string, prev map[byte]distMatrix) distMatrix {
	n := len(rec)
	mid := n / 2

	outer := [4]struct{ r, c, side int }{
		{0, mid, sideTop},
		{n - 1, mid, sideBottom},
		{mid, 0, sideLeft},
		{mid, n - 1, sideRight},
	}

	stepDirs := [4]struct {
		dr, dc   int
		fromSide int
		toSide   int
	}{
		{-1, 0, sideTop, sideBottom},
		{1, 0, sideBottom, sideTop},
		{0, -1, sideLeft, sideRight},
		{0, 1, sideRight, sideLeft},
	}

	var dm distMatrix

	for s := 0; s < 4; s++ {
		dist := make([][][4]int64, n)
		for r := range dist {
			dist[r] = make([][4]int64, n)
			for c := range dist[r] {
				for k := 0; k < 4; k++ {
					dist[r][c][k] = inf
				}
			}
		}

		src := outer[s]
		dist[src.r][src.c][src.side] = 0
		pq := &minHeap{{src.r, src.c, src.side, 0}}
		heap.Init(pq)

		for pq.Len() > 0 {
			curr := heap.Pop(pq).(pqItem)
			if curr.dist > dist[curr.r][curr.c][curr.side] {
				continue
			}

			// 1. Traverse within the current sub-room to its other 3 doorways.
			sub := prev[rec[curr.r][curr.c]]
			for nextSide := 0; nextSide < 4; nextSide++ {
				if nextSide == curr.side {
					continue
				}
				w := sub[curr.side][nextSide]
				if w >= inf {
					continue
				}
				nd := curr.dist + w
				if nd < dist[curr.r][curr.c][nextSide] {
					dist[curr.r][curr.c][nextSide] = nd
					heap.Push(pq, pqItem{curr.r, curr.c, nextSide, nd})
				}
			}

			// 2. Step across the doorway to the adjacent sub-room (cost 1).
			sd := stepDirs[curr.side]
			nr, nc := curr.r+sd.dr, curr.c+sd.dc
			if nr >= 0 && nr < n && nc >= 0 && nc < n {
				nd := curr.dist + 1
				if nd < dist[nr][nc][sd.toSide] {
					dist[nr][nc][sd.toSide] = nd
					heap.Push(pq, pqItem{nr, nc, sd.toSide, nd})
				}
			}
		}

		for t := 0; t < 4; t++ {
			dst := outer[t]
			dm[s][t] = dist[dst.r][dst.c][dst.side]
		}
	}

	return dm
}

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading input: %v\n", err)
		os.Exit(1)
	}

	rooms, n := parseRooms(string(data))
	fmt.Printf("Parsed %d room types (%dx%d)\n", len(rooms), n, n)

	// Level 0: mundane mode
	curr := make(map[byte]distMatrix, len(rooms))
	for name, rm := range rooms {
		curr[name] = computeMundaneDist(rm.mundane)
	}

	// Levels 1..9: initial recursive T (1) + 8 recursive expansions = 9 levels
	for level := 1; level <= 9; level++ {
		next := make(map[byte]distMatrix, len(rooms))
		for name, rm := range rooms {
			next[name] = computeRecursiveDist(rm.recursive, curr)
		}
		curr = next
	}

	fmt.Printf("Fewest steps (Left -> Right of T after 8 expansions): %d\n", curr['T'][sideLeft][sideRight])
}
