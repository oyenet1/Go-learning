package main

import "fmt"

// another const that can be declare ouside of the
const OUTSIDEConstats = "OutSide Constant"

func main() {
	const MYNAME string = "Bowofade"

	const age = 27

	println("My name and age are", MYNAME, age)
	fmt.Println(OUTSIDEConstats)
}
