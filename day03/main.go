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
	grid, sx, sy := makeGrid(data)
	return countSquares(grid, sx, sy)
}

func part2(data string) int {
	return 0
}

func makeGrid(input string) ([][]byte, int, int) {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	grid := make([][]byte, len(lines))
	for y, line := range lines {
		grid[y] = []byte(line)
	}

	return grid, len(grid[0]), len(grid)
}

func countSquares(grid [][]byte, sx int, sy int) int {
	count := 0
	for x := range sx - 1 {
		for y := range sy - 1 {
			if grid[y][x] != '#' {
				continue
			}

			for size := range sx - x - 1 {
				if isSquare(grid, sx, sy, x, y, size+1) {
					count++
				}
			}
		}
	}

	return count
}

func isSquare(grid [][]byte, sx, sy, x, y, size int) bool {
	if size < 1 {
		log.Panicf("Size %d is smaller than 1", size)
	}

	x2 := x + size
	y2 := y + size

	if x2 >= sx || y2 >= sy {
		return false
	}

	return grid[y][x] == '#' && grid[y][x2] == '#' && grid[y2][x] == '#' && grid[y2][x2] == '#'
}
