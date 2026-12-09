package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func parseInput(input string) (seed string, start int64, length int) {
	for _, line := range strings.Split(strings.TrimSpace(input), "\n") {
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		switch key {
		case "Seed":
			seed = val
		case "Password start":
			start, _ = strconv.ParseInt(val, 10, 64)
		case "Password length":
			length, _ = strconv.Atoi(val)
		}
	}
	return seed, start, length
}

func charAt(seed string, idx int64) byte {
	seedLen := int64(len(seed))
	for idx >= seedLen {
		rem := idx - seedLen
		// Find the step n >= 1 that produced idx: n*(n-1)/2 <= rem < n*(n+1)/2.
		lo, hi := int64(1), int64(2_000_000_000)
		for lo < hi {
			mid := (lo + hi + 1) / 2
			if mid*(mid-1)/2 <= rem {
				lo = mid
			} else {
				hi = mid - 1
			}
		}
		n := lo
		offset := rem - n*(n-1)/2
		idx = (2*n - 2) - offset
	}
	return seed[idx]
}

func generatePassword(seed string, start int64, length int) string {
	// Convert 1-based start position to 0-based index.
	startIdx := start - 1
	out := make([]byte, length)
	for i := 0; i < length; i++ {
		out[i] = charAt(seed, startIdx+int64(i))
	}
	return string(out)
}

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading input: %v\n", err)
		os.Exit(1)
	}

	seed, start, length := parseInput(string(data))
	fmt.Printf("Part 1 password: %s\n", generatePassword(seed, start, length))
	fmt.Printf("Part 2 password: %s\n", generatePassword(seed, start+100000000000000, length))
}
