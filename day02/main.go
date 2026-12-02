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

func part1(data string) int {
	total := 0
	order := "roygbv"
	pos := 'r'

	for _, char := range data {
		cp := strings.IndexRune(order, pos)
		np := strings.IndexRune(order, char)

		if cp == -1 || np == -1 {
			log.Fatalf("cp is %d and np is %d", cp, np)
		}

		if np == cp {
			total += len(order)
		} else {
			total += ((np - cp) + len(order)) % len(order)
		}

		pos = char
	}

	return total
}

func part2(data string) int {
	nd := ""
	best := 0
	besti := -1

	used := make([]bool, len(data))

	for range len(data) {
		for i, char := range data {
			if used[i] {
				continue
			}
			cur := part1(nd + string(char))

			if cur > best {
				best = cur
				besti = i
			}

		}
		nd += string(data[besti])
		used[besti] = true
	}

	return part1(nd)
}
