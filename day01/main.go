package main

import (
	"cmp"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	counts := make(map[int]int)

	for _, s := range strings.Fields(string(data)) {
		n, err := strconv.Atoi(s)
		if err != nil {
			log.Fatal(err)
		}

		counts[n]++
	}

	keys := slices.SortedFunc(maps.Keys(counts), func(a, b int) int {
		return cmp.Compare(counts[a], counts[b])
	})

	smallest := keys[:3]
	largest := keys[len(keys)-3:]

	ss := smallest[0] * smallest[1] * smallest[2]
	sl := largest[0] * largest[1] * largest[2]

	fmt.Printf("Min are %d\n", ss)
	fmt.Printf("Max are %d\n", sl)
}
