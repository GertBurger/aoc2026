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
		file       string
		expansions int
		want       int
	}{
		{"testdata/example1.txt", 0, 40},
		{"testdata/example1.txt", 1, 222},
		{"testdata/example1.txt", 2, 1168},
		{"testdata/example1.txt", 3, 6006},
		{"testdata/example1.txt", 4, 30520},
		{"testdata/example1.txt", 5, 154062},
		{"testdata/example1.txt", 6, 774688},
		{"testdata/example1.txt", 7, 3886566},
		{"testdata/example1.txt", 8, 19472200},
		{"input.txt", 8, 814758789113324},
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
