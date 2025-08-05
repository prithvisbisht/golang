/*
Enums are a way to define a set of named constants that can be used to represent a specific set of values.
Enums are often used to represent a set of related values, such as the days of the week, months of the year, or the status of an order.
*/
package main

import "fmt"

// iota is an identifier that is used with constant and can simplify constant definitions that use auto-increment numbers. The iota keyword represents integer constant starting from zero.
const (
	c0 = iota // 0
	c1       // 1
	c2       // 2
)

// It resets to 0 whenever the word const appears in the source code and increments after each const specification
const (
	c3 = iota + 1 // 1
	c4       // 2
	c5       // 3
)


// Creating custom enums for weekdays

// Weekday - Custom type to hold value for weekday ranging from 1-7
type Weekday int

// Declare related constants for each weekday starting with index 1
const (
	Sunday    Weekday = iota + 1 // EnumIndex = 1
	Monday                       // EnumIndex = 2
	Tuesday                      // EnumIndex = 3
	Wednesday                    // EnumIndex = 4
	Thursday                     // EnumIndex = 5
	Friday                       // EnumIndex = 6
	Saturday                     // EnumIndex = 7
)

// String - Creating common behavior - give the type a String function
func (w Weekday) String() string {
	return [...]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}[w-1]
}

// EnumIndex - Creating common behavior - give the type a EnumIndex function
func (w Weekday) EnumIndex() int {
	return int(w)
}


func main()  {
	fmt.Println(c0, c1, c2) //Print : 0 1 2
	fmt.Println(c3, c4, c5) //Print : 1 2 3

	//Printing custom enum values
	var weekday = Sunday
	fmt.Println(weekday)             // Print : Sunday
	fmt.Println(weekday.String())    // Print : Sunday
	fmt.Println(weekday.EnumIndex()) // Print : 1

}