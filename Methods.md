## Go [Methods](methods.go)

### Function Declaration
 ```go
 ```

 ```go
 func function_name(Parameter-list)(Return_type) {
    // function body...
}

func multiply(a, b int) int {
    return a * b
}

result := multiply(5, 10)
 ```

Go Supports both call by Value and call by Reference.

### Variadic Methods

### Anonymous Methods

### Main and init Methods

* Main Function:
    * The main() function is a special type of function and it is the entry point of the executable programs. 
    * It does not take any argument nor return anything. 
    * Go automatically call main() function.
    * every executable program must contain single main package and main() function.

* Init Function:
    * just like the main function, does not take any argument nor return anything.
    * present in every package and this function is called when the package is initialized.
    * are allowed to create multiple init() function, executed in the order they are created


### Blank Identifier
Real Use of Blank Identifier comes when a function returns multiple values, but we need only a few values and want to discard some values.
* you can use multiple Blank Identifiers in the same program. 
* you can use any value of any type with the Blank Identifier.
