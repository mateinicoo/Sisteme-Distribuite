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
	id   int
	x    int
	n    int
	done chan struct{}
}

type Msg struct {
	id  int
	op  string
	val int
}

func server(node Node, in <-chan Msg, out []chan<- Msg) {

	ackCount := 0
	initiatorId := 0

	// helping function for transmitting the messages
	startPropagation := func(initId int, val int) {
		node.x = val
		if node.n == 1 {
			out[initId] <- Msg{op: "W5", val: node.x}
			return
		}
		initiatorId = initId
		ackCount = node.n - 1
		msg := Msg{op: "W3", val: node.x}
		for i := 1; i < node.n; i++ {
			out[i] <- msg
		}
	}

	// executing the requests
	for elem := range in {

		switch elem.op {
		case "R":
			fmt.Println(node.x)
			node.done <- struct{}{}
		case "W":
			if node.id != 0 {
				out[0] <- Msg{id: node.id, op: "W2", val: elem.val}
			} else {
				startPropagation(0, elem.val)
			}
		case "W2":
			startPropagation(elem.id, elem.val)
		case "W3":
			node.x = elem.val
			out[0] <- Msg{id: node.id, op: "W4", val: node.x}
		case "W4":
			ackCount--
			if ackCount == 0 {
				out[initiatorId] <- Msg{op: "W5", val: node.x}
			}
		case "W5":
			node.done <- struct{}{}
		}
	}
}

func main() {
	file, err := os.Open("date.txt")
	if err != nil {
		log.Fatalf("File openning error: %v", err)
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
		node := Node{id: i, x: 0, n: n, done: done}
		go server(node, channels[i], outChannels)
	}

	for range m {
		if !scanner.Scan() {
			break
		}

		elements := strings.Fields(scanner.Text())
		op := elements[0]
		msgId, _ := strconv.Atoi(elements[1])

		if op == "W" && len(elements) >= 3 {
			value, _ := strconv.Atoi(elements[2])
			channels[msgId] <- Msg{id: msgId, op: op, val: value}
		} else if op == "R" {
			channels[msgId] <- Msg{id: msgId, op: op}
		}

		<-done

	}

	for i := range n {
		close(channels[i])
	}

}
