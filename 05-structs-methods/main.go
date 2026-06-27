// Run with: go run ./05-structs-methods
package main

import "fmt"

func main() {
	fmt.Println("== 05 STRUCTS & METHODS ==")
	structBasics()
	methodsDemo()
	pointersDemo()
	embeddingDemo()
}

// A struct groups fields. This is Go's data-holding type.
// JAVA: like a class with only fields (no methods inside the braces).
type Point struct {
	X, Y int
}

// A more realistic struct.
type User struct {
	Name  string
	Email string
	Age   int
}

func structBasics() {
	fmt.Println("\n-- struct basics --")

	// Several ways to create a struct value:
	p1 := Point{1, 2}              // positional (order matters)
	p2 := Point{X: 3, Y: 4}        // named fields (preferred — clear & safe)
	var p3 Point                   // zero value => {0 0}
	p4 := &Point{X: 5}             // pointer to a struct; Y defaults to 0

	fmt.Println(p1, p2, p3, *p4)
	fmt.Println("p2.X =", p2.X)

	u := User{Name: "Raushan", Email: "r@example.com", Age: 30}
	fmt.Printf("%+v\n", u) // %+v prints field names too — great for debugging
}

// METHODS: a function with a "receiver" attached to a type.
// `(p Point)` is the receiver — like `this` in Java, but explicit.
func (p Point) String() string {
	return fmt.Sprintf("(%d, %d)", p.X, p.Y)
}

// Value receiver: operates on a COPY. Can't modify the original.
func (p Point) DistanceFromOrigin() int {
	return p.X*p.X + p.Y*p.Y // (squared, to keep it int)
}

// Pointer receiver: operates on the ORIGINAL. Use this to MUTATE.
func (p *Point) Scale(factor int) {
	p.X *= factor
	p.Y *= factor
}

func methodsDemo() {
	fmt.Println("\n-- methods --")
	p := Point{3, 4}
	fmt.Println("point:", p.String()) // String() is special — see below
	fmt.Println("dist²:", p.DistanceFromOrigin())
}

func pointersDemo() {
	fmt.Println("\n-- pointers & receivers --")

	// A pointer holds the address of a value. `&` takes an address, `*` dereferences.
	// JAVA: objects are always references; in Go you choose value vs pointer.
	x := 10
	ptr := &x
	*ptr = 20      // change x through the pointer
	fmt.Println("x is now", x)

	// Pointer receiver lets a method modify the struct.
	p := Point{1, 1}
	p.Scale(5)     // Go auto-takes &p for you here
	fmt.Println("after Scale:", p) // {5 5}

	// RULE OF THUMB:
	//  - Use a POINTER receiver if the method modifies the receiver, or the
	//    struct is large (avoid copying).
	//  - Use a VALUE receiver for small, immutable-style types.
	//  - Be CONSISTENT: if any method needs a pointer receiver, use pointer
	//    receivers for all methods on that type.
}

// EMBEDDING: Go's composition mechanism. There is NO inheritance.
// JAVA: instead of `class Admin extends User`, you EMBED User inside Admin.
type Admin struct {
	User        // embedded — Admin "gets" User's fields and methods
	Level int
}

func embeddingDemo() {
	fmt.Println("\n-- embedding (composition over inheritance) --")

	a := Admin{
		User:  User{Name: "Root", Email: "root@x.com", Age: 99},
		Level: 10,
	}

	// Promoted fields: access the embedded struct's fields directly.
	fmt.Println(a.Name, a.Level) // a.Name comes from the embedded User
	fmt.Println("full:", a.User.Name)

	// EXERCISE 1: Add a `Rectangle{W,H int}` struct with an `Area()` method.
	// EXERCISE 2: Add a pointer-receiver `Birthday()` method on User that does Age++.
	// EXERCISE 3: Embed Point into a `Circle{Point; Radius int}` and access .X directly.
}
