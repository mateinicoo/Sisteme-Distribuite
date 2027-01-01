package main

import (
	"bufio"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
)

type Edge struct {
	U int
	V int
}

type AvgGraph struct {
	N      int
	M      int
	K      int
	Values []float64
	Edges  []Edge
}

func readAvgGraph(filename string) (*AvgGraph, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("error at file opening: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)

	nextToken := func() (string, error) {
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return "", err
			}
			return "", fmt.Errorf("unexpected end of file")
		}
		return strings.TrimSpace(scanner.Text()), nil
	}

	nextInt := func() (int, error) {
		tok, err := nextToken()
		if err != nil {
			return 0, err
		}
		return strconv.Atoi(tok)
	}

	nextFloat := func() (float64, error) {
		tok, err := nextToken()
		if err != nil {
			return 0, err
		}
		return strconv.ParseFloat(tok, 64)
	}

	n, err := nextInt()
	if err != nil {
		return nil, err
	}
	m, err := nextInt()
	if err != nil {
		return nil, err
	}
	k, err := nextInt()
	if err != nil {
		return nil, err
	}

	values := make([]float64, n)
	for i := 0; i < n; i++ {
		val, err := nextFloat()
		if err != nil {
			return nil, fmt.Errorf("error at reading initial value %d: %w", i, err)
		}
		values[i] = val
	}

	edges := make([]Edge, 0, m)
	for i := 0; i < m; i++ {
		u, err := nextInt()
		if err != nil {
			return nil, fmt.Errorf("error at reading edge %d: %w", i+1, err)
		}
		v, err := nextInt()
		if err != nil {
			return nil, fmt.Errorf("error at reading edge %d: %w", i+1, err)
		}
		edges = append(edges, Edge{U: u, V: v})
	}

	return &AvgGraph{
		N:      n,
		M:      m,
		K:      k,
		Values: values,
		Edges:  edges,
	}, nil
}

func hasConsensus(vals []float64, eps float64) (bool, float64) {
	if len(vals) == 0 {
		return true, 0
	}
	minVal, maxVal := vals[0], vals[0]
	sum := 0.0
	for _, v := range vals {
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
		sum += v
	}
	if (maxVal - minVal) <= eps {
		return true, sum / float64(len(vals))
	}
	return false, 0
}

func main() {
	g, err := readAvgGraph("input.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	if len(g.Edges) > 0 {
		for t := 0; t < g.K; t++ {
			e := g.Edges[rand.IntN(len(g.Edges))]
			avg := (g.Values[e.U] + g.Values[e.V]) / 2.0
			g.Values[e.U] = avg
			g.Values[e.V] = avg
		}
	}

	const eps = 1e-4
	if ok, consensus := hasConsensus(g.Values, eps); ok {
		fmt.Printf("Consens: %.4f\n", consensus)
		return
	}

	parts := make([]string, len(g.Values))
	for i, v := range g.Values {
		if math.Abs(v) < 1e-12 {
			v = 0
		}
		parts[i] = fmt.Sprintf("%.4f", v)
	}
	fmt.Println(strings.Join(parts, " "))
}
