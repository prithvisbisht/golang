package main


// Defining a structure in Go
type Address struct {
    name, street, city, state string
    pincode int
}

// This is how to define a method associated with the Address struct.
func (a Address) printAddress() {
	println("Address Details:")
	println("Name:", a.name)
	println("Street:", a.street)
	println("City:", a.city)
	println("State:", a.state)
	println("Pincode:", a.pincode)
}

func (a *Address) updateNameReference() {
	a.name = "Updated Name" // This will change the original struct as it is passed by reference
}

func (a Address) updateNameValue() {
	a.name = "Updated Name" // This will not change the original struct as it is passed by value
}

// Nested Structures are not directly supported in Go, but you can use a struct as a field within another struct.
type Student struct {
    name   string
    branch string
    year   int
}

// Creating nested structure
type Teacher struct {
    name    string
    subject string
    exp     int
    student Student
}

// Anonymous structures are not directly supported in Go, but you can create a struct without a name and use it as a field within another struct.
type Subject struct {
    sub struct {    // Anonymous inner structure for personal details
        name string
        code int
    }
    GPA int  // Standard field
}

// Anonymous Fields in Structures
	type Department struct {
    int     // Department ID (anonymous field)
    string  // Name (anonymous field)
    float64 // Budget (anonymous field)
}

func main() {

	// Creating an instance of Address
	homeAddress := Address{
		name:    "John Doe",
		street:  "123 Elm St",
		city:    "Springfield",
		state:   "IL",
		pincode: 62704,
	}

	// Creating another instance of Address without using struct field names
	// This is not recommended as it can lead to confusion if the order of fields changes
	// but is shown here for demonstration purposes.
	// Note: This will only work if the fields are in the same order as defined in the struct.
	officeAddress := Address{"Jane Smith", "456 Oak St", "Springfield", "IL", 62704}

	// Accessing fields of the structure
	println("Home Address:", homeAddress.name, homeAddress.street, homeAddress.city, homeAddress.state, homeAddress.pincode)
	println("Office Address:", officeAddress.name, officeAddress.street, officeAddress.city, officeAddress.state, officeAddress.pincode)
	
	//Using pointer to access structure. We can use both *pointer.field and pointer.field syntax to access fields of a structure.
	homeAddressPointer := &homeAddress
	println("Home Address via Pointer:", (*homeAddressPointer).name, (*homeAddressPointer).street, homeAddressPointer.city, homeAddressPointer.state, homeAddressPointer.pincode)

	// Calling the method associated with the Address struct
	officeAddress.printAddress()

	println("After update by Value:")
	officeAddress.updateNameValue()
	officeAddress.printAddress()

	println("After update by Reference:")
	officeAddress.updateNameReference() // This will change the original struct
	officeAddress.printAddress()

	// Creating an instance of Teacher with nested Student structure
	teacher := Teacher{
		name:    "Mr. Smith",
		subject: "Mathematics",
		exp:     10,
		student: Student{"Alice","Computer Science",3},
	}
	println("Teacher Name:", teacher.name)
	println("Student Name:", teacher.student.name)


	println("Anonymous Structure Example:")
	// Creating an instance of Subject with an anonymous inner structure
	subject := Subject{
		struct {
			name string
			code int
		}{name: "Physics", code: 101},
		4,
	}
	println("Subject Name:", subject.sub.name)
	println("Subject Code:", subject.sub.code)
	println("Subject GPA:", subject.GPA)

	println("Anonymous Fields in Structures Example:")
	department := Department{101, "Engineering", 500000.00}
	println("Department ID:", department.int)
	println("Department Name:", department.string)
	println("Department Budget:", department.float64)

}