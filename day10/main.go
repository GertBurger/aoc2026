package main

import (
	"container/heap"
	"fmt"
	"log"
	"slices"
	"strings"
	"time"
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

func solveBoard1(board *Board) int {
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

type Positions = []Point

type stateKey [16]uint16

func mk(positions Positions) stateKey {
	if len(positions) > len(stateKey{}) {
		panic(fmt.Sprintf("mk: %d robots, at most %d supported", len(positions), len(stateKey{})))
	}

	var key stateKey
	for i, p := range positions {
		key[i] = uint16(p.y<<7 | p.x)
	}

	return key
}

type QueueEntry struct {
	positions Positions
	score     int
}

type PQ []QueueEntry

func (q PQ) Len() int           { return len(q) }
func (q PQ) Less(i, j int) bool { return q[i].score < q[j].score }
func (q PQ) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *PQ) Push(x any)        { *q = append(*q, x.(QueueEntry)) }
func (q *PQ) Pop() any {
	old := *q
	e := old[len(old)-1]
	*q = old[:len(old)-1]
	return e
}

func solveBoard2(board *Board) int {
	dirs := [4]Point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	robots := findOnBoard(board, "@")
	shields := findOnBoard(board, "S")
	log.Printf("Robots start at %v", robots)
	dist := map[stateKey]int{mk(robots): 0}
	queue := &PQ{{positions: robots, score: 0}}
	maxDist := 0

	lastTime := time.Now()

	for queue.Len() > 0 {
		curEntry := heap.Pop(queue).(QueueEntry)
		cur := curEntry.positions
		curDist := dist[mk(cur)]
		nextDist := curDist + 1

		reachedTarget := true
		// fmt.Printf("Robots at %v with dist %d and on: ", cur, curDist)
		for _, position := range cur {
			cell := board.Get(position)
			// fmt.Print(cell)
			if cell != "S" {
				reachedTarget = false
			}
		}
		// fmt.Print("\n")

		if reachedTarget {
			return curDist
		}

		for _, dir := range dirs {
			next := slices.Clone(cur)

			// Move robots in `dir`, if possible
			for i, robot := range cur {
				robotNext := robot.Add(dir)

				// If valid next tile, then move robot, else robot stays where it is
				if board.Get(robotNext) != "#" {
					next[i] = robotNext
				}
			}

			if slices.Equal(cur, next) {
				continue
			}

			// Check if new positions are better than existing ones. If so record dist and queue it
			if seenDist, hasSeen := dist[mk(next)]; hasSeen {
				if nextDist < seenDist {
					// log.Printf("Already seen %v with dist %d, got %d now", next, seenDist, nextDist)
					dist[mk(next)] = nextDist
					heap.Push(queue, QueueEntry{positions: next, score: nextDist + remainingDistance(next, shields)})
				}
			} else {
				if nextDist > maxDist {
					maxDist = nextDist
					log.Printf("New max dist %d in %s", maxDist, time.Since(lastTime))
					lastTime = time.Now()
				}
				dist[mk(next)] = nextDist
				heap.Push(queue, QueueEntry{positions: next, score: nextDist + remainingDistance(next, shields)})
			}
		}
	}

	return -1
}

func remainingDistance(next Positions, shields []Point) int {
	mx := 0
	for i := range len(next) {
		dx := abs(shields[i].x - next[i].x)
		dy := abs(shields[i].y - next[i].y)

		mx = max(mx, dx+dy)
	}
	return mx
}

func abs(a int) int {
	if a > 0 {
		return a
	}
	return -a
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
		score := solveBoard1(&board)
		total *= score
	}

	return total
}

func part2(data string) int {
	total := 1
	boards := parseBoards(data)

	for _, board := range boards {
		printBoard(&board)
		score := solveBoard2(&board)
		total *= score
	}

	return total
}
