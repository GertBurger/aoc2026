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
	"time"
)

func main() {
	inputBytes, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	input := strings.TrimSpace(string(inputBytes))

	start := time.Now()
	p1 := part1(input)
	fmt.Printf("Part1 input is %d (%s)\n", p1, ms(time.Since(start)))

	start = time.Now()
	p2 := part2(input)
	fmt.Printf("Part2 input is %d (%s)\n", p2, ms(time.Since(start)))
}

func ms(d time.Duration) string {
	return fmt.Sprintf("%010.6fms", float64(d)/float64(time.Millisecond))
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
		{"example1.txt", 0},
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
		{"example1.txt", 0},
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
EOF
fi

mkdir -p testdata
if [[ ! -f testdata/example1.txt ]]; then
	touch testdata/example1.txt
fi

if [[ ! -f run.sh ]]; then
	cat >run.sh <<'EOF'
#!/usr/bin/env bash
echo -e "\n\n========= Run at $(date '+%Y-%m-%d %H:%M:%S') ========="
time { go test -v -failfast && go run .; }
EOF
	chmod +x run.sh
fi

aocli get
