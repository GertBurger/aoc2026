package main

import (
	"fmt"
	"testing"
	"time"
)

func ms(d time.Duration) string {
	return fmt.Sprintf("%010.6fms", float64(d)/float64(time.Millisecond))
}

func TestPart1(t *testing.T) {
	tests := []struct {
		seed   string
		start  int
		length int
		want   string
	}{
		{"abcde", 60, 8, "dceacbed"},
		{"kpscdgjf", 1449, 16, "sjgdckfjgdpsdcsj"},
	}

	for _, tt := range tests {
		t.Run(tt.seed, func(t *testing.T) {
			start := time.Now()
			got := part1(tt.seed, tt.start, tt.length)
			t.Logf("got %q, took %s", got, ms(time.Since(start)))

			if got != tt.want {
				t.Errorf("part1(%q, %d, %d) = %q, want %q", tt.seed, tt.start, tt.length, got, tt.want)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		seed   string
		start  int
		length int
		want   string
	}{
		{"abcde", 60, 8, "edebcaac"},
		{"kpscdgjf", 1449, 16, "TODO"},
	}

	for _, tt := range tests {
		t.Run(tt.seed, func(t *testing.T) {
			start := time.Now()
			got := part2(tt.seed, tt.start, tt.length)
			t.Logf("got %q, took %s", got, ms(time.Since(start)))

			if got != tt.want {
				t.Errorf("part2(%q, %d, %d) = %q, want %q", tt.seed, tt.start, tt.length, got, tt.want)
			}
		})
	}
}
