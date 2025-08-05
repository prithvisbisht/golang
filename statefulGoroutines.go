/*
Another option is to use the built-in synchronization features of goroutines and channels to achieve the same result. This channel-based approach aligns with Go’s ideas of sharing memory by communicating and having each piece of data owned by exactly 1 goroutine.
*/

package main

import (
    "fmt"
    "math/rand"
    "sync/atomic"
    "time"
)

// In this example our state will be owned by a single goroutine. 
// This will guarantee that the data is never corrupted with concurrent access. In order to read or write that state, other goroutines will send messages to the owning goroutine and receive corresponding replies. 
// These readOp and writeOp structs encapsulate those requests and a way for the owning goroutine to respond.


// We use channels to communicate between goroutines.
type readOp struct {
    key  int
    resp chan int
}

// The writeOp struct is used to send write requests to the goroutine managing the state.
type writeOp struct {
    key  int
    val  int
    resp chan bool
}

func main() {

	// We will use atomic counters to track the number of read and write operations.
	fmt.Println("Using channels to manage state in Go")
    var readOps uint64
    var writeOps uint64

	// Create channels for read and write operations.
    reads := make(chan readOp)
    writes := make(chan writeOp)

	// The goroutine below will own the state and handle read and write requests.
	// It will run indefinitely, processing requests from the reads and writes channels.
    go func() {
		// The state is a map that will hold key-value pairs.
		// The map is protected by the fact that only this goroutine will access it.
        var state = make(map[int]int)
        for {
            select {
				case read := <-reads:
					read.resp <- state[read.key]
				case write := <-writes:
					state[write.key] = write.val
					write.resp <- true
            }
        }
    }()

	// Start 100 goroutines that will continuously read from the state.
    for range 100 {
        go func() {
            for {
                read := readOp{key:  rand.Intn(5),resp: make(chan int)}
                reads <- read
                <-read.resp
                atomic.AddUint64(&readOps, 1)
                time.Sleep(time.Millisecond)
            }
        }()
    }

	// Start 10 goroutines that will continuously write to the state.
    for range 10 {
        go func() {
            for {
                write := writeOp{
                    key:  rand.Intn(5),
                    val:  rand.Intn(100),
                    resp: make(chan bool)}
                writes <- write
                <-write.resp
                atomic.AddUint64(&writeOps, 1)
                time.Sleep(time.Millisecond)
            }
        }()
    }

    time.Sleep(time.Second)

    readOpsFinal := atomic.LoadUint64(&readOps)
    fmt.Println("readOps:", readOpsFinal)
    writeOpsFinal := atomic.LoadUint64(&writeOps)
    fmt.Println("writeOps:", writeOpsFinal)
}