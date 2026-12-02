package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	inputBytes, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	input := strings.TrimSpace(string(inputBytes))

	fmt.Printf("\n\nPart1 input is %d\n", part1(input))
	fmt.Printf("Part2 input is %d\n\n\n", part2(input))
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
