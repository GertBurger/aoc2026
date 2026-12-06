package main

import (
	"fmt"
	"log"
	"math"
	"os"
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
	lights := parse(data)
	log.Printf("Lights %v", lights)
	verifyLights(lights)
	return findCenter(lights)
}

func findCenter(lights map[int]*Light) int {
	gridSize := int(math.Sqrt(float64(len(lights))))
	maxSteps := gridSize / 2

	log.Printf("Grid of %dx%d with maxSteps %d", gridSize, gridSize, maxSteps)
	corners := findCorners(lights)
	log.Printf("Corners are %v", corners)

	sidePaths := [][]int{}
	for c1 := range 3 {
		for c2 := c1 + 1; c2 < 4; c2++ {
			path := findShortestPath(lights, corners[c1], corners[c2])
			// log.Printf("Shortest path between %d and %d is %v", corners[c1], corners[c2], path)
			if len(path) == gridSize {
				sidePaths = append(sidePaths, path)
			}
		}
	}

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
	log.Printf("Side mid paths %v", sideMidPaths)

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

func isEdge(light *Light) bool {
	return len(light.links) < 4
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

	return lights
}

func part2(data string) int {
	return 0
}
