/*
To wait for multiple goroutines to finish, we can use a wait group.
*/

package main

import (
    "fmt"
    "sync"
    "time"
)

func workerMethod(id int) {
    fmt.Printf("Worker %d starting\n", id)

    time.Sleep(time.Second)
    fmt.Printf("Worker %d done\n", id)
}

func main() {

	// Using a WaitGroup to wait for multiple goroutines to finish
	fmt.Println("Using WaitGroup in Go")
	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		// Add to the WaitGroup counter
		// Each goroutine will call Done when it finishes
		wg.Add(1)

		// Start a new goroutine
		// The goroutine will call workerMethod with the current index
		// We use an anonymous function to capture the loop variable
		// This is important to avoid the loop variable being shared across goroutines
		// If we don't use an anonymous function, all goroutines will see the last value of i
		go func(i int) {
			defer wg.Done()
			workerMethod(i)
		}(i)
	}

	// Wait for all goroutines to finish
	fmt.Println("Waiting for all workers to finish...")
	// This will block until all goroutines have called Done
    wg.Wait()
}