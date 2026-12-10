package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type operation struct {
	name string
	id   int
	pos  int
	c    string
}

type syncTurn struct {
	senderID int
	ack      chan struct{}
}

func readInput(filename string) (int, int, []operation) {
	file, err := os.Open(filename)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Scan()
	header := strings.Fields(scanner.Text())
	n, _ := strconv.Atoi(header[0])
	m, _ := strconv.Atoi(header[1])

	ops := make([]operation, 0, m)
	for i := 0; i < m; i++ {
		scanner.Scan()
		fields := strings.Fields(scanner.Text())
		name := fields[0]

		switch name {
		case "INS":
			id, _ := strconv.Atoi(fields[1])
			pos, _ := strconv.Atoi(fields[2])
			ops = append(ops, operation{name: "INS", id: id, pos: pos, c: fields[3]})
		case "DEL":
			id, _ := strconv.Atoi(fields[1])
			pos, _ := strconv.Atoi(fields[2])
			ops = append(ops, operation{name: "DEL", id: id, pos: pos})
		case "READ":
			id, _ := strconv.Atoi(fields[1])
			ops = append(ops, operation{name: "READ", id: id})
		case "SYNC":
			ops = append(ops, operation{name: "SYNC"})
		}
	}
	return n, m, ops
}

func IT(op1, op2 operation) operation {
	if op1.name == "noop" || op2.name == "noop" {
		return op1
	}

	if op1.name == "INS" {
		if op2.name == "INS" {
			if op2.pos < op1.pos || (op2.pos == op1.pos && op2.id < op1.id) {
				return operation{name: "INS", id: op1.id, pos: op1.pos + 1, c: op1.c}
			}
			return op1
		} else if op2.name == "DEL" {
			if op2.pos < op1.pos {
				return operation{name: "INS", id: op1.id, pos: op1.pos - 1, c: op1.c}
			}
			return op1
		}
	} else if op1.name == "DEL" {
		if op2.name == "INS" {
			if op2.pos <= op1.pos {
				return operation{name: "DEL", id: op1.id, pos: op1.pos + 1}
			}
			return op1
		} else if op2.name == "DEL" {
			if op2.pos < op1.pos {
				return operation{name: "DEL", id: op1.id, pos: op1.pos - 1}
			} else if op2.pos == op1.pos {
				return operation{name: "noop"}
			}
			return op1
		}
	}
	return op1
}

func applyOp(doc string, op operation) string {
	if op.name == "noop" {
		return doc
	}
	runes := []rune(doc)
	switch op.name {
	case "INS":
		cRune := []rune(op.c)
		res := make([]rune, 0, len(runes)+len(cRune))
		res = append(res, runes[:op.pos]...)
		res = append(res, cRune...)
		res = append(res, runes[op.pos:]...)
		return string(res)
	case "DEL":
		res := make([]rune, 0, len(runes)-1)
		res = append(res, runes[:op.pos]...)
		res = append(res, runes[op.pos+1:]...)
		return string(res)
	}
	return doc
}

func node(
	id int,
	cmdIn <-chan operation,
	cmdDone chan<- struct{},
	turnCh <-chan syncTurn,
	toServer chan<- operation,
	fromServer <-chan operation,
) {
	document := ""
	buffer := []operation{}

	for {
		select {
		case op := <-cmdIn:
			switch op.name {
			case "INS", "DEL":
				document = applyOp(document, op)
				buffer = append(buffer, op)
			case "READ":
				fmt.Printf("\"%s\"\n", document)
			}
			cmdDone <- struct{}{}

		case turn := <-turnCh:
			// Este randul acestui client sa trimita buffer-ul catre server
			for _, op := range buffer {
				toServer <- op
			}
			// Semnalizam finalul buffer-ului printr-o operatie speciala
			toServer <- operation{name: "END_BUF"}
			buffer = nil
			turn.ack <- struct{}{}

		case serverOp := <-fromServer:
			// Pasul 3: Receptia unei operatii de la server
			newBuffer := make([]operation, 0, len(buffer))
			s := serverOp
			for _, localOp := range buffer {
				newBuffer = append(newBuffer, IT(localOp, s))
				s = IT(s, localOp)
			}
			buffer = newBuffer
			document = applyOp(document, s)
		}
	}
}

func server(
	n int,
	syncCmd <-chan struct{},
	syncDone chan<- struct{},
	turnCh []chan syncTurn,
	fromClient []chan operation,
	toClient []chan operation,
) {
	document := ""

	for range syncCmd {
		for i := 0; i < n; i++ {
			ack := make(chan struct{})
			turnCh[i] <- syncTurn{senderID: i, ack: ack}

			// Primim operatiile din buffer-ul clientului i una cate una
			for {
				op := <-fromClient[i]
				if op.name == "END_BUF" {
					break
				}
				document = applyOp(document, op)

				// Retransmitem operatia tuturor celorlalti clienti
				for j := 0; j < n; j++ {
					if j != i {
						toClient[j] <- op
					}
				}
			}
			<-ack
		}
		syncDone <- struct{}{}
	}
}

func main() {
	n, _, ops := readInput("input.txt")

	cmdIn := make([]chan operation, n)
	turnCh := make([]chan syncTurn, n)
	fromClient := make([]chan operation, n)
	toClient := make([]chan operation, n)

	cmdDone := make(chan struct{})
	syncCmd := make(chan struct{})
	syncDone := make(chan struct{})

	for i := 0; i < n; i++ {
		cmdIn[i] = make(chan operation)
		turnCh[i] = make(chan syncTurn)
		fromClient[i] = make(chan operation)
		toClient[i] = make(chan operation)

		go node(i, cmdIn[i], cmdDone, turnCh[i], fromClient[i], toClient[i])
	}

	go server(n, syncCmd, syncDone, turnCh, fromClient, toClient)

	for _, op := range ops {
		if op.name == "SYNC" {
			syncCmd <- struct{}{}
			<-syncDone
		} else {
			cmdIn[op.id] <- op
			<-cmdDone
		}
	}
}
