package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type numCount struct {
	num   int
	count int
}

func countNumbers(filename string) (map[int]int, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	counts := make(map[int]int)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue // skip blank lines
		}

		num, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("invalid number %q: %w", line, err)
		}

		counts[num]++
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return counts, nil
}

func printAndMultiply(label string, entries []numCount) {
	fmt.Println(label)
	product := 1
	for _, entry := range entries {
		fmt.Printf("%d appears %d time(s)\n", entry.num, entry.count)
		product *= entry.num
	}
	fmt.Printf("Product: %d\n", product)
}

func main() {
	counts, err := countNumbers("input.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	results := make([]numCount, 0, len(counts))
	for num, count := range counts {
		results = append(results, numCount{num: num, count: count})
	}

	slices.SortFunc(results, func(a, b numCount) int {
		if a.count != b.count {
			return cmp.Compare(b.count, a.count) // descending by count
		}
		return cmp.Compare(a.num, b.num) // tie-breaker: ascending by number
	})

	printAndMultiply("Most frequent:", results[:min(3, len(results))])
	printAndMultiply("Least frequent:", results[max(0, len(results)-3):])
}
