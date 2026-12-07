package main

import (
	"fmt"
	"log"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
)

type Light struct {
	number int
	links  []int
}

func (l Light) String() string {
	return fmt.Sprintf("%d->%v", l.number, l.links)
}

func main() {
	// inputBytes, err := os.ReadFile("input.txt")
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// input := strings.TrimSpace(string(inputBytes))
	//
	// start := time.Now()
	// p1 := part1(input)
	// fmt.Printf("Part1 input is %d (%s)\n", p1, ms(time.Since(start)))
	//
	// start = time.Now()
	// p2X, p2Y := part2(input)
	// fmt.Printf("Part2 input is (%d,%d) (%s)\n", p2X, p2Y, ms(time.Since(start)))
}

func ms(d time.Duration) string {
	return fmt.Sprintf("%010.6fms", float64(d)/float64(time.Millisecond))
}

func part1(data string) int {
	lights := parse(data)
	verifyLights(lights)
	return findCenter2(lights)
}

func part2(data string, anchors map[int][2]int, light int) (int, int) {
	lights := parse(data)
	verifyLights(lights)

	x, y, ok := findLightPos(lights, anchors, light)
	if !ok {
		log.Fatal("Could not find light pos")
	}

	return x, y
}

func findCenter2(lights map[int]*Light) int {
	gridSize := int(math.Sqrt(float64(len(lights))))
	grid := buildGrid(lights, 0, 0)
	return grid[gridSize/2][gridSize/2]
}

func buildGrid(lights map[int]*Light, startCorner int, cornerDirection int) [][]int {
	gridSize := int(math.Sqrt(float64(len(lights))))
	firstRow := getFirstRow(lights, startCorner, cornerDirection)
	grid := [][]int{firstRow}

	// log.Printf("First row is %v", firstRow)
	assertValidSide(firstRow, lights)

	seen := map[int]bool{}
	for _, light := range firstRow {
		seen[light] = true
	}

	for y := 1; y < gridSize; y++ {
		prevRow := grid[y-1]
		row := make([]int, gridSize)

		for x := range gridSize {
			found := false
			above := prevRow[x]
			for _, light := range lights {
				if _, hasSeen := seen[light.number]; hasSeen {
					continue
				}
				if slices.Contains(light.links, above) {
					row[x] = light.number
					// log.Printf("Light %v links to %d", light, above)
					found = true
					seen[light.number] = true
					break
				}
			}

			if !found {
				log.Fatalf("Could not find neighbour of ")
			}
		}

		// log.Printf("Row: %v", row)
		grid = append(grid, row)
	}
	return grid
}

func assertValidSide(row []int, lights map[int]*Light) {
	for i := 1; i < len(row)-1; i++ {
		light := lights[row[i]]
		if !isEdge(light) {
			log.Fatalf("Non-edge node %v at %d", light, i)
		}
	}
	c1 := lights[row[0]]
	c2 := lights[row[len(row)-1]]
	if !isCorner(c1) {
		log.Fatalf("Non-corner node %v", c1)
	}
	if !isCorner(c2) {
		log.Fatalf("Non-corner node %v", c2)
	}
}

func getFirstRow(lights map[int]*Light, startCorner int, cornerDirection int) []int {
	corners := findCorners(lights)
	slices.Sort(corners)
	corner := corners[startCorner]
	row := []int{corner}
	node := lights[corner]
	otherCornerEdge := node.links[cornerDirection]

	for node != nil {
		// log.Printf("Node is %v, row is %v", node, row)
		nodeChanged := false
		for _, link := range node.links {
			linkLight := lights[link]
			if link == otherCornerEdge {
				// log.Print(" wrong edge")
				continue
			}

			if isBody(linkLight) {
				// log.Printf(" not edge/corner %v", linkLight)
				continue
			}

			if slices.Contains(row, link) {
				// log.Printf(" prev edge %d", link)
				continue
			}

			if isCorner(linkLight) {
				node = nil
			} else {
				node = linkLight
			}

			row = append(row, link)
			// log.Printf("Adding %v", link)
			nodeChanged = true
		}

		if !nodeChanged {
			log.Fatalf("Node %v could not be progressed on", node)
		}
	}

	return row
}

func isCorner(light *Light) bool {
	return len(light.links) == 2
}

func isEdge(light *Light) bool {
	return len(light.links) == 3
}

func isBody(light *Light) bool {
	return len(light.links) == 4
}

func findLightPos(lights map[int]*Light, anchors map[int][2]int, light int) (int, int, bool) {
	grids := makeGrids2(lights)

	for _, grid := range grids {
		grid, dx, dy, ok := alignGrid(grid, anchors)

		if ok {
			x, y := findLight(grid, light)
			return x + dx, y + dy, true
		}
	}

	return 0, 0, false
}

