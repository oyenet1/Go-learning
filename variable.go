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
	fName, age := "Bowofade", 45

	fmt.Println("Multiple variables declarartions in one line,", a, b, c)
	fmt.Printf("My name is %s and my age is %d\n", fName, age)

	// another way to name multiple variables is

	var (
		newAge  int    = 34
		newName string = "Bowofade"
	)

	fmt.Printf("My new name is %s and my age is %d\n", newName, newAge)

}
