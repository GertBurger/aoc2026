package main

import (
	"fmt"
	"log"
	"maps"
	"math/big"
	"slices"
	"strconv"
	"strings"

	z3 "github.com/Z3Prover/z3/src/api/go"
)

type Point struct{ X, Y int }

func (p Point) Add(q Point) Point     { return Point{p.X + q.X, p.Y + q.Y} }
func (p Point) Sub(q Point) Point     { return Point{p.X - q.X, p.Y - q.Y} }
func (p Point) Between(q Point) Point { return Point{(p.X + q.X) / 2, (p.Y + q.Y) / 2} }
func (p Point) Inverse() Point        { return Point{-p.X, -p.Y} }
func (p Point) String() string        { return fmt.Sprintf("(%d, %d)", p.X, p.Y) }

type TargetPositions = map[string]Point

type Anchor struct {
	target string
	action string
	l1     string
	l2     string
	xy     Point
}

type TargetAnchors = map[string][]Anchor

func (anchor Anchor) Inverse() []Anchor {
	switch anchor.action {
	case "at":
		return []Anchor{}
	case "between":
		return []Anchor{}
	case "from":
		return []Anchor{{target: anchor.l1, action: "from", l1: anchor.target, l2: anchor.l2, xy: anchor.xy.Inverse()}}
	}

	panic("anchor.Inverse() Invalid action")
}

func (anchor Anchor) ActionString() string {
	return fmt.Sprintf("{%s-%s-%s-%s}", anchor.action, anchor.l1, anchor.l2, anchor.xy)
}

func (anchor Anchor) SameHint(b Anchor) bool {
	if anchor.action != b.action || anchor.xy != b.xy {
		return false
	}
	return anchor.l1 == b.l1 && anchor.l2 == b.l2 ||
		anchor.action == "between" && anchor.l1 == b.l2 && anchor.l2 == b.l1
}

func part1(data string) (int, int) {
	targetAnchors := parse(data)
	xy := findTarget(targetAnchors, "SHOVEL")
	return xy.X, xy.Y
}

func part2(data string) (int, int) {
	targetAnchors := parse(data)
	target := "X"
	positions := solvePositions2(targetAnchors, target)
	xy := positions[target]
	return xy.X, xy.Y
}

func axis(p Point, i int) int {
	if i == 0 {
		return p.X
	}
	return p.Y
}

// z3Rat parses Z3's real-number text: "12.0", "(- 12.0)", "(/ 25 2)", "(- (/ 25 2))".
func z3Rat(e *z3.Expr) (*big.Rat, error) {
	s := e.String()
	neg := strings.HasPrefix(s, "(- ")
	if neg {
		s = strings.TrimSuffix(strings.TrimPrefix(s, "(- "), ")")
	}
	if f := strings.Fields(strings.Trim(s, "()")); len(f) == 3 && f[0] == "/" {
		s = f[1] + "/" + f[2]
	}
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		return nil, fmt.Errorf("cannot parse z3 value %q", e.String())
	}
	if neg {
		r.Neg(r)
	}
	return r, nil
}

func solvePositions2(targetAnchors TargetAnchors, goal string) TargetPositions {
	ctx := z3.NewContext()
	num := func(n int) *z3.Expr { return ctx.MkReal(n, 1) }
	two := num(2)

	vars := map[string]*z3.Expr{}
	v := func(name string, i int) *z3.Expr {
		key := name + [2]string{".x", ".y"}[i]
		e, ok := vars[key]
		if !ok {
			e = ctx.MkRealConst(key)
			vars[key] = e
		}
		return e
	}
	s := ctx.NewSolver()

	for _, anchors := range targetAnchors {
		for _, a := range anchors {
			for i := range 2 { // 0 = x, 1 = y
				t := v(a.target, i)
				switch a.action {
				case "at":
					s.Assert(ctx.MkEq(t, num(axis(a.xy, i))))
				case "from":
					s.Assert(ctx.MkEq(t, ctx.MkAdd(v(a.l1, i), num(axis(a.xy, i)))))
				case "between":
					s.Assert(ctx.MkEq(ctx.MkMul(two, t), ctx.MkAdd(v(a.l1, i), v(a.l2, i))))
				}
			}
		}
	}
	if st := s.Check(); st != z3.Satisfiable {
		panic(fmt.Sprintf("constraints are %v", st))
	}
	model := s.Model()

	var vals [2]*z3.Expr
	var res [2]int
	for i := range 2 {
		vals[i], _ = model.Eval(v(goal, i), true)
		r, err := z3Rat(vals[i])
		if err != nil {
			panic(err)
		}
		if !r.IsInt() {
			panic(fmt.Sprintf("%s is not on an integer coordinate: %s", goal, r.RatString()))
		}
		res[i] = int(r.Num().Int64())
	}

	s.Push()
	s.Assert(ctx.MkOr(
		ctx.MkNot(ctx.MkEq(v(goal, 0), vals[0])),
		ctx.MkNot(ctx.MkEq(v(goal, 1), vals[1])),
	))
	if s.Check() != z3.Unsatisfiable {
		panic(goal + " is not determined by the input")
	}
	s.Pop(1)

	return TargetPositions{goal: {res[0], res[1]}}
}

