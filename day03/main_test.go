package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		file string
		want int
	}{
		{"one1.txt", 1},
		{"one2.txt", 1},
		{"one3.txt", 1},
		{"one4.txt", 1},
		{"two1.txt", 2},
		{"two2.txt", 2},
		{"two3.txt", 2},
		{"two4.txt", 2},
		{"five.txt", 5},
		{"thirty.txt", 30},
	}

	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			b, err := os.ReadFile(filepath.Join("testdata", tt.file))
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
		{"one1.txt", 1},
		{"rot1.txt", 1},
		{"rot2.txt", 1},
		{"rot3.txt", 1},
		{"six1.txt", 6},
		{"six2.txt", 6},
		{"one4.txt", 5},
		{"gert1.txt", 2},
		{"gert2.txt", 6},
		{"gert3.txt", 2},
		{"full7.txt", 196},
	}

	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			b, err := os.ReadFile(filepath.Join("testdata", tt.file))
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
