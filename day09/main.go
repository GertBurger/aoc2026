package main

import (
	"fmt"
	"log"
	"maps"
	"math"
	"slices"
	"strings"
)

type UF struct {
	parent []int
	size   []int
}

func NewUF(n int) *UF {
	u := &UF{parent: make([]int, n), size: make([]int, n)}
	for i := range u.parent {
		u.parent[i] = i
		u.size[i] = 1
	}
	return u
}

func (u *UF) Clone() *UF {
	return &UF{
		parent: slices.Clone(u.parent),
		size:   slices.Clone(u.size),
	}
}

func (u *UF) Find(x int) int {
	for u.parent[x] != x {
		x = u.parent[x]
	}
	return x
}

func (u *UF) Union(a, b int) bool {
	ra, rb := u.Find(a), u.Find(b)

	if ra == rb {
		return false
	}

	if u.size[ra] < u.size[rb] {
		ra, rb = rb, ra
	}

	u.parent[rb] = ra
	u.size[ra] += u.size[rb]
	return true
}

func (u *UF) IsJoined(i int) bool {
	return u.size[u.Find(i)] > 1
}

func (u *UF) Groups() map[int][]int {
	groups := map[int][]int{}
	for i := range u.parent {
		r := u.Find(i)
		groups[r] = append(groups[r], i)
	}

	return groups
}

func UF2XY(board *Board, members []int) []Point {
	tiles := make([]Point, len(members))
	for i, member := range members {
		x, y := board.ToXY(member)
		tiles[i] = Point{x, y}
	}
	return tiles
}

type Point struct {
	X, Y int
}

func (p Point) Add(o Point) Point {
	return Point{p.X + o.X, p.Y + o.Y}
}

type (
	BoardMap = map[Point]string
	Board    struct {
		m       BoardMap
		empties map[Point]bool
		uf      *UF
		mx      int
		my      int
	}
)

func (b *Board) Clone() *Board {
	return &Board{
		m:       maps.Clone(b.m),
		empties: maps.Clone(b.empties),
		uf:      b.uf.Clone(),
		mx:      b.mx,
		my:      b.my,
	}
}

func (b *Board) Get(x, y int) string {
	tile, hasPosition := b.m[Point{x, y}]

	if hasPosition {
		return tile
	}

	return ""
}

func (b *Board) Set(x, y int, tile string) {
	p := Point{x, y}
	b.m[p] = tile
	if tile == "." {
		b.empties[p] = true
		return
	}
	delete(b.empties, p)

	if b.uf == nil {
		return
	}
	for i, d := range dirs {
		n := p.Add(d)
		nt := b.Get(n.X, n.Y)
		if nt == "." || TileConnections[tile][i] == 0 || TileConnections[nt][(i+2)%4] == 0 {
			continue
		}
		b.uf.Union(b.ToI(x, y), b.ToI(n.X, n.Y))
	}
}

func (b *Board) ToI(x, y int) int {
	return y*b.mx + x
}

func (b *Board) ToXY(i int) (int, int) {
	y := i / b.mx
	x := i % b.mx

	if y >= b.my {
		log.Fatalf("I %d too large for board with mx %d and my %d", i, b.mx, b.my)
	}

	return x, y
}

var dirs = [4]Point{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}

type Mask = [4]int // Top, Right, Bottom, Left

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

func parseBoard(data string) *Board {
	board := &Board{m: BoardMap{}, empties: map[Point]bool{}}
	y := 0

	for line := range strings.Lines(data) {
		line = strings.TrimSpace(line)
		for x, v := range line {
			board.Set(x, y, string(v))
		}

		board.mx = len(line)

		y++
	}

	board.my = y
	board.uf = generateUF(board)
	return board
}

func printBoard(board *Board) {
	fmt.Print("\n")
	for y := -1; y < board.my+1; y++ {
		for x := -1; x < board.mx+1; x++ {
			cell := board.Get(x, y)
			if cell == "" {
				cell = "#"
			}
			fmt.Print(cell)
		}
		fmt.Print("\n")
	}
	fmt.Print("\n")
}

