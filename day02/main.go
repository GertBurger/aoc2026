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

	fmt.Printf("Part1 input is %d\n", part1(input))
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
