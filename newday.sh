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
		{"testdata/example1.txt", -123},
		{"input.txt", -123},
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
		{"testdata/example1.txt", -123},
		{"input.txt", -123},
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
EOF
fi

mkdir -p testdata
if [[ ! -f testdata/example1.txt ]]; then
	touch testdata/example1.txt
fi

if [[ ! -f run.sh ]]; then
	cat >run.sh <<'EOF'
#!/usr/bin/env bash
clear
echo -e "\n\n========= Run at $(date '+%Y-%m-%d %H:%M:%S') ========="
bin="${TMPDIR:-/tmp}/$(basename "$PWD").test"
go test -c -o "$bin" || exit 1
exec "$bin" -test.count=1 -test.v -test.failfast -test.parallel=1
EOF
	chmod +x run.sh
fi

aocli get
