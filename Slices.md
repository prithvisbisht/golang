## Go [Slices](slices.go)

Slices in Go are a flexible and efficient way to represent arrays, and they are often used in place of arrays because of their dynamic size and added features

* slice is a reference to a portion of an array.
* describes a portion of an array by specifying the starting index and the length of the portion
* size of the slice is resized they are not in fixed-size just like an array
* slice and an array are connected with each other, a slice is a reference to an underlying array

### Slice Declaration
 ```go
var my_slice[]int
var my_slice1[]int{}
array := [5]int{1, 2, 3, 4, 5}
slice := array[1:4]
 ```

 * We can add elements to slice using ```append(sliceReference, value)``` method.

A slice contains 3 elements
1. Pointer : used to point to the first elem of the array that is accessible to slice
2. Length : total elements present in slice
3. Capacity : max size upto which slice can expand
