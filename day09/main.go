package main

import (
	"fmt"
	"log"
	"slices"
	"strings"
)

type (
	BoardMap = map[[2]int]string
	Board    struct {
		m  BoardMap
		mx int
		my int
	}
)

func (b *Board) Get(x, y int) string {
	tile, hasPosition := b.m[[2]int{x, y}]

	if hasPosition {
		return tile
	}

	return ""
}

func (b *Board) Set(x, y int, tile string) {
	b.m[[2]int{x, y}] = tile
}

type Mask = [4]int

var TileConnections = map[string]Mask{
	"|": {1, 0, 1, 0},
	"-": {0, 1, 0, 1},
	"F": {0, 1, 1, 0},
	"7": {0, 0, 1, 1},
	"L": {1, 1, 0, 0},
	"J": {1, 0, 0, 1},
	"#": {0, 0, 0, 0},
	".": {1, 1, 1, 1},
}

func parseBoard(data string) Board {
	board := Board{m: BoardMap{}}
	y := 0

	for line := range strings.Lines(data) {
		line = strings.TrimSpace(line)
		for x, v := range line {
			board.m[[2]int{x, y}] = string(v)
		}

		board.mx = len(line)

		y++
	}

	board.my = y
	return board
}

func printBoard(board Board) {
	fmt.Print("\n")
	for y := 0; y < board.my; y++ {
		for x := 0; x < board.mx; x++ {
			fmt.Print(board.Get(x, y))
		}
		fmt.Print("\n")
	}
	fmt.Print("\n")
}

func calcPrintTime(board Board) int {
	total := 0
	costs := map[string]int{
		"|": 2,
		"-": 3,
		"F": 5,
		"7": 7,
		"L": 11,
		"J": 13,
		"#": 0,
		".": 0,
	}
	for y := range board.my {
		for x := range board.mx {
			tile := board.Get(x, y)
			if cost, hasCost := costs[tile]; hasCost {
				total += (1 + y + x*1000) * cost
			} else {
				log.Fatalf("Unknown block %s", tile)
			}
		}
	}

	return total
}

func findOnBoard(board Board, target string) [][2]int {
	positions := [][2]int{}
	for y := range board.my {
		for x := range board.mx {
			tile := board.Get(x, y)
			if tile == target {
				positions = append(positions, [2]int{x, y})
			}
		}
	}
	return positions
}

func solveBoard(board *Board) {
	var makeProgress bool

	for range 20 {
		makeProgress = false
		empties := findOnBoard(*board, ".")
		for _, empty := range empties {
			x := empty[0]
			y := empty[1]
			fmt.Print("\n")
			possibilities := findPossibilities(board, x, y)

			if len(possibilities) > 1 {
				// log.Fatalf("Too many possibilities for (%d, %d): %v", x, y, possibilities)
				continue
			}

			if len(possibilities) == 1 {
				ct := board.Get(x, y)
				fmt.Printf("Replacing %s at (%d, %d) with %s\n", ct, x, y, possibilities[0])
				board.Set(x, y, possibilities[0])
				makeProgress = true
			}
		}

		if !makeProgress {
			break
		}
	}

	if makeProgress {
		fmt.Print("Ran out of cycles to solve board\n")
	}
}

func findPossibilities(board *Board, x, y int) []string {
	possibilities := []string{}
	neighbours := getNeighbours(board, x, y)
	connections := neighboursToConnect(neighbours)

	// Required connections (to align with existing neighbours)
	// Possible future connections, empty space that could be anything
	// Tile must attach to required connections. Could only be one...
	//

	required := Mask{}
	for i := range 4 {
		required[i] = 1
		if connections[i] == 0 || neighbours[i] == "." {
			required[i] = 0
		}
	}

	fmt.Printf("(%d, %d)\nneighbours  %v\nconnections %v\n   required %v\n", x, y, neighbours, connections, required)
tc:
	for tile, tc := range TileConnections {
		if tile == "." {
			continue
		}
		fmt.Printf(" checking %s %v\n", tile, tc)

		numConnections := 0

		for i := range 4 {
			if tc[i] == 1 {
				if connections[i] == 0 {
					fmt.Printf("  no possible connection at %d\n", i)
					continue tc
				}
				numConnections++
			}
		}

		for i := range 4 {
			if required[i] == 1 && tc[i] == 0 {
				fmt.Printf("  no required connection at %d\n", i)
				continue tc
			}
		}

		if numConnections < 2 {
			fmt.Printf("   insufficient connections for %s\n", tile)
			continue tc
		}

		if numConnections > 2 {
			fmt.Printf("   too many connections for %s\n", tile)
			continue tc
		}

		fmt.Printf("   using tile %s\n", tile)
		possibilities = append(possibilities, tile)
	}
	return possibilities
}

func getNeighbours(board *Board, x, y int) [4]string {
	tiles := [4]string{}
	deltas := [][2]int{
		{0, -1},
		{1, 0},
		{0, 1},
		{-1, 0},
	}
	for i, delta := range deltas {
		dx := delta[0]
		dy := delta[1]

		tile := board.Get(x+dx, y+dy)

		if tile == "" {
			tile = " "
		}

		tiles[i] = tile
	}

	return tiles
}

func neighboursToConnect(neighbours [4]string) Mask {
	compat := [4][]string{
		{"7", "F", "|", "."}, // TOP
		{"7", "J", "-", "."}, // RIGHT
		{"J", "L", "|", "."}, // BOTTOM
		{"F", "L", "-", "."}, // LEFT
	}

	mask := Mask{}
	for i := range 4 {
		if slices.Contains(compat[i], neighbours[i]) {
			mask[i] = 1
		} else {
			mask[i] = 0
		}
	}

	return mask
}

func part1(data string) int {
	board := parseBoard(data)
	printBoard(board)
	solveBoard(&board)
	printBoard(board)
	return calcPrintTime(board)
}

func part2(data string) int {
	return 0
}
