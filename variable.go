package main

import (
	"fmt"
)

func main() {
	var firstName string = "Bowofade"
	var lastName = "Oyerinde"

	// using := can only be declare inside a function
	age := 29
	amITall := true

	fmt.Println("Age:", age)
	fmt.Println("My first name is", firstName)
	fmt.Println("My last name is", lastName)
	fmt.Printf("My name is %s %s, and I am %d years old\nAm I tall? %t\n", firstName, lastName, age+3, amITall)

	// multiple variables can be declare once as well

	var a, b, c int = 1, 2, 3
	fmt.Println("Mutiple variables declarartions in one line,", a, b, c)

}
