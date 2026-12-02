#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$(realpath "$0")")"

dir="day$(date +%d)"
mkdir -p "$dir"
cd "$dir"

if [[ ! -f go.mod ]]; then
	go mod init "$dir"
fi

if [[ ! -f main.go ]]; then
	cat >main.go <<'EOF'
package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	inputBytes, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	input := strings.TrimSpace(string(inputBytes))

	fmt.Printf("Part1 input is %d\n", part1(input))
	fmt.Printf("Part2 input is %d\n", part2(input))
}

func part1(data string) int {
	return 0
}

func part2(data string) int {
	return 0
}
EOF
fi

if [[ ! -f main_test.go ]]; then
	cat >main_test.go <<'EOF'
package main

import "testing"

func TestPart1(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{"", 0},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := part1(tt.input); got != tt.want {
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
		{"", 0},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := part2(tt.input); got != tt.want {
				t.Errorf("part2(%q) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}
EOF
fi

aocli get
