package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

type Op int

const (
	OpNum Op = iota
	OpMult
	OpDiv
	OpSwap
	OpOct
	OpBksp
)

type Cmd struct {
	op   Op
	opr1 int
	opr2 int
}

func (o Op) String() string {
	switch o {
	case OpNum:
		return "num"
	case OpMult:
		return "mult"
	case OpDiv:
		return "div"
	case OpSwap:
		return "swap"
	case OpOct:
		return "oct"
	case OpBksp:
		return "bksp"
	}
	return fmt.Sprintf("Op(%d)", int(o))
}

func (c Cmd) String() string {
	switch c.op {
	case OpNum:
		return fmt.Sprintf("=%d", c.opr1)
	case OpMult:
		return fmt.Sprintf("*%d", c.opr1)
	case OpDiv:
		return fmt.Sprintf("/%d", c.opr1)
	case OpSwap:
		return fmt.Sprintf("%d->%d", c.opr1, c.opr2)
	case OpOct:
		return "oct"
	case OpBksp:
		return "bksp"
	}
	return fmt.Sprintf("[%v %d %d]", c.op, c.opr1, c.opr2)
}

func main() {
	inputBytes, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	input := strings.TrimSpace(string(inputBytes))

	start := time.Now()
	p1 := part1(input, 3)
	fmt.Printf("Part1 input is %d (%s)\n", p1, ms(time.Since(start)))

	start = time.Now()
	p2 := part2(input)
	fmt.Printf("Part2 input is %d (%s)\n", p2, ms(time.Since(start)))
}

func ms(d time.Duration) string {
	return fmt.Sprintf("%010.6fms", float64(d)/float64(time.Millisecond))
}

func part1(data string, steps int) int {
	cmds := parseCommands(data)
	log.Printf("cmds is %v", cmds)

	numbers := combinations(cmds, steps)
	total := sumNumbers(numbers)
	return total
}

func part2(data string) int {
	return 0
}

func sumNumbers(numbers map[int]bool) int {
	total := 0
	for n := range numbers {
		if numbers[n] {
			total += n
		}
	}
	return total
}

func combinations(cmds []Cmd, steps int) map[int]bool {
	numbers := map[int]bool{0: true}

	save := func(cmds []Cmd) {
		num := calc(cmds)
		numbers[num] = true
	}

	product(cmds, steps, save)

	return numbers
}

func calc(cmds []Cmd) int {
	num := 0

	for _, cmd := range cmds {
		switch cmd.op {
		case OpNum:
			num *= 10
			num += cmd.opr1
		case OpMult:
			num *= cmd.opr1
		case OpDiv:
			num /= cmd.opr1
		case OpSwap:
			newNum, err := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(num), strconv.Itoa(cmd.opr1), strconv.Itoa(cmd.opr2)))
			if err != nil {
				log.Fatalf("Failed to convert string to number: %v", err)
			}
			num = newNum
		case OpOct:
			newNum, err := strconv.ParseInt(strconv.FormatInt(int64(num), 8), 10, 0)
			if err != nil {
				log.Fatalf("failed to convert int: %v", err)
			}
			num = int(newNum)
		case OpBksp:
			num /= 10
		}
	}

	log.Printf("calc(%v) -> %d", cmds, num)
	return num
}

func product(cmds []Cmd, steps int, save func([]Cmd)) {
	idx := make([]int, steps)
	out := make([]Cmd, steps)
	mItem := len(cmds) - 1

	for {
		for i, j := range idx {
			out[i] = cmds[j]
		}
		save(out)

		i := steps - 1

		for i >= 0 && idx[i] == mItem {
			idx[i] = 0
			i--

			if i < 0 {
				return
			}
		}

		idx[i] += 1
	}
}

func parseCommands(data string) []Cmd {
	cmds := []Cmd{}

	for tok := range strings.FieldsSeq(string(data)) {
		tok = strings.TrimSuffix(strings.TrimPrefix(tok, "["), "]")

		if tok[0] == '*' || tok[0] == '/' {
			opr1, err := strconv.Atoi(tok[1:])
			if err != nil {
				log.Fatalf("Cannot parse mult %#v: %s", tok, err)
			}
			var op Op
			if tok[0] == '*' {
				op = OpMult
			} else {
				op = OpDiv
			}
			cmds = append(cmds, Cmd{op: op, opr1: opr1})
		} else if tok == "oct" {
			cmds = append(cmds, Cmd{op: OpOct})
		} else if tok == "bksp" {
			cmds = append(cmds, Cmd{op: OpBksp})
		} else if a, b, ok := strings.Cut(tok, "->"); ok {
			opr1, err := strconv.Atoi(a)
			if err != nil {
				log.Fatalf("Cannot parse A %#v: %s", a, err)
			}
			opr2, err := strconv.Atoi(b)
			if err != nil {
				log.Fatalf("Cannot parse B %#v: %s", b, err)
			}
			cmds = append(cmds, Cmd{op: OpSwap, opr1: opr1, opr2: opr2})
		} else if num, err := strconv.Atoi(tok); err == nil {
			cmds = append(cmds, Cmd{op: OpNum, opr1: num})
		} else {
			log.Fatalf("Cannot parse token %#v", tok)
		}
	}

	return cmds
}
