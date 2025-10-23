# Hello World in Go

This is a simple "Hello World" program written in Go, perfect for beginners learning the language.

## What This Program Does

The program prints "Hello World!" to the console when executed. It's the traditional first program that most developers write when learning a new programming language.

## Go Concepts Demonstrated

This program introduces several fundamental Go concepts:

- **Package Declaration**: Every Go file belongs to a package. The `main` package indicates this is an executable program.
- **Imports**: The `import` statement brings in external packages. Here we use the `fmt` package for formatted input/output.
- **Main Function**: The `main()` function is the entry point of every Go executable program.
- **Printing Output**: `fmt.Println()` outputs text to the console followed by a newline.

## How to Run

1. Make sure you have Go installed on your system (version 1.25.3 or later as specified in go.mod)
2. Open a terminal in this project directory
3. Run the program with: `go run hello.go`

You should see:

```
Hello World!
```

## Project Structure

- `hello.go` - The main program file with detailed comments explaining each line
- `go.mod` - Go module file defining the project name and Go version
- `README.md` - This documentation file

## Next Steps for Learning Go

After understanding this basic program, you might want to explore:

- Variables and data types
- Functions and return values
- Control structures (if/else, loops)
- Working with user input
- Creating custom packages

Happy coding!

- there can only be one main function in a module
- **Println** for printing normal text while **Printf** to print text and variables, it using % and letter for datatype e.g %s for string and
