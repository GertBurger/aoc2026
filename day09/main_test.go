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
		{"testdata/example2.txt", 50104},
		{"testdata/example1.txt", 290521},
		{"testdata/example3.txt", 1853455},
		{"input.txt", 7947347634},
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
		{"testdata/example2.txt", 50104},
		{"testdata/example1.txt", 662985},
		{"testdata/example3.txt", 2663193},
		{"input.txt", 8712366790},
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
