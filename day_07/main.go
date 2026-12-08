package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

type point struct {
	x, y int
}

func parsePoint(s string) point {
	parts := strings.SplitN(s, ",", 2)
	x, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
	y, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err1 != nil || err2 != nil {
		fmt.Fprintf(os.Stderr, "parse error on %q: %v %v\n", s, err1, err2)
	}
	return point{x, y}
}

func solveLinearSystem(remaining []string, locations map[string]point) {
	// Map every unknown variable name in the remaining equations to a column index.
	varIndex := make(map[string]int)
	varNames := []string{}
	getIdx := func(name string) int {
		if idx, ok := varIndex[name]; ok {
			return idx
		}
		idx := len(varNames)
		varIndex[name] = idx
		varNames = append(varNames, name)
		return idx
	}

	for _, line := range remaining {
		fields := strings.Fields(line)
		if _, ok := locations[fields[0]]; !ok {
			getIdx(fields[0])
		}
		switch fields[2] {
		case "between":
			if _, ok := locations[fields[3]]; !ok {
				getIdx(fields[3])
			}
			if _, ok := locations[fields[5]]; !ok {
				getIdx(fields[5])
			}
		default:
			if _, ok := locations[fields[4]]; !ok {
				getIdx(fields[4])
			}
		}
	}

	nVars := len(varNames)
	nEqs := len(remaining)
	if nVars == 0 {
		return
	}

	// Build augmented matrix [A | bx | by].
	mat := make([][]float64, nEqs)
	for r, line := range remaining {
		row := make([]float64, nVars+2)
		fields := strings.Fields(line)
		name := fields[0]

		addTerm := func(v string, coeff float64) {
			if p, ok := locations[v]; ok {
				row[nVars] -= coeff * float64(p.x)
				row[nVars+1] -= coeff * float64(p.y)
			} else {
				row[varIndex[v]] += coeff
			}
		}

		switch fields[2] {
		case "between":
			addTerm(name, 2)
			addTerm(fields[3], -1)
			addTerm(fields[5], -1)
		default:
			delta := parsePoint(fields[2])
			row[nVars] += float64(delta.x)
			row[nVars+1] += float64(delta.y)
			addTerm(name, 1)
			addTerm(fields[4], -1)
		}
		mat[r] = row
	}

	// Gauss-Jordan elimination to RREF.
	pivotRow := 0
	pivotCols := make([]int, 0, nVars)
	for col := 0; col < nVars && pivotRow < nEqs; col++ {
		best := pivotRow
		for r := pivotRow + 1; r < nEqs; r++ {
			if math.Abs(mat[r][col]) > math.Abs(mat[best][col]) {
				best = r
			}
		}
		if math.Abs(mat[best][col]) < 1e-9 {
			continue
		}
		mat[pivotRow], mat[best] = mat[best], mat[pivotRow]

		scale := mat[pivotRow][col]
		for c := col; c < nVars+2; c++ {
			mat[pivotRow][c] /= scale
		}

		for r := 0; r < nEqs; r++ {
			if r == pivotRow || math.Abs(mat[r][col]) < 1e-12 {
				continue
			}
			factor := mat[r][col]
			for c := col; c < nVars+2; c++ {
				mat[r][c] -= factor * mat[pivotRow][c]
			}
		}
		pivotCols = append(pivotCols, col)
		pivotRow++
	}

	// Any pivot row whose only non-zero entry on the LHS is its pivot column gives a unique value.
	for r, col := range pivotCols {
		unique := true
		for c := col + 1; c < nVars; c++ {
			if math.Abs(mat[r][c]) > 1e-7 {
				unique = false
				break
			}
		}
		if unique {
			locations[varNames[col]] = point{
				x: int(math.Round(mat[r][nVars])),
				y: int(math.Round(mat[r][nVars+1])),
			}
		}
	}
}

func resolveLocations(lines []string) map[string]point {
	locations := make(map[string]point)
	remaining := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			remaining = append(remaining, line)
		}
	}

	for len(remaining) > 0 {
		var nextRemaining []string
		progressed := false

		for _, line := range remaining {
			fields := strings.Fields(line)
			name := fields[0]

			setLoc := func(k string, val point) {
				if prev, exists := locations[k]; exists && prev != val {
					fmt.Printf("CONFLICT on %s: had %v, got %v from %s\n", k, prev, val, line)
				}
				locations[k] = val
				progressed = true
			}

			switch fields[2] {
			case "at":
				// <NAME> is at X,Y
				setLoc(name, parsePoint(fields[3]))
			case "between":
				// <NAME> is between A and B
				nameA, nameB := fields[3], fields[5]
				pM, okM := locations[name]
				pA, okA := locations[nameA]
				pB, okB := locations[nameB]
				if okA && okB {
					setLoc(name, point{x: (pA.x + pB.x) / 2, y: (pA.y + pB.y) / 2})
				} else if okM && okA {
					setLoc(nameB, point{x: 2*pM.x - pA.x, y: 2*pM.y - pA.y})
				} else if okM && okB {
					setLoc(nameA, point{x: 2*pM.x - pB.x, y: 2*pM.y - pB.y})
				} else {
					nextRemaining = append(nextRemaining, line)
				}
			default:
				// <NAME> is dx,dy from A
				nameA := fields[4]
				delta := parsePoint(fields[2])
				pM, okM := locations[name]
				pA, okA := locations[nameA]
				if okA {
					setLoc(name, point{x: pA.x + delta.x, y: pA.y + delta.y})
				} else if okM {
					setLoc(nameA, point{x: pM.x - delta.x, y: pM.y - delta.y})
				} else {
					nextRemaining = append(nextRemaining, line)
				}
			}
		}

		if !progressed {
			solveLinearSystem(nextRemaining, locations)
			break
		}
		remaining = nextRemaining
	}

	return locations
}

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading input: %v\n", err)
		os.Exit(1)
	}

	lines := strings.Split(string(data), "\n")
	locations := resolveLocations(lines)

	fmt.Printf("Resolved %d locations\n", len(locations))
	if shovel, ok := locations["SHOVEL"]; ok {
		fmt.Printf("SHOVEL: %d,%d\n", shovel.x, shovel.y)
	} else {
		fmt.Println("SHOVEL was not found!")
	}
	if xLoc, ok := locations["X"]; ok {
		fmt.Printf("X: %d,%d\n", xLoc.x, xLoc.y)
	} else {
		fmt.Println("X was not found!")
	}
}
