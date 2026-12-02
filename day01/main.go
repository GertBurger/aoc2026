package main

import (
	"cmp"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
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

func byFrequency(data string) []int {
	counts := make(map[int]int)

	for _, s := range strings.Fields(data) {
		n, err := strconv.Atoi(s)
		if err != nil {
			log.Fatal(err)
		}

		counts[n]++
	}

	return slices.SortedFunc(maps.Keys(counts), func(a, b int) int {
		return cmp.Compare(counts[a], counts[b])
	})
}

func part1(data string) int {
	keys := byFrequency(data)
	return keys[0] * keys[1] * keys[2]
}

func part2(data string) int {
	keys := byFrequency(data)
	n := len(keys)
	return keys[n-3] * keys[n-2] * keys[n-1]
}
