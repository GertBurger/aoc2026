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

func TestPart1(t *testing.T) {
	tests := []struct {
		file string
		want int
	}{
		{"testdata/example1.txt", 28},
		{"testdata/example2.txt", 48384},
		{"input.txt", 31473598464},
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
		file string
		want int
	}{
		{"testdata/example1.txt", 21},
		{"testdata/example3.txt", 16},
		{"testdata/example4.txt", 34},
		{"testdata/example2.txt", 11424},
		{"input.txt", 798033600},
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
