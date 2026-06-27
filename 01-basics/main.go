// Package main is the entry point for any runnable Go program.
// Run this file with:  go run ./01-basics
//
// JAVA: Think of `package main` + `func main()` as your `public class Main`
// with a `public static void main(String[] args)`. Go has no classes — code
// lives in packages (folders), not classes.
package main

import (
	"fmt"     // formatted I/O — like System.out + String.format
	"strconv" // string <-> number conversions
)

func main() {
	fmt.Println("== 01 BASICS ==")

	variablesAndTypes()
	constants()
	zeroValues()
	conversions()
}

// variablesAndTypes shows the ways to declare variables.
func variablesAndTypes() {
	fmt.Println("\n-- variables & types --")

	// Full form: explicit type.
	var age int = 30

	// Type inferred from the value.
	var name = "Raushan"

	// Short form `:=` — only valid INSIDE a function. Most common in Go.
	// JAVA: like `var x = ...` but you can't use it at package/class level.
	city := "Bangalore"

	// Multiple declarations at once.
	x, y := 10, 20

	fmt.Println(age, name, city, x, y)

	// Go has fixed-width integer types: int8/16/32/64, uint8.../uint64.
	// `int` is 64-bit on modern machines. Use `int` unless you have a reason not to.
	var (
		i  int     = -42
		u  uint    = 42       // unsigned, can't be negative
		f  float64 = 3.14     // default float type; prefer over float32
		b  bool    = true     // JAVA: boolean
		r  rune    = 'A'      // a Unicode code point — alias for int32
		by byte    = 0xFF     // alias for uint8
		s  string  = "hello"  // immutable, UTF-8 bytes
	)
	fmt.Println(i, u, f, b, r, by, s)

	// %T prints the TYPE of a value — super handy while learning.
	fmt.Printf("name is a %T, age is a %T, f is a %T\n", name, age, f)
}

func constants() {
	fmt.Println("\n-- constants --")

	// const values are fixed at compile time.
	const Pi = 3.14159
	const Greeting = "hi"

	// iota: an auto-incrementing counter, great for enums.
	// JAVA: this is Go's closest thing to an `enum`.
	const (
		Sunday    = iota // 0
		Monday           // 1
		Tuesday          // 2
		Wednesday        // 3
	)
	fmt.Println(Pi, Greeting)
	fmt.Println("Sunday..Wednesday =", Sunday, Monday, Tuesday, Wednesday)
}

func zeroValues() {
	fmt.Println("\n-- zero values --")

	// CRUCIAL Go concept: every variable you declare without a value gets a
	// well-defined "zero value". There is no `null`/uninitialized for basic types.
	// JAVA: ints default to 0 too, but objects default to null. In Go:
	//   numbers -> 0, bool -> false, string -> "" (empty, NOT null), pointers -> nil
	var n int
	var f float64
	var b bool
	var s string
	fmt.Printf("int=%d float=%g bool=%t string=%q\n", n, f, b, s)
}

func conversions() {
	fmt.Println("\n-- type conversions --")

	// Go has NO implicit numeric conversion. You must convert explicitly.
	// JAVA: `double d = anInt;` works implicitly. In Go it does NOT — you write float64(i).
	i := 10
	f := float64(i) // explicit
	u := uint(f)
	fmt.Println(i, f, u)

	// String <-> number uses the strconv package (not casting!).
	s := strconv.Itoa(42)         // int  -> string  => "42"
	num, err := strconv.Atoi("7") // string -> int (returns an error too!)
	fmt.Println(s, num, err)

	// EXERCISE 1: Declare a float64 = 9.99, convert it to an int, and print both.
	//             Notice that the fractional part is truncated, not rounded.
	// EXERCISE 2: Use strconv.Atoi on the string "abc" and print the error you get.
	// EXERCISE 3: Add a `Saturday` to the iota enum above and print it.
}
