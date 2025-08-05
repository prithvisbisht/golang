/*
a channel is a medium through which a goroutine communicates with another goroutine and this communication is lock-free.
By default channel is bidirectional, means the goroutines can send or receive data through the same channel

TO create a channel :
-> var Channel_name chan Type
-> channel_name:= make(chan Type)

Channels work with 2 principles operations: int/float/bool/strings are safe to use with channels.
1. Send - Sending data to the channel | myChannel <- value
2. Receive - Receiving data from the channel | value := <-myChannel

Blocking Send and Receive: In the channel when the data sent to a channel the control is blocked in that send statement until other goroutine reads from that channel. Similarly, when a channel receives data from the goroutine the read statement block until another goroutine statement.
Zero Value Channel: The zero value of the channel is nil.
For loop in Channel: A for loop can iterate over the sequential values sent on the channel until it closed. Syntax:
Length of the Channel: In channel, you can find the length of the channel using len() function. Here, the length indicates the number of value queued in the channel buffer.
*/

package main

import "fmt"

func myfunc(ch chan int) {
	// This function receives value from the channel[line 42] and adds 234 to it
	fmt.Println(234 + <-ch) // Receiving data from the channel
	ch <- 234               //Sending data back to the channel
}

func main() {

	// Creating a channel Using var keyword
	var mychannel chan int
	fmt.Println("Value of the channel: ", mychannel)
	fmt.Printf("Type of the channel: %T ", mychannel)

	// Creating a channel using make() function
	mychannel1 := make(chan int)
	fmt.Println("\nValue of the channel1: ", mychannel1)
	fmt.Printf("Type of the channel1: %T ", mychannel1)

	fmt.Println("\nstart data sharing method")
	// Creating a channel
	ch := make(chan int) // default value of int channel is 0

	go myfunc(ch)
	ch <- 23 //Sending value 23 to the goroutine myfunc using channel ch

	// If i comment out line 22 below line will throw error as myFunc didnt send any data to the channel ch to access it.
	fmt.Println("value of channel after sending data: ", <-ch) // This line will block the main goroutine until the data is received in myfunc
	fmt.Println("End data sharing")

	close(ch) // Closing the channel to prevent further sends
	// Creating a buffering channel Using make() function that can hold upto 5 values
	mychnl := make(chan string, 5)
	mychnl <- "GFG"
	mychnl <- "gfg"
	mychnl <- "Geeks"
	mychnl <- "GeeksforGeeks"

	//Using for loop to iterate over the channel
	fmt.Println("Iterating over the channel:")
	for i := 0; i < 3; i++ {
		fmt.Println(<-mychnl) // Receiving data from the channel
	}

	// Finding the capacity of the channel
	// Using cap() function
	fmt.Println("Capacity of the channel is: ", cap(mychnl))
	// Finding the length of the channel
	fmt.Println("Length of the channel is: ", len(mychnl))

	// If channel is open, it will return the value and true
	res, ok := <-mychnl
	if ok == false {
		fmt.Println("Channel Close ", ok)
	}
	fmt.Println("Channel Open ", res, ok)
}
