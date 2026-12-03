package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type Node struct {
	id     int
	x      int
	n      int
	done   chan struct{}
	leader int
}

type Msg struct {
	id  int
	op  string
	val int
}

func server(node Node, in <-chan Msg, out []chan<- Msg) {
	ackCount := 0
	pendingVal := 0

	becomeLeaderAndWrite := func(val int) {
		node.leader = node.id
		node.x = val
		for i := range node.n {
			if i != node.id {
				out[i] <- Msg{id: node.id, op: "NEW_LEADER"}
			}
		}
		node.done <- struct{}{}
	}

	for elem := range in {
		switch elem.op {
		case "R":
			fmt.Println(node.x)
			node.done <- struct{}{}

		case "W":
			if node.id == node.leader {
				node.x = elem.val
				node.done <- struct{}{}
			} else {
				pendingVal = elem.val
				out[node.leader] <- Msg{id: node.id, op: "TRANSFER_REQ"}
			}

		case "TRANSFER_REQ":
			out[elem.id] <- Msg{id: node.id, op: "TRANSFER_GRANT", val: node.x}

		case "TRANSFER_GRANT":
			becomeLeaderAndWrite(pendingVal)

		case "NEW_LEADER":
			node.leader = elem.id

		case "SYNC":
			if node.id == node.leader {
				if node.n == 1 {
					node.done <- struct{}{}
					continue
				}
				ackCount = node.n - 1
				for i := range node.n {
					if i != node.id {
						out[i] <- Msg{id: node.id, op: "W4", val: node.x}
					}
				}
			}

		case "W4":
			node.x = elem.val
			out[elem.id] <- Msg{id: node.id, op: "W5"}

		case "W5":
			ackCount--
			if ackCount == 0 {
				node.done <- struct{}{}
			}
		}
	}
}

func main() {
	file, err := os.Open("date.txt")
	if err != nil {
		log.Fatalf("File opening error: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	if !scanner.Scan() {
		log.Fatal("File is empty")
	}
	firstLine := strings.Fields(scanner.Text())
	n, _ := strconv.Atoi(firstLine[0])
	m, _ := strconv.Atoi(firstLine[1])

	channels := make([]chan Msg, n)
	for i := range n {
		channels[i] = make(chan Msg, n)
	}

	outChannels := make([]chan<- Msg, n)
	for i := range n {
		outChannels[i] = channels[i]
	}

	done := make(chan struct{})
	for i := range n {
		node := Node{id: i, x: 0, n: n, done: done, leader: 0}
		go server(node, channels[i], outChannels)
	}

	for range m {
		if !scanner.Scan() {
			break
		}

		elements := strings.Fields(scanner.Text())
		if len(elements) == 0 {
			continue
		}

		op := elements[0]
		if op == "SYNC" {
			for i := range n {
				channels[i] <- Msg{op: "SYNC"}
			}
		} else {
			msgId, _ := strconv.Atoi(elements[1])
			if op == "W" && len(elements) >= 3 {
				value, _ := strconv.Atoi(elements[2])
				channels[msgId] <- Msg{id: msgId, op: "W", val: value}
			} else if op == "R" {
				channels[msgId] <- Msg{id: msgId, op: "R"}
			}
		}

		<-done
	}

	for i := range n {
		close(channels[i])
	}
}
