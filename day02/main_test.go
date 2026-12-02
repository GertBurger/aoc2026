package main

import (
	"testing"
	"time"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{"rrrrr", 30},
		{"oygbvr", 6},
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			start := time.Now()
			got := part1(tt.input)
			t.Logf("got %d, took %s", got, ms(time.Since(start)))

			if got != tt.want {
				t.Errorf("part1(%q) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			start := time.Now()
			got := part2(tt.input)
			t.Logf("got %d, took %s", got, ms(time.Since(start)))

			if got != tt.want {
				t.Errorf("part2(%q) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}
