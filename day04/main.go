package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

func main() {
	inputBytes, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	input := strings.TrimSpace(string(inputBytes))

	start := time.Now()
	p1 := part1(input)
	fmt.Printf("Part1 input is %d (%s)\n", p1, ms(time.Since(start)))

	start = time.Now()
	p2 := part2(input)
	fmt.Printf("Part2 input is %d (%s)\n", p2, ms(time.Since(start)))
}

func ms(d time.Duration) string {
	return fmt.Sprintf("%010.6fms", float64(d)/float64(time.Millisecond))
}

func part1(data string) int {
	count := 0

	for line := range strings.Lines(string(data)) {
		line = strings.TrimSpace(line)
		count += solveBarcode(line)
	}

	return count
}

func solveBarcode(line string) int {
	length := len(line)

	for size := 1; size <= length; size++ {
		valid := true
		for pos := range size {
			seen := map[byte]bool{}

			for i := pos; i < length; i += size {
				char := line[i]

				if char != '?' {
					seen[line[i]] = true
				}
			}

			if len(seen) > 1 {
				valid = false
				break
			}
		}

		if valid {
			return size
		}
	}

	log.Fatalf("Barcode repeat length not found: %#v", line)
	return -12345
}

func part2(data string) int {
	data = strings.ReplaceAll(data, "\n", "")
	return solveBarcode(data)
}
