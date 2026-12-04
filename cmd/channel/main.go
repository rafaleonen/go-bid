package main

import (
	"fmt"
	"time"
)

const useBuffer = false

// Channels are a way to connect go routines. It works like a pipe
// Buffered Channels -> It works like a way of sync. That's store only one number and becomes full. The next number I'll be available when the store number is read.
// Unbuffered Channels ->  It works like a queue. That's store a defined number and shows FIFO (First In, First Out)

func runner(ch chan<- int, id int) {
	fmt.Printf("I'm a goroutine with id: %d e I have just initialized\n", id)
	time.Sleep(5 * time.Second)

	for {
		fmt.Printf("[RUNNER %d] is trying to send\n", id)
		ch <- id // (WRITE) It'll send id for the channel
		fmt.Printf("[RUNNER] has sended my id: %d\n", id)
	}
}

func main() {
	ch := make(chan int) // Create Buffered Channel

	if !useBuffer {
		ch = make(chan int, 10) // Create Unbuffered Channel
	}

	// Goroutines run:
	// Concurrent -> At the same time
	// Nondeterministic -> The order of execution cannot be determined
	go runner(ch, 1)
	go runner(ch, 2)
	go runner(ch, 3)
	go runner(ch, 4)
	go runner(ch, 5)

	for {
		num := <-ch // (READ) It'll read the channel
		fmt.Printf("[MAIN] I have received a new number: %d\n", num)
		time.Sleep(3 * time.Second)
	}
}
