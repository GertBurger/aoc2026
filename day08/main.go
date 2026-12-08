package main

import (
	"slices"
)

func part1(seed string, start, length int) string {
	buf := make([]byte, 0, start)
	buf = append(buf, seed...)

	for n := 0; len(buf) < start+length; n++ {
		// log.Printf("Buf is %d %v", len(buf), string(buf))
		new := slices.Clone(buf[n : (n+1)*2-1])
		// log.Printf("  %s", new)
		slices.Reverse(new)
		buf = append(buf, new...)
	}

	// log.Printf("Final buf is %d %v", len(buf), string(buf))
	result := buf[start-1 : start+length-1]
	return string(result)
}

func part2(seed string, start, length int) string {
	return ""
}