func findLight(grid [][]int, light int) (int, int) {
	for y := range len(grid) {
		row := grid[y]
		for x := range len(row) {
			cell := row[x]
			if cell == light {
				return x, y
			}
		}
	}
	panic("Could not find light in grid")
}

func alignGrid(grid [][]int, anchors map[int][2]int) ([][]int, int, int, bool) {
	anchorLights := slices.Sorted(maps.Keys(anchors))

	a0x, a0y := findLight(grid, anchorLights[0])
	a1x, a1y := findLight(grid, anchorLights[1])
	a2x, a2y := findLight(grid, anchorLights[2])

	a0dx := anchors[anchorLights[0]][0] - a0x
	a0dy := anchors[anchorLights[0]][1] - a0y

	a1dx := anchors[anchorLights[1]][0] - a1x
	a1dy := anchors[anchorLights[1]][1] - a1y

	a2dx := anchors[anchorLights[2]][0] - a2x
	a2dy := anchors[anchorLights[2]][1] - a2y

	return grid, a0dx, a0dy, a0dx == a1dx && a1dx == a2dx && a0dy == a1dy && a1dy == a2dy
}

func makeGrids2(lights map[int]*Light) [][][]int {
	grids := [][][]int{}
	for direction := range 2 {
		for corner := range 4 {
			grids = append(grids, buildGrid(lights, corner, direction))
		}
	}
	return grids
}

func makeGrids(lights map[int]*Light) [][][]int {
	sides := sidesFromCorners(lights)
	expectedLength := len(sides[0])

	// log.Printf("Sides is %v", sides)
	grids := [][][]int{}

	for i := range 4 {
		top := sides[i]
		bottom := slices.Clone(sides[(i+2)%4])
		slices.Reverse(bottom)
		grids = append(grids, makeGrid(lights, top, bottom, expectedLength))
	}

	for i := range 4 {
		slices.Reverse(sides[i])
	}
	slices.Reverse(sides)

	// log.Printf("Sides are %v now", sides)

	for i := range 4 {
		top := sides[i]
		bottom := slices.Clone(sides[(i+2)%4])
		slices.Reverse(bottom)
		grids = append(grids, makeGrid(lights, top, bottom, expectedLength))
	}

	return grids
}

func makeGrid(lights map[int]*Light, top, bottom []int, expectedLength int) [][]int {
	// log.Printf("Top is %v, bottom is %v", top, bottom)
	grid := [][]int{}
	for y := range expectedLength {
		row := findShortestPath(lights, top[y], bottom[y])

		if len(row) != expectedLength {
			log.Fatalf("Row %v has incorrect length, not %d", row, expectedLength)
		}

		grid = append(grid, row)
	}
	// log.Printf("Grid is:\n%s", gridString(grid))
	return grid
}

