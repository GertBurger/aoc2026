package main

import (
	"fmt"
	"os"
	"testing"
	"time"
)

func ms(d time.Duration) string {
	return fmt.Sprintf("%010.6fms", float64(d)/float64(time.Millisecond))
}

func Test_roomAt(t *testing.T) {
	b, err := os.ReadFile("testdata/example1.txt")
	if err != nil {
		t.Fatal(err)
	}
	example := parseData(string(b))

	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		charts     Charts
		expansions int
		p          Point
		want       string
	}{
		{name: "T map", charts: example, expansions: 1, p: Point{17, 23}, want: "t"},
		{name: "expansions 0", charts: example, expansions: 0, p: Point{3, 4}, want: "9"},
		{name: "expansions 2 top left", charts: example, expansions: 2, p: Point{0, 0}, want: "9"},
		{name: "expansions 2 centre", charts: example, expansions: 2, p: Point{62, 62}, want: "t"},
		{name: "expansions 2 inner", charts: example, expansions: 2, p: Point{100, 60}, want: "9"},
		{name: "expansions 2 bottom right", charts: example, expansions: 2, p: Point{124, 124}, want: "t"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := roomAt(tt.charts, tt.expansions, tt.p)
			if got != tt.want {
				t.Errorf("roomAt() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPart1(t *testing.T) {
	tests := []struct {
		file       string
		expansions int
		want       int
	}{
		{"testdata/example1.txt", 0, 40},
		{"testdata/example1.txt", 1, 222},
		{"testdata/example1.txt", 2, 222},
		{"testdata/example1.txt", 3, 222},
		{"testdata/example1.txt", 8, 19472200},
		{"input.txt", 8, -123},
	}

	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			b, err := os.ReadFile(tt.file)
			if err != nil {
				t.Fatal(err)
			}

			start := time.Now()
			got := part1(string(b), tt.expansions)
			t.Logf("got %d, took %s", got, ms(time.Since(start)))

			if got != tt.want {
				t.Errorf("part1(%s) = %d, want %d", tt.file, got, tt.want)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		file string
		want int
	}{
		{"testdata/example1.txt", -123},
		{"input.txt", -123},
	}

	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			b, err := os.ReadFile(tt.file)
			if err != nil {
				t.Fatal(err)
			}

			start := time.Now()
			got := part2(string(b))
			t.Logf("got %d, took %s", got, ms(time.Since(start)))

			if got != tt.want {
				t.Errorf("part2(%s) = %d, want %d", tt.file, got, tt.want)
			}
		})
	}
}
