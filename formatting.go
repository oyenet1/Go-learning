package main

import "fmt"

// another const that can be declare ouside of the
const OUTSIDEConstats = "OutSide Constant"

func main() {
	var i = 15
	var txt = "Hello World!"

	fmt.Printf("%v\n", i)
	fmt.Printf("%#v\n", i)
	fmt.Printf("%v%%\n", i)
	fmt.Printf("%T\n", i)

	fmt.Printf("%v\n", txt)
	fmt.Printf("%#v\n", txt)
	fmt.Printf("%T\n", txt)

	// number formatting

	fmt.Printf("binary: %b\n", i)
	fmt.Printf("decimal: %d\n", i)
	fmt.Printf("decimal with sign: %+d\n", i)
	fmt.Printf("octal: %o\n", i)
	fmt.Printf("octal with prefix: %O\n", i)
	fmt.Printf("hex lowercase: %x\n", i)
	fmt.Printf("hex uppercase: %X\n", i)
	fmt.Printf("hex with prefix: %#x\n", i)
	fmt.Printf("decimal width 4: %4d\n", i)
	fmt.Printf("decimal left-aligned: %-4d\n", i)
	fmt.Printf("decimal zero-padded: %04d\n", i)

	// text formatting
	fmt.Printf("%s\n", txt)
	fmt.Printf("%q\n", txt)
	fmt.Printf("%8s\n", txt)
	fmt.Printf("%-8s\n", txt)
	fmt.Printf("%x\n", txt)
	fmt.Printf("% x\n", txt)
}
