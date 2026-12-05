package main

import (
	"fmt"
	"log"
	"maps"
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
	numbers := combinationsFixed(cmds, steps)
	total := sumNumbers(numbers)
	return total
}

func part2(data string) int {
	cmds := parseCommands(data)
	numbers := combinationsUnique(cmds)
	total := sumNumbers(numbers)
	return total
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

func combinationsFixed(cmds []Cmd, steps int) map[int]bool {
	numbers := map[int]bool{0: true}

	for range steps {
		oldNumbers := maps.Clone(numbers)
		for num := range oldNumbers {
			for _, cmd := range cmds {
				newNum := calc(num, cmd)
				numbers[newNum] = true
			}
		}
	}

	return numbers
}

func combinationsUnique(cmds []Cmd) map[int]bool {
	numbers := map[int]bool{0: true}

	for foundNew := true; foundNew; {
		oldNumbers := maps.Clone(numbers)
		for num := range oldNumbers {
			for _, cmd := range cmds {
				newNum := calc(num, cmd)
				numbers[newNum] = true
			}
		}

		foundNew = len(numbers) > len(oldNumbers)
	}
	return numbers
}

func calc(num int, cmd Cmd) int {
	newNum := 0

	switch cmd.op {
	case OpNum:
		newNum = num * 10
		newNum += cmd.opr1
	case OpMult:
		newNum = num * cmd.opr1
	case OpDiv:
		newNum = num / cmd.opr1
	case OpSwap:
		swappedNum, err := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(num), strconv.Itoa(cmd.opr1), strconv.Itoa(cmd.opr2)))
		if err != nil {
			log.Fatalf("Failed to convert string to number: %v", err)
		}
		newNum = swappedNum
	case OpOct:
		convertedNum, err := strconv.ParseInt(strconv.FormatInt(int64(num), 8), 10, 0)
		if err != nil {
			log.Fatalf("failed to convert int: %v", err)
		}
		newNum = int(convertedNum)
	case OpBksp:
		newNum = num / 10
	}

	if newNum > 9999 {
		return num
	}
	return newNum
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
