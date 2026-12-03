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
	return countSquares(grid, sx, sy, false)
}

func part2(data string) int {
	grid, sx, sy := makeGrid(data)
	return countSquares(grid, sx, sy, true)
}

func makeGrid(input string) ([][]byte, int, int) {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	grid := make([][]byte, len(lines))
	for y, line := range lines {
		grid[y] = []byte(line)
	}

	return grid, len(grid[0]), len(grid)
}

func countSquares(grid [][]byte, sx int, sy int, rotated bool) int {
	count := 0
	for y := range sy - 1 {
		for x := range sx - 1 {
			if grid[y][x] != '#' {
				continue
			}

			for size := range sx {
				if rotated {
					count += countSquareRotated(grid, sx, sy, x, y, size+1)
				} else {
					if isSquare(grid, sx, sy, x, y, size+1) {
						count++
					}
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

func countSquareRotated(grid [][]byte, sx, sy, x1, y1, size int) int {
	if size < 1 {
		log.Panicf("Size %d is smaller than 1", size)
	}
	// log.Printf("")
	// log.Printf("size=%d (%d, %d)", size, x1, y1)

	count := 0

	for a := 1; a <= size; a++ {
		b := size - a
		// log.Printf(" first=%d second=%d", a, b)

		x2 := x1 + a
		y2 := y1 + b

		x3 := x2 - b
		y3 := y2 + a

		x4 := x3 - a
		y4 := y3 - b

		// log.Printf("  (%d,%d) (%d, %d)", x1, y1, x2, y2)
		// log.Printf("  (%d,%d) (%d, %d)", x4, y4, x3, y3)

		if x1 < 0 || y1 < 0 || x2 < 0 || y2 < 0 || x3 < 0 || y3 < 0 || x4 < 0 || y4 < 0 {
			continue
		}

		if x1 >= sx || y1 >= sy || x2 >= sx || y2 >= sy || x3 >= sx || y3 >= sy || x4 >= sx || y4 >= sy {
			continue
		}

		if grid[y1][x1] == '#' && grid[y2][x2] == '#' && grid[y3][x3] == '#' && grid[y4][x4] == '#' {
			count += 1
		}
	}

	return count
}
