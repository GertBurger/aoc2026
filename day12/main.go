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

func (p Point) Div(d int) Point {
	return Point{p.X / d, p.Y / d}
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
	PathCosts = [10][6]int
	ChartData = map[Point]string
	Chart     struct {
		name      string
		recursive ChartData
		mundane   ChartData
		mx        int
		entrances [4]Point
		pathCosts PathCosts
	}
)

type Charts = map[string]*Chart

func printChart(charts Charts, name string, mundane bool) {
	chart := charts[name]
	mx := chart.mx
	for y := range mx {
		for x := range mx {
			if mundane {
				fmt.Print(chart.mundane[Point{X: x, Y: y}])
			} else {
				fmt.Print(chart.recursive[Point{X: x, Y: y}])
			}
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

			for x, cell := range row {
				chart.mundane[Point{X: x, Y: y}] = string(cell)
			}
		}

		chart.entrances = findEntrances(&chart)
		chart.pathCosts = PathCosts{calculatePathCosts(&chart)}

		charts[chart.name] = &chart
	}

	return charts
}

func findEntrances(chart *Chart) [4]Point {
	entrances := [4]Point{}

	entrances[0] = Point{X: chart.mx / 2, Y: 0}
	entrances[1] = Point{X: chart.mx - 1, Y: chart.mx / 2}
	entrances[2] = Point{X: chart.mx / 2, Y: chart.mx - 1}
	entrances[3] = Point{X: 0, Y: chart.mx / 2}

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
				paths[count] = len(path) - 1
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

func shortestRecursivePath(charts Charts, name string, expansions int, start, end State) int {
	log.Printf("shortestRecursivePath(%s, %d) with start %s and end %s", name, expansions, start, end)

	dist := map[State]int{}
	queue := &PQ{}
	prev := map[State]State{}

	dist[start] = 0
	heap.Push(queue, PQEntry{state: start, score: 0})

	for queue.Len() > 0 {
		curEntry := heap.Pop(queue).(PQEntry)
		// log.Printf("curEntry %s", &curEntry)
		cur := curEntry.state
		curDist := dist[cur]

		if cur == end {
			return curDist
		}

		tile := charts[name].recursive[cur.position]

		for _, nextOption := range getNextOptions(charts, tile, expansions, cur) {
			// log.Printf("nextOption is %v", nextOption)
			nextDist := curDist + nextOption.cost
			seenDist, hasSeen := dist[nextOption.state]
			if !hasSeen || nextDist < seenDist {
				dist[nextOption.state] = nextDist
				heap.Push(queue, PQEntry{state: nextOption.state, score: nextDist})
				prev[nextOption.state] = cur
			}
		}
	}

	return math.MaxInt
}

func getNextOptions(charts Charts, name string, expansions int, state State) []Option {
	chart := charts[name]
	options := []Option{}

	// log.Printf("pathCosts %v", chart.pathCosts)
	for _, targetDoor := range RoomCrossings[state.door] {
		targetDoorCost := chart.pathCosts[expansions][DirToPathCostIndex(state.door, targetDoor)]
		if targetDoorCost < math.MaxInt {
			options = append(options, Option{state: State{position: state.position, door: targetDoor}, cost: targetDoorCost})
		}
	}

	neighbourDoor := RoomConnections[state.door]
	neighbourPosition := state.position.Add(Directions[state.door])

	if neighbourPosition.X >= 0 && neighbourPosition.Y >= 0 && neighbourPosition.X < chart.mx && neighbourPosition.Y < chart.mx {
		options = append(options, Option{state: State{position: neighbourPosition, door: neighbourDoor}, cost: 1})
	}

	// log.Printf("getNextOptions(%d exp, %v %s) -> %v", expansions, state.position, DoorNames[state.door], options)
	return options
}

func middleTile(door int, size int) Point {
	switch door {
	case DirUp:
		return Point{X: size / 2, Y: 0}
	case DirRight:
		return Point{X: size - 1, Y: size / 2}
	case DirDown:
		return Point{X: size / 2, Y: size - 1}
	case DirLeft:
		return Point{X: 0, Y: size / 2}
	default:
		log.Fatalf("Invalid door %d", door)
	}
	panic("")
}

func findShortestRecursivePath(charts Charts, expansions int) int {
	for level := range expansions + 1 {
		for chartName, chart := range charts {
			printChart(charts, chartName, false)
			for dir1 := range 3 {
				for dir2 := dir1 + 1; dir2 < 4; dir2++ {
					start := State{position: middleTile(dir1, chart.mx), door: dir1}
					end := State{position: middleTile(dir2, chart.mx), door: dir2}
					cost := shortestRecursivePath(charts, chartName, level, start, end)
					charts[chartName].pathCosts[level+1][DirToPathCostIndex(dir1, dir2)] = cost
					// log.Printf("shortestRecursivePath had cost %d", cost)
				}
			}
			log.Printf("Chart %s at level %d had costs %d", chartName, level, charts[chartName].pathCosts)
		}
	}
	for level := range expansions + 2 {
		log.Printf("T cost at expansion %d: %d", level, charts["T"].pathCosts[level][DirToPathCostIndex(DirLeft, DirRight)])
	}
	return charts["T"].pathCosts[expansions+1][DirToPathCostIndex(DirLeft, DirRight)]
}

func part1(data string, expansions int) int {
	charts := parseData(data)

	if expansions < 0 {
		log.Fatalf("expansions %d is too low", expansions)
	}

	return findShortestRecursivePath(charts, expansions)
	// return -1
}
