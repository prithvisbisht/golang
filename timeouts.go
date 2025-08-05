/*
Timeouts are important for programs that connect to external resources or that otherwise need to bound execution time.
*/
package main

import (
	"fmt"
	"time"
)

func main() {

	// We create a channel that will receive a string result after a 2 second delay.
	c1 := make(chan string, 1)
	go func() {
		time.Sleep(2 * time.Second)
		c1 <- "result 1"
	}()

	// we use a timeout with select to wait for the result from the channel.
	// If the result is received before the timeout, it will print the result. Otherwise, it will go to a timeout case.
	select {
	case res := <-c1:
		fmt.Println(res)
	case <-time.After(1 * time.Second):
		fmt.Println("timeout 1")
	}

	// We create another channel that will receive a string result after a 2 second delay.
	c2 := make(chan string, 1)
	go func() {
		time.Sleep(2 * time.Second)
		c2 <- "result 2"
	}()

	// But in this case we wait for 3 seconds before executing the timeout case.
	select {
	case res := <-c2:
		fmt.Println(res)
	case <-time.After(3 * time.Second):
		fmt.Println("timeout 2")
	}
}
