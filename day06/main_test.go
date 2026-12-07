package main

import (
	"os"
	"testing"
	"time"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		file string
		want int
	}{
		{"testdata/example1.txt", 6},
		{"input.txt", 1079},
	}

	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			b, err := os.ReadFile(tt.file)
			if err != nil {
				t.Fatal(err)
			}

			start := time.Now()
			got := part1(string(b))
			t.Logf("got %d, took %s", got, ms(time.Since(start)))

			if got != tt.want {
				t.Errorf("part1(%s) = %d, want %d", tt.file, got, tt.want)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		file    string
		anchors map[int][2]int
		light   int
		x       int
		y       int
	}{
		{"testdata/example1.txt", map[int][2]int{1: {11, 20}, 2: {10, 22}, 3: {12, 20}}, 7, 12, 22},
		{"input.txt", map[int][2]int{1: {47, 30}, 2: {29, 59}, 3: {56, 35}}, 2026, 31, 40},
	}

	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			b, err := os.ReadFile(tt.file)
			if err != nil {
				t.Fatal(err)
			}

			start := time.Now()
			gotX, gotY := part2(string(b), tt.anchors, tt.light)
			t.Logf("got (%d,%d), took %s", gotX, gotY, ms(time.Since(start)))

			if gotX != tt.x || gotY != tt.y {
				t.Errorf("part2(%s) = (%d, %d) , want (%d, %d)", tt.file, gotX, gotY, tt.x, tt.y)
			}
		})
	}
}
