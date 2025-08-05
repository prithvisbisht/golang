/*A panic typically means something went unexpectedly wrong. 
Mostly we use it to fail fast on errors that shouldn’t occur during normal operation, or that we aren’t prepared to handle gracefully.
Sometimes panic occurs at runtime when some specific situation arises like out-of-bounds array accesses,
*/

package main

import ("fmt")


func customPanic(lang *string){
	if lang == nil {
        panic("Error: Language cannot be nil")
    }
}
// recover is used to handle panic situation to extract msgs/results from panic.
// recover function to handle panic
func handlePanic() {

  // detect if panic occurs or not
  a := recover()

  if a != nil {
    fmt.Println("RECOVER", a)
  }
}
func main() {

    // Creating an array of string type Using var keyword
    var myarr [3]string

	// Defer Statement: It executes even after panic.
	defer fmt.Println("Defer statement in the main function")
	
	defer handlePanic()
    // Elements are assigned using an index
    myarr[0] = "GFG"
    myarr[1] = "GeeksforGeeks"
    myarr[2] = "Geek"

    // Accessing the elements of the array Using index value
    fmt.Println("Elements of Array:")
    fmt.Println("Element 1: ", myarr[0])

    // Program panics because we are accessing elements from out of index.
    // fmt.Println("Element 2: ", myarr[5])

	//Create your own panic
customPanic(nil)
    
	fmt.Println("After panic NOt accessible")
	
}