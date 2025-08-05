/*
For more complex state we can use a mutex to safely access data across multiple goroutines.
*/

package main

import (
    "fmt"
    "sync"
)

// Container holds a map of counters; since we want to update it concurrently from multiple goroutines, 
// we add a Mutex to synchronize access. Note that mutexes must not be copied, so if this struct is passed around, it should be done by pointer

type Container struct {
    mu       sync.Mutex
    counters map[string]int
}

func (c *Container) inc(name string) {
	
	// this acquires the lock before incrementing the counter
    c.mu.Lock()
    
	// it's important to defer the unlock to ensure it gets released even if a panic occurs
	defer c.mu.Unlock()
    
	// increment the counter for the given name
	c.counters[name]++
}

func main() {
	fmt.Println("Using Mutex to protect shared state in Go")
    c := Container{
        counters: map[string]int{"a": 0, "b": 0},
    }

    var wg sync.WaitGroup

	// doIncrement is a function that increments the counter for a given name n times
    doIncrement := func(name string, n int) {
        for range n {
            c.inc(name)
        }
        wg.Done()
    }

	// We will start three goroutines that increment the counters for "a" and "b"
    wg.Add(3)
    go doIncrement("a", 10000)
    go doIncrement("a", 10000)
    go doIncrement("b", 10000)

	// Wait for all goroutines to finish
    wg.Wait()
    fmt.Println(c.counters)
}