func generateUF(board *Board) *UF {
	uf := NewUF(board.mx * board.my)

	for y := range board.my {
		for x := range board.mx {
			parentI := board.ToI(x, y)

			queue := []Point{{x, y}}
			for len(queue) > 0 {
				cur := queue[0]
				queue = queue[1:]
				tile := board.Get(cur.X, cur.Y)

				if tile == "#" || tile == "." || tile == "" {
					continue
				}

				tileI := board.ToI(cur.X, cur.Y)

				if !uf.IsJoined(tileI) {
					uf.Union(parentI, tileI)
					positions := getLinkedPositions(board, cur.X, cur.Y)
					queue = append(queue, positions...)
				}
			}
		}
	}

	return uf
}

func getUFGroups(board *Board, uf *UF) map[int][]int {
	groups := map[int][]int{}

	for group, members := range uf.Groups() {
		groupX, groupY := board.ToXY(group)
		groupTile := board.Get(groupX, groupY)

		if !strings.Contains("#.", groupTile) {
			groups[group] = members
		}

	}

	return groups
}

func printBoardGroup(board *Board, tiles []Point, related bool) {
	mnx := math.MaxInt
	mny := math.MaxInt
	mxx := math.MinInt
	mxy := math.MinInt

	positions := map[Point]bool{}

	if len(tiles) == 1 {
		fmt.Printf("%s\n", board.Get(tiles[0].X, tiles[0].Y))
		return
	}

	for _, tile := range tiles {
		x := tile.X
		y := tile.Y

		mnx = min(mnx, x-1)
		mny = min(mny, y-1)

		mxx = max(mxx, x+1)
		mxy = max(mxy, y+1)

		positions[tile] = true
	}

	fmt.Print("\n")
	for y := mny; y < mxy+1; y++ {
		for x := mnx; x < mxx+1; x++ {
			cell := board.Get(x, y)
			if cell == "" {
				cell = "#"
			}

			if _, hasPoint := positions[Point{x, y}]; hasPoint || related {
				fmt.Print(cell)
			} else {
				fmt.Print(" ")
			}
		}
		fmt.Print("\n")
	}
	fmt.Print("\n")
}

