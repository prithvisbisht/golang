/*
The worker pool pattern is a concurrency design pattern that manages a limited number of workers to execute multiple tasks in parallel, efficiently using system resources and optimizing throughput.
It involves creating a pool of worker goroutines that pick up tasks from a queue (usually a channel in Go) and process them concurrently.
Key Components:
1. Jobs Queue: A channel that holds the tasks to be processed.
2. Workers Goroutines: A fixed number of goroutines that listen for tasks on the jobs channel and execute them.
3. Result Collection: A channel to collect results from the workers after they complete their tasks.
4. Dispatcher: The main function that distributes tasks to the workers and collects results.
5. Synchronization: Proper synchronization is needed to ensure that all tasks are completed before the program exits, typically by closing the jobs channel and waiting for results.
*/
package main

import (
	"fmt"
	"time"
)

// worker function that processes jobs from the jobs channel
func worker(id int, jobs <-chan int, results chan<- int) {
	for j := range jobs {
		fmt.Println("worker", id, "started  job", j)
		time.Sleep(time.Second)
		fmt.Println("worker", id, "finished job", j)
		results <- j * 2
	}
}

func main() {

	//  Setting up a worker pool with 3 workers and 5 jobs
	fmt.Println("Starting worker pool...")
	const numJobs = 5
	const numWorkers = 3

	// Jobs queue channel which will hold the jobs to be processed
	jobs := make(chan int, numJobs)

	// Results channel which will hold the results from the workers
	results := make(chan int, numJobs)

	// We iterate over the number of workers and start each worker as a goroutine
	for w := 1; w <= numWorkers; w++ {
		go worker(w, jobs, results)
	}

	// We send jobs to the jobs channel
	fmt.Println("Sending jobs to workers...")
	for j := 1; j <= numJobs; j++ {
		jobs <- j
	}
	close(jobs)

	// We close the results channel after all jobs are sent
	fmt.Println("All jobs sent, waiting for results...")
	for a := 1; a <= numJobs; a++ {
		res := <-results
		fmt.Println("Result for job ",res/2 ," is ",res)
	}
}
