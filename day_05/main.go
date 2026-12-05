package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func parseButtons(input string) []string {
	fields := strings.Fields(input)
	buttons := make([]string, 0, len(fields))
	for _, f := range fields {
		btn := strings.TrimPrefix(f, "[")
		btn = strings.TrimSuffix(btn, "]")
		buttons = append(buttons, btn)
	}
	return buttons
}

func applyButton(val int, btn string) int {
	switch {
	case btn == "bksp":
		return val / 10
	case btn == "oct":
		octStr := strconv.FormatInt(int64(val), 8)
		res, _ := strconv.Atoi(octStr)
		return res
	case strings.HasPrefix(btn, "*"):
		a, _ := strconv.Atoi(btn[1:])
		return val * a
	case strings.HasPrefix(btn, "/"):
		a, _ := strconv.Atoi(btn[1:])
		return val / a
	case strings.Contains(btn, "->"):
		parts := strings.SplitN(btn, "->", 2)
		replaced := strings.ReplaceAll(strconv.Itoa(val), parts[0], parts[1])
		res, _ := strconv.Atoi(replaced)
		return res
	default:
		// [A]: append A to the displayed value (or replace 0 with A).
		if val == 0 {
			res, _ := strconv.Atoi(btn)
			return res
		}
		res, _ := strconv.Atoi(strconv.Itoa(val) + btn)
		return res
	}
}

func reachableNumbers(buttons []string, maxVal int) map[int]bool {
	seen := make(map[int]bool)
	frontier := []int{0}

	for step := 1; len(frontier) > 0; step++ {
		var nextFrontier []int
		for _, val := range frontier {
			for _, btn := range buttons {
				next := applyButton(val, btn)
				if next <= maxVal && !seen[next] {
					seen[next] = true
					nextFrontier = append(nextFrontier, next)
				}
			}
		}
		frontier = nextFrontier
		fmt.Printf("After %d press(es): %d new, %d total unique\n", step, len(frontier), len(seen))
	}

	return seen
}

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading input: %v\n", err)
		os.Exit(1)
	}

	buttons := parseButtons(string(data))
	seen := reachableNumbers(buttons, 9999)

	numbers := make([]int, 0, len(seen))
	sum := 0
	for n := range seen {
		numbers = append(numbers, n)
		sum += n
	}
	slices.Sort(numbers)

	fmt.Printf("Unique numbers reachable (up to 4 digits): %d\n", len(numbers))
	fmt.Printf("Sum of reachable numbers: %d\n", sum)
}
