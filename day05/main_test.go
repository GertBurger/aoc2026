package main

import (
	"os"
	"testing"
	"time"
)

func TestCalc(t *testing.T) {
	tests := []struct {
		cmds string
		want int
	}{
		{"[11] [*7]", 77},
		{"[118] [/7]", 16},
		{"[118] [/7] [/7]", 2},
		{"[101] [1->8]", 808},
		{"[123] [oct]", 173},
		{"[123] [oct] [oct]", 255},
		{"[123] [bksp] [bksp]", 1},
		{"[8192] [*2]", 8192},
	}

	for _, tt := range tests {
		t.Run(tt.cmds, func(t *testing.T) {
			got := 0

			for _, cmd := range parseCommands(tt.cmds) {
				got = calc(got, cmd)
			}

			if got != tt.want {
				t.Errorf("calc(%s) = %d, want %d", tt.cmds, got, tt.want)
			}
		})
	}
}

func TestPart1(t *testing.T) {
	tests := []struct {
		file  string
		steps int
		want  int
	}{
		{"testdata/example1.txt", 3, 4268},
		{"input.txt", 3, 24342},
	}

	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			b, err := os.ReadFile(tt.file)
			if err != nil {
				t.Fatal(err)
			}

			start := time.Now()
			got := part1(string(b), tt.steps)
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
		{"testdata/example1.txt", 35332647},
		{"input.txt", 38080805},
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
