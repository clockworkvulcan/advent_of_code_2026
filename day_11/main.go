package main

import (
	"fmt"
	"math/big"
	"os"
	"slices"
	"strconv"
	"strings"
)

type interval struct {
	lo, hi int64
}

func mergeIntervals(ivs []interval) []interval {
	if len(ivs) == 0 {
		return nil
	}
	slices.SortFunc(ivs, func(a, b interval) int {
		if a.lo != b.lo {
			if a.lo < b.lo {
				return -1
			}
			return 1
		}
		if a.hi < b.hi {
			return -1
		}
		if a.hi > b.hi {
			return 1
		}
		return 0
	})
	merged := []interval{ivs[0]}
	for _, iv := range ivs[1:] {
		last := &merged[len(merged)-1]
		if iv.lo <= last.hi+1 {
			if iv.hi > last.hi {
				last.hi = iv.hi
			}
		} else {
			merged = append(merged, iv)
		}
	}
	return merged
}

func evalCondition(cond string, acc int64) bool {
	fields := strings.Fields(cond)
	// Expected: "acc < M" or "acc > M"
	val, _ := strconv.ParseInt(fields[2], 10, 64)
	switch fields[1] {
	case "<":
		return acc < val
	case ">":
		return acc > val
	default:
		panic("unexpected operator: " + fields[1])
	}
}

func evalAssignment(assign string, acc int64) int64 {
	// Strip "acc = " and parse either "acc + N" or "N - acc"
	expr := strings.TrimPrefix(assign, "acc = ")
	fields := strings.Fields(expr)
	if fields[0] == "acc" {
		n, _ := strconv.ParseInt(fields[2], 10, 64)
		return acc + n
	}
	n, _ := strconv.ParseInt(fields[0], 10, 64)
	return n - acc
}

func runProgram(input string, initial int64) int64 {
	acc := initial
	for _, line := range strings.Split(strings.TrimSpace(input), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		assign := line
		if parts := strings.SplitN(line, " if ", 2); len(parts) == 2 {
			assign = parts[0]
			if !evalCondition(parts[1], acc) {
				continue
			}
		}

		acc = evalAssignment(assign, acc)
	}
	return acc
}

func invertAssignmentInterval(assign string, iv interval) interval {
	expr := strings.TrimPrefix(assign, "acc = ")
	fields := strings.Fields(expr)
	if fields[0] == "acc" {
		n, _ := strconv.ParseInt(fields[2], 10, 64)
		return interval{iv.lo - n, iv.hi - n}
	}
	n, _ := strconv.ParseInt(fields[0], 10, 64)
	return interval{n - iv.hi, n - iv.lo}
}

func findStartingIntervals(input string, target int64) []interval {
	var lines []string
	for _, line := range strings.Split(strings.TrimSpace(input), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			lines = append(lines, line)
		}
	}

	possible := []interval{{target, target}}
	for i := len(lines) - 1; i >= 0; i-- {
		line := lines[i]
		assign := line
		var condOp string
		var condVal int64
		hasIf := false
		if parts := strings.SplitN(line, " if ", 2); len(parts) == 2 {
			assign = parts[0]
			cf := strings.Fields(parts[1])
			condOp = cf[1]
			condVal, _ = strconv.ParseInt(cf[2], 10, 64)
			hasIf = true
		}

		var nextPossible []interval
		for _, iv := range possible {
			// Branch 1: assignment ran.
			before := invertAssignmentInterval(assign, iv)
			if !hasIf {
				nextPossible = append(nextPossible, before)
			} else if condOp == "<" {
				if before.hi >= condVal {
					before.hi = condVal - 1
				}
				if before.lo <= before.hi {
					nextPossible = append(nextPossible, before)
				}
			} else { // ">"
				if before.lo <= condVal {
					before.lo = condVal + 1
				}
				if before.lo <= before.hi {
					nextPossible = append(nextPossible, before)
				}
			}

			// Branch 2: if statement was skipped.
			if hasIf {
				skipped := iv
				if condOp == "<" {
					// Condition false => acc >= condVal
					if skipped.lo < condVal {
						skipped.lo = condVal
					}
				} else {
					// Condition false => acc <= condVal
					if skipped.hi > condVal {
						skipped.hi = condVal
					}
				}
				if skipped.lo <= skipped.hi {
					nextPossible = append(nextPossible, skipped)
				}
			}
		}
		possible = mergeIntervals(nextPossible)
	}

	return possible
}

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading input: %v\n", err)
		os.Exit(1)
	}

	input := string(data)
	acc := runProgram(input, 2026)
	fmt.Printf("Part 1 final acc: %d\n", acc)

	intervals := findStartingIntervals(input, 2026)
	fmt.Printf("Part 2 intervals: %d\n", len(intervals))
	// Sanity-check boundary values forward through the program.
	if len(intervals) > 0 {
		first, last := intervals[0], intervals[len(intervals)-1]
		if runProgram(input, first.lo) != 2026 || runProgram(input, first.lo-1) == 2026 ||
			runProgram(input, first.hi) != 2026 || runProgram(input, last.hi) != 2026 {
			fmt.Fprintln(os.Stderr, "sanity check failed!")
			os.Exit(1)
		}
	}

	totalCount := big.NewInt(0)
	totalSum := big.NewInt(0)
	for _, iv := range intervals {
		count := big.NewInt(0).Sub(big.NewInt(iv.hi), big.NewInt(iv.lo))
		count.Add(count, big.NewInt(1))
		totalCount.Add(totalCount, count)

		// sum = (lo + hi) * count / 2
		sum := big.NewInt(0).Add(big.NewInt(iv.lo), big.NewInt(iv.hi))
		sum.Mul(sum, count)
		sum.Div(sum, big.NewInt(2))
		totalSum.Add(totalSum, sum)
	}
	fmt.Printf("Part 2 total starting locations: %s\n", totalCount.String())
	fmt.Printf("Part 2 sum of starting locations: %s\n", totalSum.String())
}
