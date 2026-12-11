package main

import (
	"cmp"
	"log"
	"slices"
	"strconv"
	"strings"
)

type Step struct {
	op         string
	opAmount   int
	pred       string
	predAmount int
}

type Interval = [2]int

func SortInterval(a, b Interval) int { return cmp.Compare(a[0], b[0]) }

func (s Step) Apply(acc int) int {
	if s.CanApply(acc) {
		return s.ApplyOp(acc)
	}

	return acc
}

func (s Step) ApplyOp(acc int) int {
	if s.op == "+" {
		return acc + s.opAmount
	}

	return s.opAmount - acc
}

func (s Step) UndoOp(answer int) int {
	if s.op == "+" {
		return answer - s.opAmount
	}

	return s.opAmount - answer
}

func (s Step) UndoOpInterval(answer Interval) Interval {
	a := s.UndoOp(answer[0])
	b := s.UndoOp(answer[1])

	if a < b {
		return Interval{a, b}
	}
	return Interval{b, a}
}

func (s Step) InverseInterval(answer Interval) []Interval {
	answers := []Interval{}

	switch s.pred {
	case ">":
		idle := Interval{answer[0], min(answer[1], s.predAmount)}
		if idle[0] <= idle[1] {
			answers = append(answers, idle)
		}

		u := s.UndoOpInterval(answer)
		fired := Interval{max(u[0], s.predAmount+1), u[1]}
		if fired[0] <= fired[1] {
			answers = append(answers, fired)
		}
	case "<":
		idle := Interval{max(answer[0], s.predAmount), answer[1]}
		if idle[0] <= idle[1] {
			answers = append(answers, idle)
		}

		u := s.UndoOpInterval(answer)
		fired := Interval{u[0], min(u[1], s.predAmount-1)}
		if fired[0] <= fired[1] {
			answers = append(answers, fired)
		}
	default:
		answers = append(answers, s.UndoOpInterval(answer))
	}

	return slices.SortedFunc(slices.Values(answers), SortInterval)
}

func (s Step) Inverse(answer int) []int {
	answers := []int{}
	acc := s.UndoOp(answer)
	if s.CanApply(acc) {
		answers = append(answers, acc)
	}

	if !s.CanApply(answer) {
		answers = append(answers, answer)
	}

	// log.Printf("  Inverse(%d) on %v gives %v", answer, s, answers)
	return answers
}

func (s Step) CanApply(acc int) bool {
	switch s.pred {
	case ">":
		if acc > s.predAmount {
			return true
		}
	case "<":
		if acc < s.predAmount {
			return true
		}
	default:
		return true
	}

	return false
}

type Steps = []Step

func part1(data string) int {
	steps := parseSteps(data)
	return runSteps(steps, 2026)
}

func part2(data string) int {
	steps := parseSteps(data)

	return reverseSteps(steps, 2026)
}

func runSteps(steps Steps, acc int) int {
	for _, step := range steps {
		acc = step.Apply(acc)
	}

	return acc
}

func reverseSteps(steps []Step, answer int) int {
	steps = slices.Clone(steps)
	slices.Reverse(steps)

	values := []Interval{{answer, answer}}
	for i, step := range steps {
		log.Printf("Step %d %v with %d intervals", i, step, len(values))
		newValues := []Interval{}

		for _, interval := range values {
			newIntervals := step.InverseInterval(interval)
			newValues = append(newValues, newIntervals...)
		}

		slices.SortFunc(newValues, SortInterval)

		values = []Interval{}

		for _, newInterval := range newValues {
			lastPos := len(values) - 1

			if lastPos < 0 {
				values = append(values, newInterval)
				continue
			}

			lastVal := values[lastPos]

			if lastVal[1] > newInterval[1] {
				continue
			} else if lastVal[1]+1 >= newInterval[0] {
				values[lastPos][1] = newInterval[1]
			} else {
				values = append(values, newInterval)
			}
		}
	}

	total := 0
	for _, interval := range values {
		if interval[0] > interval[1] {
			log.Fatalf("Invalid final interval %v", interval)
		}
		total += interval[1] - interval[0] + 1
	}

	return total
}

func parseSteps(data string) Steps {
	steps := Steps{}

	for line := range strings.Lines(data) {
		step := Step{}
		line = strings.TrimSpace(line)[6:]
		parts := strings.Split(line, " ")

		op := parts[1]

		var opAmount int
		if op == "+" {
			opAmount, _ = strconv.Atoi(parts[2])
		} else {
			opAmount, _ = strconv.Atoi(parts[0])
		}

		step.op = op
		step.opAmount = opAmount

		if len(parts) > 3 {
			step.pred = parts[5]
			step.predAmount, _ = strconv.Atoi(parts[6])
		}

		steps = append(steps, step)
	}

	return steps
}