func solvePositions(targetAnchors TargetAnchors, goal string) TargetPositions {
	anchorOwners := findSharedAnchors(targetAnchors)
	anchors := []Anchor{}
	for _, tAnchors := range targetAnchors {
		anchors = append(anchors, tAnchors...)
	}

	positions := TargetPositions{}
	// Cycles to solve all required positions in
	for cycle := range 1000 {
		startNumberPositions := len(positions)
		// Iterate over all known instructions, attempting to solve them and
		// their aliases + extrapolated positions (anchor variations)
		for _, anchor := range anchors {
			switch anchor.action {
			case "at":
				newTarget := anchor.target
				newLocation := anchor.xy
				if existingPosition, hasExistingPosition := positions[newTarget]; hasExistingPosition {
					if existingPosition != anchor.xy {
						log.Fatalf("Conflicting AT locations for %s: %s and %s (existing) <- %v", newTarget, newLocation, existingPosition, anchor)
					}
				} else {
					log.Printf("AT %s -> %s", newTarget, newLocation)
					positions[newTarget] = newLocation
				}
			case "between":
				targetPosition, hasTargetPosition := positions[anchor.target]
				l1Position, hasL1Position := positions[anchor.l1]
				l2Position, hasL2Position := positions[anchor.l2]

				if hasL1Position && hasL2Position {
					newLocation := l1Position.Between(l2Position)
					newTarget := anchor.target
					if existingPosition, hasExistingPosition := positions[newTarget]; hasExistingPosition {
						if existingPosition != newLocation {
							log.Fatalf("Conflicting BETWEEN locations for %s: %s and %s (existing) <- %v", newTarget, newLocation, existingPosition, anchor)
						}
					} else {
						log.Printf("BETWEEN %v %s -> %s", anchor, newTarget, newLocation)
						positions[newTarget] = newLocation
					}

				} else if hasTargetPosition && hasL1Position {
					newLocation := targetPosition.Add(targetPosition.Sub(l1Position))
					newTarget := anchor.l2

					if existingPosition, hasExistingPosition := positions[newTarget]; hasExistingPosition {
						if existingPosition != newLocation {
							log.Fatalf("Conflicting BETWEEN L1 locations for %s: %s and %s (existing) <- %v", newTarget, newLocation, existingPosition, anchor)
						}
					} else {
						log.Printf("BETWEEN L1 %v %s -> %s", anchor, newTarget, newLocation)
						positions[newTarget] = newLocation
					}

				} else if hasTargetPosition && hasL2Position {
					newLocation := targetPosition.Add(targetPosition.Sub(l2Position))
					newTarget := anchor.l1

					if existingPosition, hasExistingPosition := positions[newTarget]; hasExistingPosition {
						if existingPosition != newLocation {
							log.Fatalf("Conflicting BETWEEN L2 locations for %s: %s and %s (existing) <- %v", newTarget, newLocation, existingPosition, anchor)
						}
					} else {
						log.Printf("BETWEEN L2 %v %s -> %s", anchor, newTarget, newLocation)
						positions[newTarget] = newLocation
					}
				}
			case "from":
				targetPosition, hasTargetPosition := positions[anchor.target]
				l1Position, hasL1Position := positions[anchor.l1]

				if hasL1Position {
					newLocation := l1Position.Add(anchor.xy)
					newTarget := anchor.target

					if existingPosition, hasExistingPosition := positions[newTarget]; hasExistingPosition {
						if existingPosition != newLocation {
							log.Fatalf("Conflicting FROM locations for %s: %s and %s (existing) <- %v", newTarget, newLocation, existingPosition, anchor)
						}
					} else {
						log.Printf("FROM %v %s -> %s", anchor, newTarget, newLocation)
						positions[newTarget] = newLocation
					}
				} else if hasTargetPosition {
					newLocation := targetPosition.Sub(anchor.xy)
					newTarget := anchor.l1

					if existingPosition, hasExistingPosition := positions[newTarget]; hasExistingPosition {
						if existingPosition != newLocation {
							log.Fatalf("Conflicting FROM REV locations for %s: %s and %s (existing) <- %v", newTarget, newLocation, existingPosition, anchor)
						}
					} else {
						log.Printf("FROM REV %v  %s -> %s", anchor, newTarget, newLocation)
						positions[newTarget] = newLocation
					}
				}
			default:
				panic("solvePositions invalid anchor action")
			}
		}

		for anchor, targets := range anchorOwners {
			targetPositions := []Point{}
			targetPositionsCount := map[Point]int{}

			for _, target := range targets {
				if existingPosition, hasExistingPosition := positions[target]; hasExistingPosition {
					targetPositions = append(targetPositions, existingPosition)
					targetPositionsCount[existingPosition]++
				}
			}

			if len(targetPositionsCount) > 1 {
				log.Fatalf("Conflicting positions %v for co-located targets %v", targetPositions, targets)
			} else if len(targetPositions) == 1 {
				newLocation := targetPositions[0]
				for _, newTarget := range targets {
					if existingPosition, hasExistingPosition := positions[newTarget]; hasExistingPosition {
						if existingPosition != newLocation {
							log.Fatalf("Conflicting co-locations for %s: %s and %s (existing) <- %v", newTarget, newLocation, existingPosition, anchor)
						}
					} else {
						log.Printf("Co-located on anchor %s: %s %s", anchor, newTarget, newLocation)
						positions[newTarget] = newLocation
					}
				}
			}
		}

		if _, hasGoal := positions[goal]; hasGoal {
			return positions
		}

		positionCountDiff := len(positions) - startNumberPositions
		if positionCountDiff == 0 {
			log.Printf("No new positions from cycle %d, breaking", cycle)
			break
		}

		log.Printf("Cycle %d added %d positions", cycle, positionCountDiff)
	}

	log.Printf("Calculated %d positions:", len(positions))
	for _, target := range slices.Sorted(maps.Keys(positions)) {
		log.Printf(" %s %s", target, positions[target])
	}
	log.Print("Problematic positions:")
	for target, position := range positions {
		if position.X < 500 || position.Y < 500 {
			log.Printf(" %s %s", target, position)
		}
	}
	panic("Failed to calculate required positions")
}

