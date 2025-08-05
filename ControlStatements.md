## Go [Control Statements and Loops](conditions.go)


### If Else

```go
if v1 == 100 {
       fmt.Printf("Value of v1 is 100\n")
   } else if v1 == 200 {
      fmt.Printf("Value of a is 20\n")
   } else if v1 == 300 {
      fmt.Printf("Value of a is 300\n")
   } else {
      fmt.Printf("None of the values is matching\n")
   }
```

### Switch Case

There are two main types of switch statements in Go:

* **Expression Switch**: evaluates an expression and branches to a case based on the value of that expression. If no expression is provided, switch defaults to true
* **Type Switch** : is used to branch on the type of an interface value, rather than its value. This is particularly useful when dealing with variables of unknown types.

### For loop
Go language contains only a single loop that is for-loop. 
```go
for initialization; condition; post{
       // statements....
}
```