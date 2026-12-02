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
	fmt.Printf("\n\nPart1 input is %d (%s)\n", p1, ms(time.Since(start)))

	start = time.Now()
	p2 := part2(input)
	fmt.Printf("Part2 input is %d (%s)\n\n\n", p2, ms(time.Since(start)))
}

func ms(d time.Duration) string {
	return fmt.Sprintf("%010.6fms", float64(d)/float64(time.Millisecond))
}

func distance(length int, start int, end int) int {
	if start < 0 || start >= length {
		log.Fatalf("Start is %d", start)
	}

	if end < 0 || end >= length {
		log.Fatalf("End is %d", end)
	}

	if start == end {
		return length
	}

	return ((end - start) + length) % length
}

const order = "roygbv"

var colorIndex = func() (t [256]int) {
	for i := range t {
		t[i] = -1234
	}

	for i := range len(order) {
		t[order[i]] = i
	}

	return
}()

func part1(data string) int {
	total := 0
	length := len(order)

	start := 0

	for i := range len(data) {
		char := data[i]
		end := colorIndex[char]
		total += distance(length, start, end)
		start = end
	}

	return total
}

func part2(data string) int {
	best := 0
	besti := -1
	start := 0
	total := 0
	length := len(order)

	used := make([]bool, len(data))

	for range len(data) {
		for i := range len(data) {
			char := data[i]
			if used[i] {
				continue
			}

			end := colorIndex[char]
			cur := distance(length, start, end)

			if cur > best {
				best = cur
				besti = i
			}

		}

		newPos := data[besti]
		used[besti] = true
		start = colorIndex[newPos]
		total += best
		best = 0
	}

	return total
}
