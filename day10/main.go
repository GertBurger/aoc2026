package main

import (
	"fmt"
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

type Point struct {
	x int
	y int
}

func (p Point) Add(p2 Point) Point {
	return Point{x: p.x + p2.x, y: p.y + p2.y}
}

func (p Point) AddXY(x, y int) Point {
	return Point{x: p.x + x, y: p.y + y}
}

func (b *Board) Get(p Point) string {
	return b.GetXY(p.x, p.y)
}

func (b *Board) GetXY(x, y int) string {
	tile, hasPosition := b.m[[2]int{x, y}]

	if hasPosition {
		return tile
	}

	return ""
}

func (b *Board) Set(p Point, tile string) {
	b.SetXY(p.x, p.y, tile)
}

func (b *Board) SetXY(x, y int, tile string) {
	b.m[[2]int{x, y}] = tile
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

func parseBoards(data string) []Board {
	boards := []Board{}

	for block := range strings.SplitSeq(data, "\n\n") {
		board := parseBoard(block)
		boards = append(boards, board)
	}

	return boards
}

func solveBoard(board *Board) int {
	robots := findOnBoard(board, "@")
	shields := findOnBoard(board, "S")

	total := 0

	for _, robot := range robots {
		for _, shield := range shields {
			path := shortestPath(board, robot, shield)
			total += len(path)
		}
	}

	return total
}

func findOnBoard(board *Board, target string) []Point {
	positions := []Point{}
	for y := range board.my {
		for x := range board.mx {
			tile := board.GetXY(x, y)
			if tile == target {
				positions = append(positions, Point{x, y})
			}
		}
	}
	return positions
}

func shortestPath(board *Board, start Point, end Point) []Point {
	dirs := [4]Point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

	dist := map[Point]int{start: 0}
	queue := []Point{start}
	prev := map[Point]Point{}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		if cur == end {
			path := []Point{}

			pcur := end
			for pcur != start {
				path = append(path, prev[pcur])
				pcur = prev[pcur]
			}

			slices.Reverse(path)
			return path
		}

		for _, dir := range dirs {
			next := cur.Add(dir)
			cell := board.Get(next)

			if cell != "." && cell != "S" {
				continue
			}

			if _, hasSeen := dist[next]; hasSeen {
				continue
			}

			dist[next] = dist[cur] + 1
			prev[next] = cur
			queue = append(queue, next)
		}
	}

	return []Point{}
}

func printBoard(board *Board) {
	fmt.Print("\n")
	for y := 0; y < board.my; y++ {
		for x := 0; x < board.mx; x++ {
			fmt.Print(board.GetXY(x, y))
		}
		fmt.Print("\n")
	}
	fmt.Print("\n")
}

func part1(data string) int {
	total := 1
	boards := parseBoards(data)

	for _, board := range boards {
		score := solveBoard(&board)
		total *= score
	}

	return total
}

func part2(data string) int {
	total := 1
	boards := parseBoards(data)

	for _, board := range boards {
		score := solveBoard(&board)
		total *= score
	}

	return total
}
