// Run with: go run ./06-interfaces
package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println("== 06 INTERFACES ==")
	implicitInterfaces()
	emptyInterface()
	typeAssertions()
	typeSwitch()
}

// An interface is a set of method signatures.
// THE BIG IDEA: in Go, interfaces are satisfied IMPLICITLY. A type implements
// an interface just by having the right methods — no `implements` keyword.
// JAVA: `class Circle implements Shape` -> Go: just define Area() on Circle.
type Shape interface {
	Area() float64
	Perimeter() float64
}

type Circle struct{ Radius float64 }
type Rectangle struct{ Width, Height float64 }

// Circle implements Shape automatically — it has both methods.
func (c Circle) Area() float64      { return math.Pi * c.Radius * c.Radius }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius }

// Rectangle also implements Shape.
func (r Rectangle) Area() float64      { return r.Width * r.Height }
func (r Rectangle) Perimeter() float64 { return 2 * (r.Width + r.Height) }

func implicitInterfaces() {
	fmt.Println("\n-- implicit interfaces --")

	// We can treat both as a Shape, because both satisfy the interface.
	shapes := []Shape{
		Circle{Radius: 2},
		Rectangle{Width: 3, Height: 4},
	}
	for _, s := range shapes {
		fmt.Printf("%T -> area=%.2f perimeter=%.2f\n", s, s.Area(), s.Perimeter())
	}

	// A function can accept ANY Shape. This is how you write flexible Go code.
	describe := func(s Shape) {
		fmt.Printf("a shape with area %.2f\n", s.Area())
	}
	describe(Circle{Radius: 1})
}

func emptyInterface() {
	fmt.Println("\n-- the empty interface / any --")

	// `any` (alias for interface{}) can hold a value of ANY type.
	// JAVA: like Object. Use sparingly — you lose type safety.
	var anything any
	anything = 42
	fmt.Println(anything)
	anything = "now a string"
	fmt.Println(anything)
	anything = Circle{Radius: 1}
	fmt.Println(anything)
}

func typeAssertions() {
	fmt.Println("\n-- type assertions --")

	var i any = "hello"

	// Pull the concrete type back out. The "comma ok" form is the safe way.
	// JAVA: like an `instanceof` check + cast combined.
	if s, ok := i.(string); ok {
		fmt.Println("it's a string of length", len(s))
	}
	if n, ok := i.(int); ok {
		fmt.Println("it's an int", n)
	} else {
		fmt.Println("it's not an int")
	}
}

func typeSwitch() {
	fmt.Println("\n-- type switch --")

	// Dispatch on the dynamic type of a value. Cleaner than many assertions.
	check := func(v any) {
		switch x := v.(type) {
		case int:
			fmt.Printf("int: %d\n", x)
		case string:
			fmt.Printf("string of len %d\n", len(x))
		case Shape:
			fmt.Printf("a shape with area %.2f\n", x.Area())
		case nil:
			fmt.Println("nil")
		default:
			fmt.Printf("unknown type %T\n", x)
		}
	}
	check(7)
	check("go")
	check(Circle{Radius: 3})
	check(3.14)

	// EXERCISE 1: Add a `Triangle{Base, Height}` and make it satisfy Shape.
	// EXERCISE 2: Write `totalArea(shapes []Shape) float64`.
	// EXERCISE 3: Add a `case []int:` to the type switch that prints the sum.
	//
	// NOTE: The most-used interface in all of Go is `error` (next chapter) and
	//       `fmt.Stringer` (a type with a String() method, like in chapter 05).
}
