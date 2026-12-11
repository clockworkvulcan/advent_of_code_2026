package main

import (
	"container/heap"
	"fmt"
	"math"
	"os"
	"strings"
)

type pos struct {
	r, c int
}

const inf = math.MaxInt / 4

func parseRegions(input string) [][]string {
	var regions [][]string
	var curr []string
	for _, line := range strings.Split(strings.TrimSpace(input), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			if len(curr) > 0 {
				regions = append(regions, curr)
				curr = nil
			}
			continue
		}
		curr = append(curr, line)
	}
	if len(curr) > 0 {
		regions = append(regions, curr)
	}
	return regions
}

func bfsDistances(grid []string, start pos, targets []pos) []int {
	rows := len(grid)
	cols := len(grid[0])

	dist := make([][]int, rows)
	for r := range dist {
		dist[r] = make([]int, cols)
		for c := range dist[r] {
			dist[r][c] = -1
		}
	}

	queue := []pos{start}
	dist[start.r][start.c] = 0
	dirs := [4]pos{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		d := dist[curr.r][curr.c]

		for _, dir := range dirs {
			nr, nc := curr.r+dir.r, curr.c+dir.c
			if nr < 0 || nr >= rows || nc < 0 || nc >= cols {
				continue
			}
			if grid[nr][nc] == '#' || dist[nr][nc] != -1 {
				continue
			}
			dist[nr][nc] = d + 1
			queue = append(queue, pos{nr, nc})
		}
	}

	res := make([]int, len(targets))
	for i, t := range targets {
		if dist[t.r][t.c] == -1 {
			res[i] = inf
		} else {
			res[i] = dist[t.r][t.c]
		}
	}
	return res
}

// hungarian returns the minimum cost of a 1-to-1 assignment on an n x m (n <= m) matrix.
func hungarian(cost [][]int) int {
	n := len(cost)
	m := len(cost[0])
	u := make([]int, n+1)
	v := make([]int, m+1)
	p := make([]int, m+1)
	way := make([]int, m+1)

	for i := 1; i <= n; i++ {
		p[0] = i
		j0 := 0
		minv := make([]int, m+1)
		used := make([]bool, m+1)
		for j := 0; j <= m; j++ {
			minv[j] = inf
		}

		for {
			used[j0] = true
			i0 := p[j0]
			delta := inf
			j1 := 0
			for j := 1; j <= m; j++ {
				if used[j] {
					continue
				}
				cur := cost[i0-1][j-1] - u[i0] - v[j]
				if cur < minv[j] {
					minv[j] = cur
					way[j] = j0
				}
				if minv[j] < delta {
					delta = minv[j]
					j1 = j
				}
			}
			for j := 0; j <= m; j++ {
				if used[j] {
					u[p[j]] += delta
					v[j] -= delta
				} else {
					minv[j] -= delta
				}
			}
			j0 = j1
			if p[j0] == 0 {
				break
			}
		}

		for {
			j1 := way[j0]
			p[j0] = p[j1]
			j0 = j1
			if j0 == 0 {
				break
			}
		}
	}

	return -v[0]
}

func minMovesForRegion(grid []string) int {
	var robots, shelters []pos
	for r, row := range grid {
		for c := 0; c < len(row); c++ {
			switch row[c] {
			case '@':
				robots = append(robots, pos{r, c})
			case 'S':
				shelters = append(shelters, pos{r, c})
			}
		}
	}

	cost := make([][]int, len(robots))
	for i, robot := range robots {
		cost[i] = bfsDistances(grid, robot, shelters)
	}
	return hungarian(cost)
}

type astarNode struct {
	key string
	g   int
	f   int
}

type minHeap []astarNode

