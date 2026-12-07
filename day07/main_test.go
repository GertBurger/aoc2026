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
		file  string
		wantX int
		wantY int
	}{
		{"testdata/example1.txt", 10185, 13797},
		{"input.txt", 10353, 11370},
	}

	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			b, err := os.ReadFile(tt.file)
			if err != nil {
				t.Fatal(err)
			}

			start := time.Now()
			gotX, gotY := part1(string(b))
			t.Logf("got (%d,%d), took %s", gotX, gotY, ms(time.Since(start)))

			if gotX != tt.wantX || gotY != tt.wantY {
				t.Errorf("part1(%s) = (%d,%d), want (%d,%d)", tt.file, gotX, gotY, tt.wantX, tt.wantY)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		file  string
		wantX int
		wantY int
	}{
		// {"testdata/example2.txt", 10185, 13797},
		{"input.txt", 12465, 15292},
	}

	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			b, err := os.ReadFile(tt.file)
			if err != nil {
				t.Fatal(err)
			}

			start := time.Now()
			gotX, gotY := part2(string(b))
			t.Logf("got (%d,%d), took %s", gotX, gotY, ms(time.Since(start)))

			if gotX != tt.wantX || gotY != tt.wantY {
				t.Errorf("part2(%s) = (%d,%d), want (%d,%d)", tt.file, gotX, gotY, tt.wantX, tt.wantY)
			}
		})
	}
}
