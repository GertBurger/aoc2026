package main

import (
	"container/heap"
	"fmt"
	"log"
	"math"
	"slices"
	"strings"
)

const (
	DirUp int = iota
	DirRight
	DirDown
	DirLeft
)

var DoorNames = [4]string{
	"N",
	"E",
	"S",
	"W",
}

var RoomCrossings = [4][3]int{
	DirUp:    {DirRight, DirDown, DirLeft},
	DirRight: {DirUp, DirDown, DirLeft},
	DirDown:  {DirUp, DirRight, DirLeft},
	DirLeft:  {DirUp, DirRight, DirDown},
}

var RoomConnections = [4]int{
	DirDown,
	DirLeft,
	DirUp,
	DirRight,
}

var Directions = [4]Point{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}

func DirToPathCostIndex(dir1, dir2 int) int {
	if dir1 == dir2 {
		log.Fatalf("DirToPath doesn't accept equal directions: %d", dir1)
	}

	if dir1 > dir2 {
		dir2, dir1 = dir1, dir2
	}

	result := dir1*(7-dir1)/2 + dir2 - dir1 - 1
	return result
}

type Point struct {
	X, Y int
}

func (p Point) Add(o Point) Point {
	return Point{p.X + o.X, p.Y + o.Y}
}

func (p Point) String() string {
	return fmt.Sprintf("%d,%d", p.X, p.Y)
}

type State struct {
	position Point
	door     int
}

func (s State) String() string {
	return fmt.Sprintf("S(%s,%s)", s.position, DoorNames[s.door])
}

type Option struct {
	state State
	cost  int
}

type PQEntry struct {
	state State
	score int
}
type PQ []PQEntry

func (pqe *PQEntry) String() string {
	return fmt.Sprintf("PQEntry(%s: %d)", pqe.state, pqe.score)
}

func (q PQ) Len() int           { return len(q) }
func (q PQ) Less(i, j int) bool { return q[i].score < q[j].score }
func (q PQ) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *PQ) Push(x any)        { *q = append(*q, x.(PQEntry)) }
func (q *PQ) Pop() any {
	old := *q
	e := old[len(old)-1]
	*q = old[:len(old)-1]
	return e
}

type (
	ChartData = map[Point]string
	Chart     struct {
		name      string
		recursive ChartData
		mundane   ChartData
		mx        int
		my        int
		entrances [4]Point
		pathCosts [6]int
	}
)

type Charts = map[string]*Chart

func printChartData(data ChartData, mx, my int) {
	for y := range my {
		for x := range mx {
			fmt.Print(data[Point{X: x, Y: y}])
		}
		fmt.Println()
	}
	fmt.Println()
}

func parseData(data string) Charts {
	charts := Charts{}

	outerBlocks := strings.Split(data, "\n\n\n")

	for _, outerBlock := range outerBlocks {
		chart := Chart{recursive: ChartData{}, mundane: ChartData{}}
		sections := strings.Split(outerBlock, "\n\n")

		nameParts := strings.Split(sections[0], "\"")
		chart.name = nameParts[1]

		for y, row := range slices.Collect(strings.Lines(sections[1])) {
			row = strings.TrimSpace(row)
			for x, cell := range row {
				chart.recursive[Point{X: x, Y: y}] = string(cell)
			}
		}

		for y, row := range slices.Collect(strings.Lines(sections[2])) {
			row = strings.TrimSpace(row)
			chart.mx = len(row)
			chart.my = y + 1

			for x, cell := range row {
				chart.mundane[Point{X: x, Y: y}] = string(cell)
			}
		}

		chart.entrances = findEntrances(&chart)
		chart.pathCosts = calculatePathCosts(&chart)

		charts[chart.name] = &chart
	}

	return charts
}

func findEntrances(chart *Chart) [4]Point {
	entrances := [4]Point{}

	entrances[0] = Point{X: chart.mx / 2, Y: 0}
	entrances[1] = Point{X: chart.mx - 1, Y: chart.my / 2}
	entrances[2] = Point{X: chart.mx / 2, Y: chart.my - 1}
	entrances[3] = Point{X: 0, Y: chart.my / 2}

	for _, entrance := range entrances {
		tile := chart.mundane[entrance]
		if tile != "." {
			log.Fatalf("Entrance is not empty at %v: '%s'", entrance, tile)
		}
	}

	return entrances
}

func calculatePathCosts(chart *Chart) [6]int {
	paths := [6]int{}

	count := 0
	for i := range len(chart.entrances) - 1 {
		for j := i + 1; j < len(chart.entrances); j++ {
			start := chart.entrances[i]
			end := chart.entrances[j]

			path := shortestMundanePath(chart, start, end)
			if path != nil {
				paths[count] = len(path)
			} else {
				paths[count] = math.MaxInt
			}
			count++
		}
	}

	return paths
}

