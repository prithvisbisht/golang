package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

/*
A Go string is a read-only slice of bytes. In other languages, strings are made of “characters”.
In Go, the concept of a character is called a rune - it’s an integer that represents a Unicode code point

*/
func main()  {
    const s = "Hello, World!"
	fmt.Println("Basic defined String:", s)
	fmt.Println("Length of string:", len(s))

	fmt.Println("String to byte slice conversion:")
	for i := 0; i < len(s); i++ {
        fmt.Printf("%c - %x | ", s[i], s[i])
    }

	// geting the rune count in a string
	// Note: This is different from the byte count, as some characters may take more than one byte
	fmt.Println("\nRune count:", utf8.RuneCountInString(s))

	//Iterating over a string
	fmt.Println("\nIterating over a string:")
	for idx, runeValue := range s {
        fmt.Printf("%#U starts at %d\n", runeValue, idx)
    }

	// String Trimming
	fmt.Println("\nString Trimming:")
	str := "@@ABCDEF, GHIJK!!"
	fmt.Println("Original String:", str)
	fmt.Println("Trimmed Character from String:", strings.Trim(str, "@!"))
	fmt.Println("Trim Left from String:", strings.TrimLeft(str, "@!"))
	fmt.Println("Trim Right from String:", strings.TrimRight(str, "@!"))
	fmt.Println("Trim Prefix from String:", strings.TrimPrefix(str, "@@"))
	fmt.Println("Trim Suffix from String:", strings.TrimSuffix(str, "!!"))
	fmt.Println("Trim Space from String:", strings.TrimSpace(str))


	// String Splitting
	fmt.Println("\nString Splitting:")
	splitStr := "one,two,three,four"
	fmt.Println("Original String:", splitStr)
	fmt.Println("Split by comma:", strings.Split(splitStr, ","))
	fmt.Println("Split by space:", strings.Split(splitStr, " "))
	fmt.Println("Split by empty string:", strings.Split(splitStr, ""))

	// String Joining
	fmt.Println("\nString Joining:")
	words := []string{"Hello", "World", "from", "Go"}
	fmt.Println("Words:", words)
	fmt.Println("Joined with space:", strings.Join(words, " "))
	fmt.Println("Joined with comma:", strings.Join(words, ", "))

	// String Replacement
	fmt.Println("\nString Replacement:")
	original := "Hello, World!"
	replaced := strings.ReplaceAll(original, "World", "Go")
	fmt.Println("Original String:", original)
	fmt.Println("Replaced String:", replaced)

	// String Contains
	fmt.Println("\nString Contains:")
	fmt.Println("Does 'Hello, World!' contain 'World'? :", strings.Contains(original, "World"))
	fmt.Println("Does 'Hello, World!' contain 'Go'? :", strings.Contains(original, "Go"))
	
	// String Prefix and Suffix
	fmt.Println("\nString Prefix and Suffix:")
	fmt.Println("Does 'Hello, World!' start with 'Hello'? :", strings.HasPrefix(original, "Hello"))
	fmt.Println("Does 'Hello, World!' end with 'World!'? :", strings.HasSuffix(original, "World!"))

	// String To Upper and Lower Case
	fmt.Println("\nString To Upper and Lower Case:")
	fmt.Println("Original String:", original)
	fmt.Println("To Upper Case:", strings.ToUpper(original))
	fmt.Println("To Lower Case:", strings.ToLower(original))
	
	// String Comparison
	fmt.Println("\nString Comparison:")
	str1 := "Hello"
	str2 := "hello"
	fmt.Println("Are 'Hello' and 'hello' equal? :", str1 == str2)
	fmt.Println("Are 'Hello' and 'hello' equal (case insensitive)? :", strings.EqualFold(str1, str2))
	fmt.Println("Comparing 'Hello' and 'hello':", strings.Compare(str1, str2))


}