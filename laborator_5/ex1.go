package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

const maxRobots = 50

type Point struct {
	X float64
	Y float64
}

func distance(a, b Point) float64 {
	return math.Hypot(a.X-b.X, a.Y-b.Y)
}

func readPositions(path string) ([]Point, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	var tokens []string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		tokens = append(tokens, strings.Fields(line)...)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(tokens) < 1 {
		return nil, fmt.Errorf("empty input file")
	}

	n, err := strconv.Atoi(tokens[0])
	if err != nil || n <= 0 {
		return nil, fmt.Errorf("invalid number of robots: %q", tokens[0])
	}
	if n > maxRobots {
		return nil, fmt.Errorf("too many robots (%d); maximum allowed is %d", n, maxRobots)
	}
	if len(tokens) < 1+2*n {
		return nil, fmt.Errorf("expected %d coordinate pairs, got %d tokens", n, len(tokens)-1)
	}

	pts := make([]Point, n)
	for i := 0; i < n; i++ {
		x, err := strconv.ParseFloat(tokens[1+2*i], 64)
		if err != nil {
			return nil, fmt.Errorf("invalid X coordinate at robot %d: %w", i, err)
		}
		y, err := strconv.ParseFloat(tokens[1+2*i+1], 64)
		if err != nil {
			return nil, fmt.Errorf("invalid Y coordinate at robot %d: %w", i, err)
		}
		pts[i] = Point{X: x, Y: y}
	}
	return pts, nil
}

// compressPositions merges positions that are closer than eps into clusters
// represented by their mean position.
func compressPositions(pts []Point, eps float64) []Point {
	if len(pts) == 0 {
		return nil
	}
	visited := make([]bool, len(pts))
	var clusters []Point

	for i := 0; i < len(pts); i++ {
		if visited[i] {
			continue
		}
		visited[i] = true
		sumX, sumY := pts[i].X, pts[i].Y
		count := 1.0

		for j := i + 1; j < len(pts); j++ {
			if !visited[j] && distance(pts[i], pts[j]) <= eps {
				visited[j] = true
				sumX += pts[j].X
				sumY += pts[j].Y
				count++
			}
		}
		clusters = append(clusters, Point{X: sumX / count, Y: sumY / count})
	}
	return clusters
}

// averagingStep executes one synchronous Look-Compute-Move cycle.
// Look:    observe neighbors within commRadius
// Compute: newPos = (pos + sum(neighbors)) / (1 + len(neighbors))
// Move:    update position
func averagingStep(robots []Point, commRadius float64) []Point {
	n := len(robots)
	next := make([]Point, n)

	for i := 0; i < n; i++ {
		sumX := robots[i].X
		sumY := robots[i].Y
		count := 1.0

		for j := 0; j < n; j++ {
			if i == j {
				continue
			}
			if distance(robots[i], robots[j]) < commRadius {
				sumX += robots[j].X
				sumY += robots[j].Y
				count++
			}
		}
		next[i] = Point{
			X: sumX / count,
			Y: sumY / count,
		}
	}
	return next
}

func main() {
	inputFile := "input.txt"
	radius := 15.0
	eps := 1e-4
	maxIter := 1000

	robots, err := readPositions(inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading input: %v\n", err)
		os.Exit(1)
	}

	robots = compressPositions(robots, eps)
	iter := 0

	for iter < maxIter && len(robots) > 1 {
		next := averagingStep(robots, radius)
		next = compressPositions(next, eps)

		// Check if no robot moved meaningfully (e.g., disconnected clusters at equilibrium).
		maxDelta := 0.0
		if len(next) == len(robots) {
			for i := range robots {
				d := distance(robots[i], next[i])
				if d > maxDelta {
					maxDelta = d
				}
			}
		} else {
			maxDelta = math.Inf(1)
		}

		robots = next
		iter++

		if maxDelta <= eps {
			break
		}
	}

	fmt.Printf("Iterations: %d\n", iter)
	fmt.Printf("Active clusters/robots: %d\n", len(robots))
	for i, p := range robots {
		fmt.Printf("Cluster %d: (%.6f, %.6f)\n", i, p.X, p.Y)
	}
}
