// Run with: go run ./03-functions
package main

import (
	"errors"
	"fmt"
	"strings"
)

func main() {
	fmt.Println("== 03 FUNCTIONS ==")
	basics()
	multipleReturns()
	variadics()
	closures()
	firstClass()
	panicRecover()
}

// Parameter type comes AFTER the name. Return type comes after the params.
// JAVA: `int add(int a, int b)`  ->  Go: `func add(a, b int) int`
func add(a, b int) int {
	return a + b
}

func basics() {
	fmt.Println("\n-- basics --")
	fmt.Println(add(2, 3))
}

// Go functions can return MULTIPLE values. This is idiomatic and everywhere.
// The classic pattern: return (result, error).
func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("cannot divide by zero")
	}
	return a / b, nil // nil = "no error"
}

func multipleReturns() {
	fmt.Println("\n-- multiple returns --")

	q, err := divide(10, 2)
	fmt.Println(q, err)

	// The standard Go error-handling idiom — you'll type this thousands of times:
	if _, err := divide(1, 0); err != nil {
		fmt.Println("got error:", err)
	}

	// Named return values: declared in the signature, returned by a bare `return`.
	fmt.Println(minMax(3, 9, 1, 7))
}

// Named returns (min, max) — sometimes clearer, use sparingly.
func minMax(nums ...int) (min, max int) {
	min, max = nums[0], nums[0]
	for _, n := range nums {
		if n < min {
			min = n
		}
		if n > max {
			max = n
		}
	}
	return // returns the named values min, max
}

// Variadic function: `...int` accepts any number of args.
// JAVA: `int sum(int... nums)` — same idea.
func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func variadics() {
	fmt.Println("\n-- variadics --")
	fmt.Println(sum(1, 2, 3))
	fmt.Println(sum())               // zero args is fine
	xs := []int{4, 5, 6}
	fmt.Println(sum(xs...))          // spread a slice into a variadic with ...
}

func closures() {
	fmt.Println("\n-- closures --")

	// A function that returns a function. The inner func "closes over" `count`.
	// JAVA: like a lambda capturing a variable, but here it can MUTATE it.
	counter := func() func() int {
		count := 0
		return func() int {
			count++
			return count
		}
	}()

	fmt.Println(counter(), counter(), counter()) // 1 2 3
}

func firstClass() {
	fmt.Println("\n-- functions are values --")

	// Functions can be stored in variables and passed as arguments.
	// JAVA: like passing a Function<T,R> / lambda.
	apply := func(s string, f func(string) string) string {
		return f(s)
	}
	fmt.Println(apply("hello", strings.ToUpper))
	fmt.Println(apply("WORLD", strings.ToLower))
}

func panicRecover() {
	fmt.Println("\n-- panic / recover --")

	// panic ~ throwing an unchecked exception; recover ~ catching it.
	// IMPORTANT: idiomatic Go uses error RETURN VALUES, not panic, for normal
	// failures. Reserve panic/recover for truly exceptional, unrecoverable cases.
	safeDivide := func(a, b int) (result int) {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("recovered from:", r)
				result = -1
			}
		}()
		return a / b // dividing by zero here panics
	}
	fmt.Println("10/2 =", safeDivide(10, 2))
	fmt.Println("10/0 =", safeDivide(10, 0))

	// EXERCISE 1: Write `func stats(nums ...float64) (sum, avg float64)`.
	// EXERCISE 2: Write a closure `adder(n int)` that returns a func adding n to its arg.
	// EXERCISE 3: Make `divide` also return an error for negative divisors.
}
