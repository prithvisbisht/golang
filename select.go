/*
the select statement allows you to wait on multiple channel operations, such as sending or receiving values.
Select statement variation
1. Basic Blocking behavior: The select statement blocks until one of its cases can proceed.
2. Handle multiple cases: You can have multiple cases in a select statement, and it will choose one of them to execute.
3. Default case: If no other case is ready, the default case will be executed if it exists.
4. Infinite blocking: If no case is ready and there is no default case, the select statement will block indefinitely.
*/

package main

import (
    "fmt"
    "time"
)

func portal1(channel1 chan string) {
    time.Sleep(1 * time.Second)
    channel1 <- "Welcome to channel 1"
}
func portal2(channel2 chan string) {
    time.Sleep(2 * time.Second)
    channel2 <- "Welcome to channel 2"
}

func main() {

	// We are creating 4 channels to receive messages from 4 different goroutines
    channel1 := make(chan string)
    channel2 := make(chan string)
	channel3 := make(chan string)
	channel4 := make(chan string)

	//These are anonymous goroutines that will send messages to the channels after a certain delay
    go func() {
        time.Sleep(4 * time.Second)
        channel1 <- "one"
    }()

    go func() {
        time.Sleep(3 * time.Second)
        channel2 <- "two"
    }()

	go func() {
        time.Sleep(2 * time.Second)
        channel2 <- "three"
    }()
	
	go func() {
        time.Sleep(1 * time.Second)
        channel2 <- "four"
    }()

	// Using select to wait for messages from either channel
	// We use select statement to check whichever channels has received a message and we print that message.
	// This is also example of basic blocking behavior of select statement.
	select {
        case msg1 := <-channel1:
            fmt.Println("received", msg1)
        case msg2 := <-channel2:
            fmt.Println("received", msg2)
		case msg3 := <-channel3:
            fmt.Println("received", msg3)
		case msg4 := <-channel4:
            fmt.Println("received", msg4)
    }

	// Using select statement to wait for messages from two different channels
	fmt.Println("\nUsing select statement to wait for messages from two different channels")
	R1 := make(chan string)
    R2 := make(chan string)
    // calling function 1 and function 2 in goroutine
    go portal1(R1)
    go portal2(R2)
	select {
    // case 1 for portal 1
    case op1 := <-R1:
        fmt.Println(op1)
    // case 2 for portal 2
    case op2 := <-R2:
        fmt.Println(op2)
    }

	// Using select statement with default case for Non-blocking channel operations
	fmt.Println("\nUsing select statement with default case for Non-blocking channel operations")
	messages := make(chan string)
    signals := make(chan bool)

	// This select statement will not block, it will check if there is a message in the messages channel
	// If there is a message, it will print it, otherwise it will print "no message received"
    select {
    case msg := <-messages:
        fmt.Println("received message", msg)
    default:
        fmt.Println("no message received")
    }

	// This select statement will not block, it will check if msessages channel is ready to send a message
	// If it is ready, it will send the message, otherwise it will print "no message sent"
    msg := "hi"
    select {
		case messages <- msg:
			fmt.Println("sent message", msg)
		default:
        fmt.Println("no message sent")
    }

	// This select statement will not block, it will check if there is a signal in the signals channel
	// If there is a signal, it will print it, otherwise it will print "no activity"
    select {
		case msg := <-messages:
			fmt.Println("received message", msg)
		case sig := <-signals:
			fmt.Println("received signal", sig)
		default:
        fmt.Println("no activity")
    }
}