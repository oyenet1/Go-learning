/*
╔══════════════════════════════════════════════════════════════════════════════╗
║                        NUMBER TYPES IN GO (INT & FLOAT)                    ║
║                                                                            ║
║  Go provides several numeric types with different sizes and ranges:      ║
║                                                                            ║
║  ┌──────────┬─────────────────┬────────────────────────────────────────────┐  ║
║  │   Type   │      Size       │                 Range                     │  ║
║  ├──────────┼─────────────────┼────────────────────────────────────────────┤  ║
║  │   int    │ Depends on platform:│ -2147483648 to 2147483647 (32-bit)    │  ║
║  │          │ 32 bits (32-bit sys)│ -9223372036854775808 to 9223372036854775807 (64-bit) │  ║
║  │          │ 64 bits (64-bit sys)│                                            │  ║
║  ├──────────┼─────────────────┼────────────────────────────────────────────┤  ║
║  │  int8    │    8 bits/1 byte │                -128 to 127                │  ║
║  ├──────────┼─────────────────┼────────────────────────────────────────────┤  ║
║  │  int16   │   16 bits/2 byte │              -32768 to 32767              │  ║
║  ├──────────┼─────────────────┼────────────────────────────────────────────┤  ║
║  │  int32   │   32 bits/4 byte │       -2147483648 to 2147483647           │  ║
║  ├──────────┼─────────────────┼────────────────────────────────────────────┤  ║
║  │  int64   │   64 bits/8 byte │ -9223372036854775808 to 9223372036854775807│  ║
║  ├──────────┼─────────────────┼────────────────────────────────────────────┤  ║
║  │ float32  │    32 bits       │         -3.4e+38 to 3.4e+38               │  ║
║  ├──────────┼─────────────────┼────────────────────────────────────────────┤  ║
║  │ float64  │    64 bits       │       -1.7e+308 to +1.7e+308              │  ║
║  └──────────┴─────────────────┴────────────────────────────────────────────┘  ║
║                                                                            ║
║  📌 Note: Go also has UNSIGNED integer types (uint, uint8, uint16, etc.) ║
║     which can only hold positive values (including zero). For example:    ║
║     - uint8:  0 to 255                                                     ║
║     - uint16: 0 to 65535                                                   ║
║     - uint32: 0 to 4294967295                                              ║
║     - uint64: 0 to 18446744073709551615                                    ║
║                                                                            ║
║  This program demonstrates integer and float variable declaration and     ║
║  printing their types and values using fmt.Printf.                        ║
║                                                                            ║
╚══════════════════════════════════════════════════════════════════════════════╝
*/

package main

import "fmt"

// 🌟 Main function - Entry point of our integer demonstration program
func main() {
	// ✨ Declare an integer variable with explicit type annotation
	var a int = 7

	// ✨ Declare an integer variable with type inference (Go automatically detects int)
	var b = -23

	var newNum uint32 = 790908083

	// 📝 Print the type and value of variable 'a'
	// %T shows the type, %v shows the value
	fmt.Printf("Type: %T, value: %v\n", a, a)

	// 📝 Print the type and value of variable 'b'
	fmt.Printf("Type: %T, value: %v\n", b, b)
	fmt.Printf("Type: %T, value: %v\n", b, b)
	fmt.Printf("Type: %T, value: %v\n", newNum, newNum)

	// exponentialyy and real numbers
	var balance float32 = 5.8437840943409122
	var totalBalance float64 = 7.474e+87

	fmt.Printf("Type: %T, value: %v \n", balance, balance)
	fmt.Printf("Type: %T, value: %v", totalBalance, totalBalance)
}
