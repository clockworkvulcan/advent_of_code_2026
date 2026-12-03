package main

import (
	"fmt"
	"os"
	"strings"
)

const pattern = "roygbv"

func totalDistance(input string) (int, error) {
	currPos := 0 // starts at 'r'
	total := 0

	for _, ch := range strings.TrimSpace(input) {
		nextPos := strings.IndexRune(pattern, ch)
		if nextPos == -1 {
			return 0, fmt.Errorf("unexpected character %q", ch)
		}

		dist := (nextPos - currPos + len(pattern)) % len(pattern)
		if dist == 0 {
			dist = len(pattern)
		}

		total += dist
		currPos = nextPos
	}

	return total, nil
}

func rearrangeForMax(input string) string {
	counts := make(map[rune]int)
	for _, ch := range strings.TrimSpace(input) {
		counts[ch]++
	}

	var b strings.Builder
	for _, ch := range "rvbgyo" {
		b.WriteString(strings.Repeat(string(ch), counts[ch]))
	}
	return b.String()
}

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading input: %v\n", err)
		os.Exit(1)
	}

	total, err := totalDistance(string(data))
	if err != nil {
		fmt.Fprintf(os.Stderr, "error processing input: %v\n", err)
		os.Exit(1)
	}

	maxTotal, err := totalDistance(rearrangeForMax(string(data)))
	if err != nil {
		fmt.Fprintf(os.Stderr, "error processing rearranged input: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Total distance: %d\n", total)
	fmt.Printf("Max distance: %d\n", maxTotal)
}
