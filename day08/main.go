package main

import (
	"math"
)

func part1(seed string, start, length int) string {
	return solve(start, seed, length, 0)
}

func part2(seed string, start, length int) string {
	return solve(start, seed, length, 100000000000000)
}

func solve(start int, seed string, length int, offset int) string {
	result := []byte{}
	for i := start + offset - 1; i < start+length+offset-1; i++ {
		result = append(result, byteAt(seed, i))
	}
	return string(result)
}

func byteAt(seed string, pos int) byte {
	for pos >= len(seed) {
		stepFraction := (1 + math.Sqrt(1-4*(-2*float64(pos-len(seed))))) / 2.0
		step := int(stepFraction)
		stepStart := len(seed) + step*(step-1)/2
		offset := pos - stepStart
		pos = step*2 - 2 - offset
	}

	return seed[pos]
}
