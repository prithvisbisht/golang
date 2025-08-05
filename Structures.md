## Go Structures

* Struct in golang is a user defined type that allows to group items.
* It can be termed as a lightweight class that does not support inheritance but supports composition
* _type_ keyword is used to introduce a new type
* Structures in Go can also have methods associated with them.
* Go structures are mutable by default, but you can create immutable structures by using pointers or methods that return a new instance of the structure.


Example.
```go
type Address struct {
    name, street, city, state string
    Pincode int
}
var a = Address{"Test", "Test", "Test", "Test", 252636}
fmt.Println("city Name: ", a.city)

```

### Pointers
* We can use pointers to access fields of structures
* We can use 2 syntax to access fields from pointers
    * (*pointer).fieldName
    * pointer.fieldName

### Attaching methods to struct

We can attach methods to any struct in golang using below syntax in method defination
```go
func (structObj StructName) updateNameValue(p1 int, p2 string) returnValue string {}
```

We can use above association to create getters and setters for any golang struct

### Nested Structures in Golang

In Golang we can use one struct type inside another struct and we can also access struct in nested way. An anonymous structure in Go is defined without a name and is useful for creating a one-time, temporary structure

### Anonymoues Struct
In go we can have anonymous structure in multiple ways
* anonymous struct inside a struct
* independent anonymous struct 

### Anonymous Fields
* We can also have anonymous fields without explicit names or types.
* Anonymous fields in Go allow you to define fields without explicit names, only specifying their types. 
* This is beneficial when fields naturally follow type names.
* important points for anonymous fields
    * uniqueness - we cannot use 2 fields for the same type in a struct
    * we can mix anonymous and named fields.