func gridString(grid [][]int) string {
	var b strings.Builder
	for _, row := range grid {
		for _, v := range row {
			fmt.Fprintf(&b, "%2d", v)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func sidesFromCorners(lights map[int]*Light) [][]int {
	corners := findCorners(lights)
	sidePaths := findSides(lights, corners)

	orderedPaths := [][]int{sidePaths[0]}
	sidePaths = sidePaths[1:]

	for len(sidePaths) > 0 {
		prevPath := orderedPaths[len(orderedPaths)-1]
		prevPathLast := prevPath[len(prevPath)-1]

		match := false
		matchIndex := -1

		for index, sidePath := range sidePaths {
			if sidePath[0] == prevPathLast {
				orderedPaths = append(orderedPaths, sidePath)
				match = true
				matchIndex = index
				break
			}

			sidePathLast := sidePath[len(sidePath)-1]
			if sidePathLast == prevPathLast {
				slices.Reverse(sidePath)
				orderedPaths = append(orderedPaths, sidePath)
				match = true
				matchIndex = index
				break
			}
		}

		if !match {
			log.Fatalf("Failed to match sides %v %v", orderedPaths, sidePaths)
		} else {
			sidePaths = slices.Delete(sidePaths, matchIndex, matchIndex+1)
		}
	}

	if len(orderedPaths) != 4 {
		log.Fatalf("Invalid length of orderedPaths %v", orderedPaths)
	}

	return orderedPaths
}

func findCenter(lights map[int]*Light) int {
	gridSize := int(math.Sqrt(float64(len(lights))))
	maxSteps := gridSize / 2

	log.Printf("Grid of %dx%d with maxSteps %d", gridSize, gridSize, maxSteps)
	corners := findCorners(lights)
	log.Printf("Corners are %v", corners)

	sidePaths := findSides(lights, corners)
	log.Printf("Sides are %v", sidePaths)

	sideMidPaths := [][]int{}
	for side1 := range 3 {
		for side2 := side1 + 1; side2 < 4; side2++ {
			path := findShortestPath(lights, sidePaths[side1][maxSteps], sidePaths[side2][maxSteps])
			if len(path) == gridSize {
				sideMidPaths = append(sideMidPaths, path)
			}
		}
	}
	// log.Printf("Side mid paths %v", sideMidPaths)

	counts := map[int]int{}
	best := 0
	bestLight := -1

	for _, path := range sideMidPaths {
		mid := path[maxSteps]
		counts[mid]++

		if counts[mid] > best {
			best = counts[mid]
			bestLight = mid
		}
	}

	return bestLight
}

func findSides(lights map[int]*Light, corners []int) [][]int {
	allPaths := [][]int{}
	shortest := len(lights)
	for c1 := range 3 {
		for c2 := c1 + 1; c2 < 4; c2++ {
			path := findShortestPath(lights, corners[c1], corners[c2])
			// log.Printf("Shortest path between %d and %d is %v", corners[c1], corners[c2], path)
			allPaths = append(allPaths, path)

			if len(path) < shortest {
				shortest = len(path)
			}
		}
	}
	sidePaths := [][]int{}
	for _, path := range allPaths {
		if len(path) == shortest {
			sidePaths = append(sidePaths, path)
		}
	}
	return sidePaths
}

func findShortestPath(lights map[int]*Light, start, target int) []int {
	prev := map[int]int{}
	seen := map[int]bool{start: true}
	queue := []int{start}

	// log.Printf("findShortestPath(%d, %d)", start, target)

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]

		// log.Printf("Node is %v, queue is %v", node, queue)

		if node == target {
			break
		}

		for _, next := range lights[node].links {
			if !seen[next] {

				seen[next] = true
				prev[next] = node
				queue = append(queue, next)
			}
		}
	}

	if !seen[target] {
		return nil
	}

	path := []int{target}
	for n := target; n != start; n = prev[n] {
		path = append(path, prev[n])
	}

	slices.Reverse(path)
	return path
}

func findCorners(lights map[int]*Light) []int {
	corners := []int{}

	for _, light := range lights {
		if len(light.links) == 2 {
			corners = append(corners, light.number)
		}
	}

	return corners
}

func verifyLights(lights map[int]*Light) {
	for parentNumber, parentLight := range lights {
		if parentNumber != parentLight.number {
			log.Fatalf("Invalid light number %#v for light %#v", parentNumber, parentLight)
		}

		for _, parentLinks := range parentLight.links {
			linkedLight, ok := lights[parentLinks]
			if !ok {
				log.Fatalf("Invalid light link %v", parentLinks)
			}

			if !slices.Contains(linkedLight.links, parentNumber) {
				log.Fatalf("otherLight %d doesn't link to %v", linkedLight, parentLight)
			}
		}
	}
}

func parse(data string) map[int]*Light {
	lights := map[int]*Light{}
	for line := range strings.FieldsSeq(data) {
		// log.Printf("Processing %v", line)
		parentStr, childrenStr, ok := strings.Cut(line, "-")
		if !ok {
			log.Fatalf("Invalid source line: %#v", line)
		}

		childrenStrs := strings.Split(childrenStr, ",")
		parentNumber, err := strconv.Atoi(parentStr)
		if err != nil {
			log.Fatalf("Failed to convert parent %#v to a number: %s", parentStr, err)
		}

		links := []int{}
		for _, childStr := range childrenStrs {
			link, err := strconv.Atoi(childStr)
			if err != nil {
				log.Fatalf("Failed to convert link %#v to int: %s", link, err)
			}
			links = append(links, link)
		}

		parentLight, ok := lights[parentNumber]
		if !ok {
			lights[parentNumber] = &Light{number: parentNumber, links: []int{}}
			parentLight = lights[parentNumber]
			//log.Printf(" Created %v", parentLight)
		}

		// log.Printf(" Processing %v", parentLight)

		for _, linkedNumber := range links {
			if !slices.Contains(parentLight.links, linkedNumber) {
				parentLight.links = append(parentLight.links, linkedNumber)
				// log.Printf("  Added %d to %v", linkedNumber, parentLight)
			}

			linkedLight, ok := lights[linkedNumber]
			if !ok {
				lights[linkedNumber] = &Light{number: linkedNumber, links: []int{}}
				linkedLight = lights[linkedNumber]
				// log.Printf("  Created %v", linkedLight)
			}

			if !slices.Contains(linkedLight.links, parentNumber) {
				linkedLight.links = append(linkedLight.links, parentNumber)
				// log.Printf("  Linked %v to %v", parentLight, linkedLight)
			}
		}
	}

	for _, light := range lights {
		slices.Sort(light.links)
	}

	return lights
}
