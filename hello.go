// Every Go program starts with a package declaration.
// 'main' is a special package name that tells Go this is an executable program.
// The main package must contain a main() function, which is the entry point of the program.
package main

// Import statements bring in external packages that provide additional functionality.
// Here, we're importing the 'fmt' package, which stands for "format" and provides functions for formatted I/O.
import "fmt"

// The main() function is the entry point of every Go executable program.
// When you run the program, execution starts here.
// Note: Function names in Go are case-sensitive, and main() must be lowercase.
func main(){
	// fmt.Println() is a function from the fmt package that prints text to the console followed by a newline.
	// "Hello World!" is a string literal - text enclosed in double quotes.
	// This line outputs "Hello World!" to the terminal when the program runs.
	fmt.Println("Hello World!")
}