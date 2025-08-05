package main

import (
	"fmt"
	"math"
)
/*
Interfaces are named collections of method signatures.
A type implements an interface by implementing its methods.
An interface is satisfied implicitly, so there is no need to declare that a type implements an interface.
*/

//Create a new interface called geometry
type geometry interface {
    area() float64
    perim() float64
}

// Create a new structs rect and circle that implement the geometry interface
// Both structs have methods area() and perim() that satisfy the geometry interface
type rect struct {
    width, height float64
}

type circle struct {
    radius float64
}

// Implement the methods of the geometry interface for rect and circle
func (r rect) area() float64 {
    return r.width * r.height
}
func (r rect) perim() float64 {
    return 2*r.width + 2*r.height
}

func (c circle) area() float64 {
    return math.Pi * c.radius * c.radius
}
func (c circle) perim() float64 {
    return 2 * math.Pi * c.radius
}

// A function that takes a geometry interface as an argument
// It can accept any type that implements the geometry interface
func measure(g geometry) {
    fmt.Println(g)
    fmt.Println(g.area())
    fmt.Println(g.perim())
}

func main()  {

	r := rect{width: 3, height: 4}
	c := circle{radius: 5}

	fmt.Println("Rectangle:")
	measure(r) // Passing a rect to measure

	fmt.Println("\nCircle:")
	measure(c) // Passing a circle to measure

}