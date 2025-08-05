package main

import (
	"errors"
	"fmt"
)

// returning error from a function
func f(arg int) (int, error) {
	if arg == 42 {
		return -1, errors.New("can't work with 42")
	}
	return arg + 3, nil
}

// defining errors with custom messages
// using fmt.Errorf to wrap errors with additional context
var ErrOutOfTea = fmt.Errorf("no more tea available") // to create new error
var ErrPower = fmt.Errorf("can't boil water")

// returning custom errors msgs from a function
func makeTea(arg int) error {
	if arg == 2 {
		return ErrOutOfTea
	} else if arg == 4 {

		return fmt.Errorf("making tea: %w", ErrPower)
	}
	return nil
}


// defining a custom error type
type argError struct {
    arg     int
    message string
}

// attaching the Error method to the argError type
func (e *argError) Error() string {
    return fmt.Sprintf("%d - %s", e.arg, e.message)
}

// check function that returns an error of type argError
func check(arg int) (int, error) {
    if arg == 42 {
        return -1, &argError{arg, "can't work with it"}
    }
    return arg + 3, nil
}
func main() {

	for _, i := range []int{7, 42} {
		if result, err := f(i); err != nil {
			fmt.Println("f failed:", err)
		} else {
			fmt.Println("f worked:", result)
		}
	}

	for i := range 5 {
		if err := makeTea(i); err != nil {

			if errors.Is(err, ErrOutOfTea) { // to check if the error is of type ErrOutOfTea
				fmt.Println("We should buy new tea!")
			} else if errors.Is(err, ErrPower) {
				fmt.Println("Now it is dark.")
			} else {
				fmt.Printf("unknown error: %s\n", err)
			}
			continue
		}

		fmt.Println("Tea is ready!")
	}

	// Testing the custom error type argError
	 _, err := check(42)
    var ae *argError
    if errors.As(err, &ae) { // to check if the error is of type argError
		fmt.Println("argError found:")
        fmt.Println(ae.arg)
        fmt.Println(ae.message)
		fmt.Print(ae.Error())
    } else {
        fmt.Println("err doesn't match argError")
    }
}