func calcPrintTime(board *Board) int {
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

func findOnBoard(board *Board, targets string) []Point {
	positions := []Point{}
	for y := range board.my {
		for x := range board.mx {
			tile := board.Get(x, y)
			if strings.Contains(targets, tile) {
				positions = append(positions, Point{x, y})
			}
		}
	}
	return positions
}

func getLinkedPositions(board *Board, x, y int) []Point {
	positions := []Point{}
	neighbours := getNeighbours(board, x, y)
	connections := neighboursToConnect(neighbours)

	tile := board.Get(x, y)
	for i := range 4 {
		if TileConnections[tile][i] == 1 && connections[i] == 1 {
			dir := dirs[i]
			position := Point{X: x, Y: y}.Add(dir)

			if board.Get(position.X, position.Y) != "." {
				positions = append(positions, position)
			}
		}
	}

	return positions
}

func findPossibilities(board *Board, x, y int) []string {
	possibilities := []string{}
	neighbours := getNeighbours(board, x, y)
	connections := neighboursToConnect(neighbours)

	required := Mask{}
	for i := range 4 {
		required[i] = 1
		if connections[i] == 0 || neighbours[i] == "." {
			required[i] = 0
		}
	}

	// fmt.Printf("(%d, %d)\nneighbours  %v\nconnections %v\n   required %v\n", x, y, neighbours, connections, required)
tc:
	for tile, tc := range TileConnections {
		if tile == "." {
			continue
		}
		// fmt.Printf(" checking %s %v\n", tile, tc)

		numConnections := 0

		for i := range 4 {
			if tc[i] == 1 {
				if connections[i] == 0 {
					// fmt.Printf("  no possible connection at %d\n", i)
					continue tc
				}
				numConnections++
			}
		}

		for i := range 4 {
			if required[i] == 1 && tc[i] == 0 {
				// fmt.Printf("  no required connection at %d\n", i)
				continue tc
			}
		}

		if numConnections < 2 {
			// fmt.Printf("   insufficient connections for %s\n", tile)
			continue tc
		}

		// fmt.Printf("   using tile %s\n", tile)
		possibilities = append(possibilities, tile)
	}
	return possibilities
}

func getNeighbours(board *Board, x, y int) [4]string {
	tiles := [4]string{}
	deltas := []Point{
		{0, -1},
		{1, 0},
		{0, 1},
		{-1, 0},
	}
	for i, delta := range deltas {
		tile := board.Get(x+delta.X, y+delta.Y)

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

func findGroups(board *Board, targets string) [][]Point {
	seen := map[Point]bool{}
	groups := [][]Point{}

	candidates := findOnBoard(board, targets)
	for len(candidates) > 0 {
		cur := candidates[0]
		candidates = candidates[1:]

		if _, hasSeen := seen[cur]; hasSeen {
			continue
		}

		group := []Point{cur}

		groupQueue := []Point{cur}
		for len(groupQueue) > 0 {
			gcur := groupQueue[0]
			groupQueue = groupQueue[1:]

			for _, dir := range dirs {
				ncur := gcur.Add(dir)

				ncell := board.Get(ncur.X, ncur.Y)
				if ncell != "" && strings.Contains(targets, ncell) {
					if _, hasSeen := seen[ncur]; hasSeen {
						continue
					}
					seen[ncur] = true
					group = append(group, ncur)
					groupQueue = append(groupQueue, ncur)
				}
			}
		}

		groups = append(groups, group)
	}

	return groups
}

func solveBoard1(board *Board) {
	var makeProgress bool

	for range 20 {
		makeProgress = false
		empties := findOnBoard(board, ".")
		for _, empty := range empties {
			x := empty.X
			y := empty.Y
			// fmt.Print("\n")
			possibilities := findPossibilities(board, x, y)

			if len(possibilities) > 1 {
				// log.Fatalf("Too many possibilities for (%d, %d): %v", x, y, possibilities)
				continue
			}

			if len(possibilities) == 1 {
				// ct := board.Get(x, y)
				// fmt.Printf("Replacing %s at (%d, %d) with %s\n", ct, x, y, possibilities[0])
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

func solveBoard2(board *Board) *Board {
	return DFS(board, 0)
}

func DFS(board *Board, depth int) *Board {
	// log.Printf("DFS depth %d", depth)
	// if depth > 12 {
	// printBoard(board)
	// }
	if invalid(board) {
		return nil
	}

	empty, possibilities, ok := nextOpen(board)
	if !ok {
		return board
	}

	if len(possibilities) == 0 {
		return nil
	}

	for _, possibility := range possibilities {
		nb := board.Clone()
		nb.Set(empty.X, empty.Y, possibility)
		solveBoard1(nb)

		if res := DFS(nb, depth+1); res != nil {
			return res
		}
	}

	return nil
}

func nextOpen(board *Board) (Point, []string, bool) {
	for y := range board.my {
		for x := range board.mx {
			if board.Get(x, y) != "." {
				continue
			}
			empty := Point{x, y}
			possibilities := findPossibilities(board, empty.X, empty.Y)
			return empty, possibilities, true
		}
	}

	return Point{}, nil, false
}

func invalid(board *Board) bool {
	groups := getUFGroups(board, board.uf)

	if len(board.empties) == 0 {
		return len(groups) > 1
	}

	for _, members := range groups {
		if isClosed(board, members) {
			return true
		}
	}

	return false
}

func isClosed(board *Board, members []int) bool {
	for _, member := range members {
		x, y := board.ToXY(member)
		if len(getLinkedPositions(board, x, y)) != 2 {
			return false
		}
	}

	return true
}

func part1(data string) int {
	board := parseBoard(data)
	solveBoard1(board)
	return calcPrintTime(board)
}

func part2(data string) int {
	board := parseBoard(data)
	// printBoard(board)
	board = solveBoard2(board)
	printBoard(board)
	// groups := getUFGroups(board, generateUF(board))
	// log.Printf("Found %d sets: %v", len(groups), groups)
	// for group, members := range groups {
	// 	log.Printf("Group %d: %v", group, members)
	// 	printBoardGroup(board, UF2XY(board, members), false)
	// }
	return calcPrintTime(board)
}
