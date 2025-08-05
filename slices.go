// Slices :
// Typed only elements, dynamic size, reference type.
// Uninitialized slices are nil and length is 0.
// Slices supports more operations than arrays.
package main

import (
	"fmt"
	"slices"
	"sort"
)

func main() {

	// Slices are reference types, so they are initialized to nil.
	fmt.Println("\nSlices are reference types, so they are initialized to nil and have length 0.")
    var s []string
    fmt.Println("uninit:", s, s == nil, len(s) == 0)

	// Slices can be created with make, which allocates a zeroed array and returns a slice that refers to it.
    s = make([]string, 3)
    fmt.Println("emp:", s, "len:", len(s), "cap:", cap(s))

	// Slices can be initialized with values after creation.
	fmt.Println("\nInitializing slice with values after creation.")
    s[0] = "a"
    s[1] = "b"
    s[2] = "c"
    fmt.Println("set:", s)
    fmt.Println("get:", s[2])
    fmt.Println("len:", len(s))

	// Slices can be appended to, which may increase their capacity.
	fmt.Println("\nAppending to slices, which may increase their capacity.")
    s = append(s, "d")
    s = append(s, "e", "f")
    fmt.Println("apd:", s)

    // Elements of the slices
    fmt.Println("\nPointer of slice", &s)
    fmt.Println("Length of slice", len(s))
    fmt.Println("Capacity of slice", cap(s))


	// Slices can be copied, which creates a new slice with the same elements.
	fmt.Println("\nCopying slices, which creates a new slice with the same elements.")
    c := make([]string, len(s))
    copy(c, s)
    fmt.Println("cpy:", c)

    l := s[2:5]
    fmt.Println("sl1:", l)

    l = s[:5]
    fmt.Println("sl2:", l)

    l = s[2:]
    fmt.Println("sl3:", l)

    t := []string{"g", "h", "i"}
    fmt.Println("dcl:", t)

    t2 := []string{"g", "h", "i"}
    if slices.Equal(t, t2) {
        fmt.Println("t == t2")
    }

    // Creating a 2D slice (slice of slices).
    fmt.Println("\nCreating a 2D slice (slice of slices).")
    twoD := make([][]int, 3)
    for i := 0; i < 3; i++ {
        innerLen := i + 1
        twoD[i] = make([]int, innerLen)
        for j := 0; j < innerLen; j++ {
            twoD[i][j] = i + j
        }
    }
    fmt.Println("2d: ", twoD)

    //Iterating over a slice.
    fmt.Println("\nIterating over a slice using range.")
    for index, value := range s {
        fmt.Printf("s[%d] = %s\n", index, value)
    }

    fmt.Println("\nIterating over a slice using for loop.")
    for i := 0; i < len(s); i++ {
        fmt.Printf("s[%d] = %s\n", i, s[i])
    }

    // Slices can be compared using the slices package.
    fmt.Println("\nComparing slices using the slices package.")
    if slices.Equal(s, c) {
        fmt.Println("s and c are equal")
    } else {
        fmt.Println("s and c are not equal")
    }
    
    // Slices can be sorted using the slices package.
    fmt.Println("\nSorting slices using the slices package.")
    slices.Sort(s)
    fmt.Println("sorted s:", s)

    // Slices can be reversed using the slices package.
    fmt.Println("\nReversing slices using the slices package.")
    slices.Reverse(s)
    fmt.Println("reversed s:", s)

    // Slices can be deleted using the slices package.
    fmt.Println("\nDeleting elements from slices using the slices package.")
    s = slices.Delete(s, 1, 3) // Deletes elements at index 1 to 3 (exclusive)
    fmt.Println("deleted s:", s)
    fmt.Println("Length after deletion:", len(s))

    // Slices can be checked for containment using the slices package.
    fmt.Println("\nChecking for containment in slices using the slices package.")
    if slices.Contains(s, "a") {
        fmt.Println("s contains 'a'")
    } else {
        fmt.Println("s does not contain 'a'")
    }

    // Sorting slice using sort package.
    fmt.Println("\nSorting slice using sort package.")
    sortSlice := []int{5, 3, 4, 1, 2}
    fmt.Println("Before sorting:", sortSlice)
    sort.Ints(sortSlice)
    fmt.Println("After sorting:", sortSlice)
}