func findSharedAnchors(targetAnchors TargetAnchors) map[string][]string {
	anchorTargets := map[string][]string{}
	for target, anchors := range targetAnchors {
		for _, anchor := range anchors {
			anchorTargets[anchor.ActionString()] = append(anchorTargets[anchor.ActionString()], target)
		}
	}
	return anchorTargets
}

func findTarget(targetAnchors TargetAnchors, target string) Point {
	deps := findDeps(targetAnchors, target)
	positions := calcPositions(deps)
	return positions[target]
}

func findDeps(targetAnchors TargetAnchors, start string) []Anchor {
	deps := []Anchor{}
	queue := []string{start}
	seen := map[string]bool{}

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		anchors, knownTarget := targetAnchors[node]

		if !knownTarget {
			log.Printf("Ignoring dead-end node %s", node)
			continue
		}

		if _, hasSeen := seen[node]; hasSeen {
			continue
		}

		seen[node] = true

		for _, anchor := range anchors {
			deps = append(deps, anchor)

			switch anchor.action {
			case "at":
			// no deps
			case "between":
				queue = append(queue, anchor.l1)
				queue = append(queue, anchor.l2)
			case "from":
				queue = append(queue, anchor.l1)
			default:
				log.Fatalf("findDeps Invalid action %#v", anchor)
			}
		}
	}

	slices.Reverse(deps)
	return deps
}

func calcPositions(deps []Anchor) TargetPositions {
	positions := TargetPositions{}

	for _, anchor := range deps {
		switch anchor.action {
		case "at":
			positions[anchor.target] = anchor.xy
		case "between":
			positions[anchor.target] = positions[anchor.l1].Between(positions[anchor.l2])
		case "from":
			positions[anchor.target] = positions[anchor.l1].Add(anchor.xy)
		default:
			log.Fatalf("calcPositions Invalid anchor %v", anchor)
		}
	}

	return positions
}

func findEquals(targetAnchors TargetAnchors, base Anchor) []Anchor {
	equals := []Anchor{}

	for _, anchors := range targetAnchors {
		for _, anchor := range anchors {
			if base.SameHint(anchor) {
				equals = append(equals, anchor)
			}
		}
	}

	return equals
}

func parse(data string) TargetAnchors {
	targetAnchors := TargetAnchors{}

	for line := range strings.Lines(data) {
		line = strings.TrimSpace(line)
		parts := strings.Split(line, " ")
		// log.Printf("Parsing line %#v", parts)
		target := parts[0]

		var anchor Anchor
		switch parts[2] {
		case "at":
			// E is at 10379,13888
			xy := parseCoord(parts[3])
			anchor = Anchor{target: target, action: "at", xy: xy}
		case "between":
			// SHOVEL is between F and C
			betweens := []string{parts[3], parts[5]}
			slices.Sort(betweens)
			anchor = Anchor{target: target, action: "between", l1: betweens[0], l2: betweens[1]}
		default:
			// G is +0,-0 from H
			xy := parseCoord(parts[2])
			anchor = Anchor{target: target, action: "from", l1: parts[4], xy: xy}
		}
		targetAnchors[target] = append(targetAnchors[target], anchor)
	}

	return targetAnchors
}

func parseCoord(part string) Point {
	parts := strings.Split(part, ",")
	if len(parts) != 2 {
		log.Fatalf("%v is not a coord", part)
	}

	x, err := strconv.Atoi(parts[0])
	if err != nil {
		log.Fatalf("Failed to parse x %v: %s", part[0], err)
	}

	y, err := strconv.Atoi(parts[1])
	if err != nil {
		log.Fatalf("Failed to parse y %v: %s", part[1], err)
	}

	return Point{X: x, Y: y}
}
