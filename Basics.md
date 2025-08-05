## Go [Basics](basics.go)

### Identifiers

### Keywords

Total 25 keywords in Golang:

case ,break ,chan ,const ,continue ,default ,defer ,else ,fallthrough ,for ,func ,go ,goto
,if ,import ,interface ,map ,package ,return range ,select ,struct ,switch ,type ,var

### Data Types

The type is divided into four categories which are as follows:

* Basic type:
    * Numbers :
        * Integers: int, int8, int16, int32, int64 , uint, uint8, uint16, uint32, uint64, rune, byte
        * Floating-point numbers: float32, float64. 3 Literal Styles decimal (3.15), exponential ( 12e18 or 3E10),
          mixed (13.16e12)
        * Complex numbers: complex64, complex128
    * Strings
    * Booleans
* Aggregate type: Array and structs come under this category.
* Reference type: Pointers, slices, maps, functions, and channels come under this category.
* Interface type

### Variables

Declaring a Variable
1. Using var keyword: In Go language, variables are created using var keyword of a particular type.
```go
var b, c int = 1, 2
var myvariable1 = 20  //type is inferred as int
var myvariable2 int  //value is inferred as default value of int i.e 0
```
2. Using short variable declaration: In Go language, variables can be declared using the short variable declaration syntax.
```go
myvar1 := 39 
myvar1, myvar2, myvar3 := 800, "Geeks", 47.56 // type is inferred as int and string and float
```

### Constants
Constants are declared using the `const` keyword. Constants are immutable and cannot be changed after declaration.

```
const s string = "GeeksForGeeks"
const trueConst = true
// To define multiple constants
const (
    GFG     = "GeeksforGeeks"
    Correct = true
    Pi      = 3.14
)
```