func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return h[i].f < h[j].f || (h[i].f == h[j].f && h[i].g < h[j].g) }
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *minHeap) Push(x any)        { *h = append(*h, x.(astarNode)) }
func (h *minHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

func distToNearestShelter(grid []string, shelters []pos) [][]int {
	rows := len(grid)
	cols := len(grid[0])
	dist := make([][]int, rows)
	for r := range dist {
		dist[r] = make([]int, cols)
		for c := range dist[r] {
			dist[r][c] = -1
		}
	}

	queue := make([]pos, 0, len(shelters))
	for _, s := range shelters {
		dist[s.r][s.c] = 0
		queue = append(queue, s)
	}

	dirs := [4]pos{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		d := dist[curr.r][curr.c]
		for _, dir := range dirs {
			nr, nc := curr.r+dir.r, curr.c+dir.c
			if nr < 0 || nr >= rows || nc < 0 || nc >= cols {
				continue
			}
			if grid[nr][nc] == '#' || dist[nr][nc] != -1 {
				continue
			}
			dist[nr][nc] = d + 1
			queue = append(queue, pos{nr, nc})
		}
	}
	return dist
}

func encodePositions(ps []pos) string {
	b := make([]byte, len(ps)*2)
	for i, p := range ps {
		b[2*i] = byte(p.r)
		b[2*i+1] = byte(p.c)
	}
	return string(b)
}

func minSyncedMovesForRegion(grid []string) int {
	rows := len(grid)
	cols := len(grid[0])
	var robots, shelters []pos
	for r, row := range grid {
		for c := 0; c < len(row); c++ {
			switch row[c] {
			case '@':
				robots = append(robots, pos{r, c})
			case 'S':
				shelters = append(shelters, pos{r, c})
			}
		}
	}

	distToS := distToNearestShelter(grid, shelters)
	heuristic := func(ps []pos) int {
		h := 0
		for _, p := range ps {
			if distToS[p.r][p.c] > h {
				h = distToS[p.r][p.c]
			}
		}
		return h
	}

	startKey := encodePositions(robots)
	gScore := map[string]int{startKey: 0}
	pq := &minHeap{{key: startKey, g: 0, f: heuristic(robots)}}
	heap.Init(pq)

	dirs := [4]pos{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	nRobots := len(robots)
	curr := make([]pos, nRobots)
	next := make([]pos, nRobots)

	for pq.Len() > 0 {
		item := heap.Pop(pq).(astarNode)
		if item.g > gScore[item.key] {
			continue
		}

		allAtShelter := true
		for i := 0; i < nRobots; i++ {
			r := int(item.key[2*i])
			c := int(item.key[2*i+1])
			curr[i] = pos{r, c}
			if grid[r][c] != 'S' {
				allAtShelter = false
			}
		}
		if allAtShelter {
			return item.g
		}

		for _, dir := range dirs {
			merged := false
			for i := 0; i < nRobots; i++ {
				nr, nc := curr[i].r+dir.r, curr[i].c+dir.c
				if nr >= 0 && nr < rows && nc >= 0 && nc < cols && grid[nr][nc] != '#' {
					next[i] = pos{nr, nc}
				} else {
					next[i] = curr[i]
				}
				// Two robots at the exact same position can never separate onto distinct shelters.
				for j := 0; j < i; j++ {
					if next[j] == next[i] {
						merged = true
						break
					}
				}
				if merged {
					break
				}
			}
			if merged {
				continue
			}

			nextKey := encodePositions(next)
			nextG := item.g + 1
			if prev, ok := gScore[nextKey]; !ok || nextG < prev {
				gScore[nextKey] = nextG
				heap.Push(pq, astarNode{
					key: nextKey,
					g:   nextG,
					f:   nextG + heuristic(next),
				})
			}
		}
	}

	return -1
}

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading input: %v\n", err)
		os.Exit(1)
	}

	regions := parseRegions(string(data))

	fmt.Println("--- Part 1 ---")
	p1Total, p1Product := 0, 1
	for i, region := range regions {
		moves := minMovesForRegion(region)
		fmt.Printf("Region %d: %d moves\n", i+1, moves)
		p1Total += moves
		p1Product *= moves
	}
	fmt.Printf("Total: %d, Product: %d\n", p1Total, p1Product)

	fmt.Println("--- Part 2 ---")
	p2Total, p2Product := 0, 1
	for i, region := range regions {
		moves := minSyncedMovesForRegion(region)
		fmt.Printf("Region %d: %d moves\n", i+1, moves)
		p2Total += moves
		p2Product *= moves
	}
	fmt.Printf("Total: %d, Product: %d\n", p2Total, p2Product)
}
