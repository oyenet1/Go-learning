package main

import "fmt"

// another const that can be declare ouside of the
const OUTSIDEConstats = "OutSide Constant"

func main() {
	const MYNAME string = "Bowofade"

	const age = 27

	println("My name and age are", MYNAME, age)
	fmt.Println(OUTSIDEConstats)

	// multiple way to define const

	const (
		NewJob string = "Software Engineer"
		NewAge int    = 28
	)

	fmt.Print(NewJob, "\n", NewAge, "\n")
	fmt.Printf("My new name is %v, and my new age is %v", MYNAME, NewAge)
}
