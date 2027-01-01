package main

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"sync"
)

type Message struct {
	From int
	To   int
}

type Graph struct {
	N   int
	M   int
	S   int
	Adj [][]int
}

func readGraphSI(filename string) (*Graph, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("error at file opening: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)

	nextInt := func() (int, error) {
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return 0, err
			}
			return 0, fmt.Errorf("unexpected end of file")
		}
		return strconv.Atoi(strings.TrimSpace(scanner.Text()))
	}

	n, err := nextInt()
	if err != nil {
		return nil, err
	}
	m, err := nextInt()
	if err != nil {
		return nil, err
	}
	s, err := nextInt()
	if err != nil {
		return nil, err
	}

	adj := make([][]int, n)
	for i := 0; i < m; i++ {
		u, err := nextInt()
		if err != nil {
			return nil, fmt.Errorf("error at reading edge %d: %w", i+1, err)
		}
		v, err := nextInt()
		if err != nil {
			return nil, fmt.Errorf("error at reading edge %d: %w", i+1, err)
		}
		if u >= 0 && u < n && v >= 0 && v < n {
			adj[u] = append(adj[u], v)
			adj[v] = append(adj[v], u)
		}
	}

	return &Graph{N: n, M: m, S: s, Adj: adj}, nil
}

func runNodeSI(
	id int,
	neighbors []int,
	initialInfected bool,
	inCh <-chan Message,
	roundStart <-chan struct{},
	roundDone chan<- int,
	wg *sync.WaitGroup,
) {
	defer wg.Done()
	infected := initialInfected

	for range roundStart {
		sentInRound := 0
		if infected && len(neighbors) > 0 {
			// Push: alege aleator un vecin si trimite mesaj prin canalul acestuia.
			// In varianta sincrona, canalul fiecarui nod are buffer suficient
			// sau este drenat in faza de receptie a rundei.
			_ = neighbors[rand.IntN(len(neighbors))]
			sentInRound = 1
		}
		roundDone <- sentInRound

		// Receptia mesajelor primite in aceasta runda (fara a afecta decizia de trimitere din aceeasi runda).
		newlyInfected := false
		for {
			select {
			case msg := <-inCh:
				if msg.To == id {
					newlyInfected = true
				}
			default:
				if newlyInfected {
					infected = true
				}
				roundDone <- func() int {
					if infected {
						return 1
					}
					return 0
				}()
				goto nextRound
			}
		}
	nextRound:
	}
}

func simulateSI(g *Graph) (rounds int, totalMessages int) {
	if g.N <= 1 {
		return 0, 0
	}

	infected := make([]bool, g.N)
	infected[g.S] = true

	infectedCount := 1
	for infectedCount < g.N {
		rounds++

		// Colectam nodurile care erau deja infectate la inceputul rundei.
		active := make([]int, 0, infectedCount)
		for i := 0; i < g.N; i++ {
			if infected[i] {
				active = append(active, i)
			}
		}

		// Canale per nod pentru mesajele Push din aceasta runda.
		channels := make([]chan Message, g.N)
		for i := 0; i < g.N; i++ {
			channels[i] = make(chan Message, g.N)
		}

		var wg sync.WaitGroup
		var mu sync.Mutex
		roundMsgs := 0

		for _, u := range active {
			if len(g.Adj[u]) == 0 {
				continue
			}
			wg.Add(1)
			go func(from int) {
				defer wg.Done()
				to := g.Adj[from][rand.IntN(len(g.Adj[from]))]
				channels[to] <- Message{From: from, To: to}
				mu.Lock()
				roundMsgs++
				mu.Unlock()
			}(u)
		}
		wg.Wait()

		totalMessages += roundMsgs

		// Procesam mesajele sosite si actualizam starea la finalul rundei.
		for i := 0; i < g.N; i++ {
			close(channels[i])
			for range channels[i] {
				infected[i] = true
			}
		}

		infectedCount = 0
		for i := 0; i < g.N; i++ {
			if infected[i] {
				infectedCount++
			}
		}

		if roundMsgs == 0 && infectedCount < g.N {
			// Graf deconectat sau nod izolat: nu se mai pot infecta toate nodurile.
			break
		}
	}

	return rounds, totalMessages
}

func main() {
	g, err := readGraphSI("input.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	rounds, totalMsgs := simulateSI(g)
	fmt.Println(rounds)
	fmt.Println(totalMsgs)
}
