package main

import (
	"fmt"
	"os"
	"slices"
	"testing"
	"time"
)

func ms(d time.Duration) string {
	return fmt.Sprintf("%010.6fms", float64(d)/float64(time.Millisecond))
}

func TestPart1(t *testing.T) {
	tests := []struct {
		file string
		want int
	}{
		{"testdata/example1.txt", 3545},
		{"input.txt", 7411264},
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

func TestPart2a(t *testing.T) {
	tests := []struct {
		step   string
		input  Interval
		output []Interval
	}{
		{step: "acc = acc + 48 if acc < 460", input: Interval{0, 5000}, output: []Interval{{-48, 459}, {460, 5000}}},
		{step: "acc = 1538 - acc", input: Interval{0, 5000}, output: []Interval{{-3462, 1538}}},
		{step: "acc = 2109 - acc if acc > 1055", input: Interval{0, 5000}, output: []Interval{{0, 1055}, {1056, 2109}}},
		{step: "acc = acc + -8 if acc > 1554", input: Interval{0, 5000}, output: []Interval{{0, 1554}, {1555, 5008}}},
		{step: "acc = 4773 - acc if acc > 2385", input: Interval{1000, 4000}, output: []Interval{{1000, 2385}, {2386, 3773}}},
		{step: "acc = acc + 1 if acc > 2380", input: Interval{0, 5000}, output: []Interval{{0, 2380}, {2381, 4999}}},
		{step: "acc = 4765 - acc if acc < 2382", input: Interval{0, 5000}, output: []Interval{{-235, 2381}, {2382, 5000}}},
		{step: "acc = acc + -1 if acc < 2384", input: Interval{0, 5000}, output: []Interval{{1, 2383}, {2384, 5000}}},
		{step: "acc = 4769 - acc if acc < 2385", input: Interval{0, 5000}, output: []Interval{{-231, 2384}, {2385, 5000}}},
	}

	for _, tt := range tests {
		t.Run(tt.step, func(t *testing.T) {
			steps := parseSteps(tt.step)
			if len(steps) != 1 {
				t.Fatalf("parseSteps(%q) gave %d steps, want 1", tt.step, len(steps))
			}

			got := steps[0].InverseInterval(tt.input)
			slices.SortFunc(got, SortInterval)
			want := slices.SortedFunc(slices.Values(tt.output), SortInterval)

			if !slices.Equal(got, want) {
				t.Errorf("InverseInterval(%v) = %v, want %v", tt.input, got, want)
			}
		})
	}
}

func TestPart2b(t *testing.T) {
	tests := []struct {
		file string
		want int
	}{
		{"testdata/example1.txt", 40},
		{"input.txt", 150079585754576},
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
