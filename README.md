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

## Go Data Types and Format Specifiers

Go has several built-in data types, categorized into basic types (primitives) and composite types. Below is a comprehensive list of all Go data types, including their declarations, descriptions, and the corresponding `fmt.Printf` format specifiers (verbs) for printing them. These specifiers control how values are formatted in output.

### Basic Types (Primitives)
These are the fundamental types that hold single values.

| Type       | Declaration Example          | Description                                                                 | `fmt.Printf` Verb(s) | Example Output |
|------------|------------------------------|-----------------------------------------------------------------------------|-----------------------|----------------|
| `bool`    | `var b bool = true`         | Represents true or false.                                                  | `%t`                 | `true` or `false` |
| `string`  | `var s string = "hello"`    | A sequence of bytes (UTF-8 encoded).                                        | `%s` (string), `%q` (quoted string) | `"hello"` or `hello` |
| `int`     | `var i int = 42`            | Signed integer, size depends on platform (32 or 64 bits).                  | `%d` (decimal), `%b` (binary), `%o` (octal), `%x`/`%X` (hex lowercase/uppercase) | `42`, `101010`, `52`, `2a`/`2A` |
| `int8`    | `var i8 int8 = 127`         | 8-bit signed integer (-128 to 127).                                        | Same as `int`        | `127` |
| `int16`   | `var i16 int16 = 32767`     | 16-bit signed integer (-32768 to 32767).                                   | Same as `int`        | `32767` |
| `int32`   | `var i32 int32 = 2147483647`| 32-bit signed integer (-2147483648 to 2147483647).                         | Same as `int`        | `2147483647` |
| `int64`   | `var i64 int64 = 9223372036854775807` | 64-bit signed integer.                                           | Same as `int`        | `9223372036854775807` |
| `uint`    | `var u uint = 42`           | Unsigned integer, size depends on platform (32 or 64 bits).                | `%d` (decimal), `%b`, `%o`, `%x`/`%X` | `42` |
| `uint8`   | `var u8 uint8 = 255`        | 8-bit unsigned integer (0 to 255).                                         | Same as `uint`       | `255` |
| `uint16`  | `var u16 uint16 = 65535`    | 16-bit unsigned integer (0 to 65535).                                      | Same as `uint`       | `65535` |
| `uint32`  | `var u32 uint32 = 4294967295` | 32-bit unsigned integer (0 to 4294967295).                               | Same as `uint`       | `4294967295` |
| `uint64`  | `var u64 uint64 = 18446744073709551615` | 64-bit unsigned integer.                                     | Same as `uint`       | `18446744073709551615` |
| `uintptr` | `var ptr uintptr = 0x1234`  | Unsigned integer type for storing pointers.                                | `%p` (pointer address) | `0x1234` |
| `byte`    | `var b byte = 65`           | Alias for `uint8`, represents a byte of data.                              | Same as `uint8`      | `65` |
| `rune`    | `var r rune = 'A'`          | Alias for `int32`, represents a Unicode code point.                        | `%c` (character), `%U` (Unicode) | `A`, `U+0041` |
| `float32` | `var f32 float32 = 3.14`    | 32-bit floating-point number.                                              | `%f`, `%g`, `%e` (scientific), `%b` (binary) | `3.140000`, `3.14`, `3.140000e+00` |
| `float64` | `var f64 float64 = 3.14159` | 64-bit floating-point number (default for floats).                         | Same as `float32`    | `3.141590` |
| `complex64` | `var c64 complex64 = 1+2i` | Complex number with 32-bit real and imaginary parts.                       | `%f` (with real/imag), `%g` | `(1+2i)` |
| `complex128`| `var c128 complex128 = 1+2i`| Complex number with 64-bit real and imaginary parts.                       | Same as `complex64`  | `(1+2i)` |

### Composite Types
These types are built from basic types and include collections or structures.

| Type       | Declaration Example          | Description                                                                 | `fmt.Printf` Verb(s) | Example Output |
|------------|------------------------------|-----------------------------------------------------------------------------|-----------------------|----------------|
| `array`   | `var arr [3]int = [3]int{1,2,3}` | Fixed-size sequence of elements of the same type.                        | `%v` (default), `%#v` (Go syntax) | `[1 2 3]`, `[3]int{1, 2, 3}` |
| `slice`   | `var s []int = []int{1,2,3}` | Dynamic array, resizable sequence of elements.                             | Same as `array`       | `[1 2 3]` |
| `map`     | `var m map[string]int = map[string]int{"a":1}` | Key-value pairs, unordered.                                     | `%v`, `%#v`           | `map[a:1]` |
| `struct`  | `type Person struct { Name string; Age int }; var p Person = Person{"John", 30}` | Custom type with named fields. | `%v`, `%+v` (with field names), `%#v` | `{John 30}`, `{Name:John Age:30}`, `main.Person{Name:"John", Age:30}` |
| `interface{}` | `var i interface{} = 42`    | Can hold any type (empty interface).                                       | `%v`, `%T` (type)     | `42`, `int` |
| `chan`    | `var ch chan int = make(chan int)` | Channel for goroutine communication.                                   | `%p` (pointer)        | `0xc0000a4000` |
| `func`    | `var f func() = func() { fmt.Println("hi") }` | Function type.                                                | `%p`                  | `0x...` (address) |

### Common Formatting Verbs
- `%v`: Prints the value in default format (e.g., `15.5` for a float64).
- `%#v`: Prints the value in Go syntax (e.g., `15.5` for float64, `"Hello World!"` for strings with quotes).
- `%T`: Prints the type of the value (e.g., `float64` or `string`).
- `%%`: Prints a literal percent sign (`%`).

### Number Formatting Examples
For integers, you can format them in different bases before printing the number:

- **Decimal**: `fmt.Printf("Decimal: %d", 42)` → `Decimal: 42`
- **Binary**: `fmt.Printf("Binary: %b", 42)` → `Binary: 101010`
- **Octal**: `fmt.Printf("Octal: %o", 42)` → `Octal: 52`
- **Hexadecimal (lowercase)**: `fmt.Printf("Hex: %x", 42)` → `Hex: 2a`
- **Hexadecimal (uppercase)**: `fmt.Printf("Hex: %X", 42)` → `Hex: 2A`

For floats, you can control precision: `fmt.Printf("Float: %.2f", 3.14159)` → `Float: 3.14`

### Additional Notes
- **Default Verbs**: `%v` is a catch-all that works for most types, printing in a default format. `%#v` prints in Go syntax (useful for debugging).
- **Value and Type Printing**: Use `%v` to print the value of a variable and `%T` to print its type (e.g., `fmt.Printf("Value: %v, Type: %T", x, x)`).
- **Pointers**: For any type, you can use `%p` to print the memory address if it's a pointer.
- **Type Assertion**: Use `%T` to print the type of a value (e.g., `fmt.Printf("%T", value)`).
- **Width and Precision**: Many verbs support width (e.g., `%10d`) and precision (e.g., `%.2f`) for formatting.
- **Errors**: If you mismatch verbs and types (like using `%d` for a `bool`), Go will panic at runtime. Always match the verb to the type.
- **Zero Values**: Uninitialized variables have zero values (e.g., `false` for `bool`, `0` for numbers, `""` for strings).

For more details, refer to the official Go documentation on [fmt](https://golang.org/pkg/fmt/) and [types](https://golang.org/ref/spec#Types).
