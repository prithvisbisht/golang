/*
The primary mechanism for managing state in Go is communication over channels.
Here we’ll look at using the sync/atomic package for atomic counters accessed by multiple goroutines.
*/

package main
import (
    "fmt"
    "sync"
    "sync/atomic"
)
func main() {

	// We’ll use an atomic integer type to represent our (always-positive) counter.
	var ops atomic.Uint64

	// A WaitGroup will help us wait for all goroutines to finish their work.
	var wg sync.WaitGroup

	// We’ll start 50 goroutines that each increment the counter exactly 1000 times.
	for range 50 {
		
		wg.Add(1)

		go func() {
			for range 1000 {
				ops.Add(1) // Increment the atomic counter
			}
			wg.Done()
		}()
	}

	wg.Wait()
	
	// Here no goroutines are writing to ‘ops’, but using Load it’s safe to atomically read a value even while other goroutines are (atomically) updating it
	fmt.Println("Final ops:", ops.Load())
}