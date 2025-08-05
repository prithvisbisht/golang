/*
Timers are for when you want to do something once in the future
Tickers are for when you want to do something repeatedly at regular intervals. 
*/

package main

import (
    "fmt"
    "time"
)

func main() {

	fmt.Println("Timers and Tickers in Go")
	// A Timer waits for a specified duration and then sends the current time on its channel.
    timer1 := time.NewTimer(2 * time.Second)

	// This will block for 2 seconds and then when timer1 channels hold data it will unblock
    <-timer1.C
    fmt.Println("Timer 1 fired")

    timer2 := time.NewTimer(time.Second)
    go func() {
        <-timer2.C
        fmt.Println("Timer 2 fired")
    }()

	// We can stop the timer before it fires
	fmt.Println("Waiting for Timer 2 to fire...")
    stop2 := timer2.Stop()
    if stop2 {
        fmt.Println("Timer 2 stopped")
    }
    time.Sleep(2 * time.Second)


	// A Ticker is similar to a Timer, but it ticks at regular intervals.
	fmt.Println("Using Ticker in Go")
	ticker := time.NewTicker(500 * time.Millisecond)
    done := make(chan bool)

	go func() {
        for {
            select {
            case <-done:
                return
            case t := <-ticker.C:
                fmt.Println("Tick at", t)
            }
        }
    }()
	time.Sleep(2000 * time.Millisecond)
    ticker.Stop()
    done <- true
    fmt.Println("Ticker stopped")
}