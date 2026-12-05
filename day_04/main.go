package main

import (
	"fmt"
	"os"
	"strings"
)

// shortestPattern returns the shortest repeating pattern (the printer instruction)
// that matches every non-'?' character in barcode.
func shortestPattern(barcode string) string {
	for k := 1; k <= len(barcode); k++ {
		pattern := make([]byte, k)
		valid := true

		for offset := 0; offset < k; offset++ {
			var ch byte
			for i := offset; i < len(barcode); i += k {
				if barcode[i] == '?' {
					continue
				}
				if ch == 0 {
					ch = barcode[i]
				} else if ch != barcode[i] {
					valid = false
					break
				}
			}
			if !valid {
				break
			}
			if ch == 0 {
				// Any valid color ('r', 'o', 'y', 'g', 'b', 'v') works when all positions are '?'.
				ch = 'r'
			}
			pattern[offset] = ch
		}

		if valid {
			return string(pattern)
		}
	}
	return ""
}

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading input: %v\n", err)
		os.Exit(1)
	}

	replacer := strings.NewReplacer("\r", "", "\n", "")
	barcode := replacer.Replace(string(data))
	instruction := shortestPattern(barcode)
	fmt.Printf("instruction: %s\n", instruction)
	fmt.Printf("total instructions: %d\n", len(instruction))
}
