package main

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"sync"
	"time"
)

// Message reprezinta un mesaj transmis intre noduri in Runda 1 sau 2
type Message struct {
	SenderID int
	Round    int // 1 pentru starea curenta , 2 pentru valoarea Tie
	Value    int // 0 sau 1
}
type Node struct {
	id          int
	x           int // starea curenta x_i(t)
	s           int
	n           int  // numarul de noduri din sistem
	isByzantine bool // comportamentul la iteratia curenta
	inbox       chan Message
}

func ByzFlood(node *Node, neighbors []*Node) {

	for t := range node.s + 2 {

		// we choose the byzantine nodes

		if node.id < node.s {
			node.isByzantine = true
		} else {
			node.isByzantine = false
		}

		// ------------------
		// Round 1
		// ------------------

		for _, i := range neighbors { // broadcast
			if node.isByzantine == true {
				msgSend := Message{SenderID: node.id, Round: 1, Value: 1 - node.x}
				i.inbox <- msgSend
			} else {
				msgSend := Message{SenderID: node.id, Round: 1, Value: node.x}
				i.inbox <- msgSend
			}
		}

		countOnes := node.x        // we include its own value as well
		for _ = range node.n - 1 { // reveive
			msgRecv := <-node.inbox
			countOnes = countOnes + msgRecv.Value
		}

		var maj, mult int
		if countOnes >= node.n/2+1 {
			maj = 1
			mult = countOnes
		} else {
			maj = 0
			mult = node.n - countOnes
		}

		time.Sleep(time.Millisecond * 10) // simulate syncronisation

		// ------------------
		// Round 2
		// ------------------

		if t == node.id {
			for _, i := range neighbors { // broadcast
				if node.isByzantine == true {
					random := rand.IntN(2)
					msgSend := Message{SenderID: node.id, Round: 2, Value: random}
					i.inbox <- msgSend

				} else {
					msgSend := Message{SenderID: node.id, Round: 2, Value: maj}
					i.inbox <- msgSend

				}
			}
			node.x = maj
		} else {
			tie := <-node.inbox
			if mult > node.n/2+node.s {
				node.x = maj
			} else {
				node.x = tie.Value
			}
		}
		time.Sleep(time.Millisecond * 10) // simulate syncronisation

	}
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var n, s int
	if scanner.Scan() {
		fmt.Sscanf(scanner.Text(), "%d %d", &n, &s)
	}

	var states string
	for scanner.Scan() {
		line := strings.ReplaceAll(scanner.Text(), " ", "")
		if line != "" {
			states = line
			break
		}
	}

	// 1. initialise nodes
	nodes := make([]*Node, n)
	for i := 0; i < n; i++ {
		nodes[i] = &Node{
			id:    i,
			x:     int(states[i] - '0'),
			s:     s,
			n:     n,
			inbox: make(chan Message, n*10),
		}
	}

	// 2. gorutines
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		neighbors := make([]*Node, 0, n-1)
		for j := 0; j < n; j++ {
			if i != j {
				neighbors = append(neighbors, nodes[j])
			}
		}

		wg.Add(1)
		go func(curr *Node, neigh []*Node) {
			defer wg.Done()
			ByzFlood(curr, neigh)
		}(nodes[i], neighbors)
	}

	wg.Wait()

	// 3. print the result
	fmt.Println(nodes[n-1].x)
}