func shortestMundanePath(chart *Chart, start, end Point) []Point {
	dist := map[Point]int{start: 0}
	queue := []Point{start}
	prev := map[Point]Point{}

	if chart.mundane[start] != "." || chart.mundane[end] != "." {
		log.Fatalf("Non empty start %v or end %v", start, end)
	}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		if cur == end {
			path := []Point{end}
			pcur := end
			for pcur != start {
				path = append(path, prev[pcur])
				pcur = prev[pcur]
			}
			slices.Reverse(path)
			return path
		}

		for _, dir := range Directions {
			next := cur.Add(dir)
			tile := chart.mundane[next]

			if tile != "." {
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

	return nil
}

func shortestRecursivePath(charts Charts, name string, expansions int) (int, []State) {
	totalSize := getTotalSize(charts["T"].mx, expansions+1)
	log.Printf("shortestRecursivePath(%s, %d) with total size %d x %d", name, expansions, totalSize, totalSize)

	dist := map[State]int{}
	queue := &PQ{}
	prev := map[State]State{}

	// Multi start
	for y := range totalSize {
		startState := State{position: Point{X: 0, Y: y}, door: DirLeft}
		dist[startState] = 0
		heap.Push(queue, PQEntry{state: startState, score: 0})
	}

	for queue.Len() > 0 {
		curEntry := heap.Pop(queue).(PQEntry)
		// log.Printf("curEntry %s", &curEntry)
		cur := curEntry.state
		curDist := dist[cur]

		if cur.position.X == totalSize-1 && cur.door == DirRight {
			path := []State{}
			node := cur
			for {
				path = append(path, node)

				if node.position.X == 0 && node.door == DirLeft {
					break
				}
				node = prev[node]
			}
			slices.Reverse(path)
			return curDist, path
		}

		for _, nextOption := range getNextOptions(charts, expansions, cur) {
			nextDist := curDist + nextOption.cost
			seenDist, hasSeen := dist[nextOption.state]
			if !hasSeen || nextDist < seenDist {
				dist[nextOption.state] = nextDist
				heap.Push(queue, PQEntry{state: nextOption.state, score: nextDist})
				prev[nextOption.state] = cur
			}
		}
	}

	return -1, []State{}
}

func getNextOptions(charts Charts, expansions int, state State) []Option {
	options := []Option{}

	room := roomAt(charts, expansions, state.position)
	chart := charts[room]

	// log.Printf("pathCosts %v", chart.pathCosts)

	for _, targetDoor := range RoomCrossings[state.door] {
		targetDoorCost := chart.pathCosts[DirToPathCostIndex(state.door, targetDoor)]
		if targetDoorCost < math.MaxInt {
			options = append(options, Option{state: State{position: state.position, door: targetDoor}, cost: targetDoorCost - 1})
		}
	}

	neighbourDoor := RoomConnections[state.door]
	neighbourPosition := state.position.Add(Directions[state.door])
	width := getTotalSize(chart.mx, expansions+1)

	if neighbourPosition.X >= 0 && neighbourPosition.Y >= 0 && neighbourPosition.X < width && neighbourPosition.Y < width {
		options = append(options, Option{state: State{position: neighbourPosition, door: neighbourDoor}, cost: 1})
	}

	// log.Printf("getNextOptions(%d exp, %v %s) -> %v", expansions, state.position, DoorNames[state.door], options)
	return options
}

func findShortestRecursivePath(charts Charts, expansions int) int {
	cost, path := shortestRecursivePath(charts, "T", expansions)
	log.Printf("Cost is %d with path: %v", cost, path)
	return cost
}

func roomAt(charts Charts, expansions int, p Point) string {
	name := "T"
	mx := charts[name].mx
	width := getTotalSize(mx, expansions)

	for range expansions + 1 {
		blockPoint := Point{X: p.X / width, Y: p.Y / width}
		p = Point{X: p.X % width, Y: p.Y % width}
		name = charts[name].recursive[blockPoint]
		width /= mx
	}

	return name
}

func getTotalSize(mx int, expansions int) int {
	width := 1

	for range expansions {
		width *= mx
	}

	return width
}

func part1(data string, expansions int) int {
	charts := parseData(data)

	// for _, chart := range charts {
	// 	log.Printf("Entrances for %s (%dx%d) is %v", chart.name, chart.mx, chart.my, chart.entrances)
	// 	for i, cost := range chart.pathCosts {
	// 		log.Printf("  Path %d cost %d", i, cost)
	// 	}
	// }

	if expansions < 0 {
		log.Fatalf("expansions %d is too low", expansions)
	}

	return findShortestRecursivePath(charts, expansions)

	// return -1 //19472200
}

func part2(data string) int {
	charts := parseData(data)
	printChartData(charts["2"].recursive, 5, 5)
	return 0
}
