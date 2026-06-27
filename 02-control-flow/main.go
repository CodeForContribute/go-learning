// Run with: go run ./02-control-flow
package main

import "fmt"

func main() {
	fmt.Println("== 02 CONTROL FLOW ==")
	ifStatements()
	loops()
	switches()
	deferDemo()
}

func ifStatements() {
	fmt.Println("\n-- if --")

	x := 7

	// No parentheses around the condition. Braces are REQUIRED.
	if x > 5 {
		fmt.Println("big")
	} else if x == 5 {
		fmt.Println("exactly five")
	} else {
		fmt.Println("small")
	}

	// Powerful idiom: a short statement before the condition.
	// `v` is scoped to the if/else only. You'll see this constantly with errors.
	// JAVA: no direct equivalent — like declaring a var inside the `if (...)`.
	if v := x * 2; v > 10 {
		fmt.Println("doubled is over 10:", v)
	}
}

func loops() {
	fmt.Println("\n-- for (the ONLY loop in Go) --")

	// 1) Classic three-part for.
	for i := 0; i < 3; i++ {
		fmt.Print(i, " ")
	}
	fmt.Println()

	// 2) "while" loop — just a for with only a condition.
	n := 3
	for n > 0 {
		fmt.Print(n, " ")
		n--
	}
	fmt.Println()

	// 3) Infinite loop — `for {}`. Use break to exit.
	count := 0
	for {
		if count == 2 {
			break
		}
		count++
	}
	fmt.Println("broke out at", count)

	// 4) range — iterate a collection. (More in 04-collections.)
	for i, c := range "Go!" {
		fmt.Printf("[%d]=%c ", i, c)
	}
	fmt.Println()

	// continue + labels: break/continue can target a labeled outer loop.
outer:
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if i+j == 3 {
				break outer // breaks BOTH loops
			}
			fmt.Printf("(%d,%d) ", i, j)
		}
	}
	fmt.Println()
}

func switches() {
	fmt.Println("\n-- switch --")

	day := 3

	// No `break` needed — Go does NOT fall through by default.
	// JAVA: opposite — Java falls through unless you `break`.
	switch day {
	case 1:
		fmt.Println("Mon")
	case 6, 7: // multiple values per case
		fmt.Println("weekend")
	default:
		fmt.Println("a weekday")
	}

	// Tagless switch = a cleaner if/else-if chain.
	score := 82
	switch {
	case score >= 90:
		fmt.Println("A")
	case score >= 80:
		fmt.Println("B")
	default:
		fmt.Println("C or below")
	}

	// Use `fallthrough` explicitly if you actually want Java-style fall-through.
	switch 1 {
	case 1:
		fmt.Println("one")
		fallthrough
	case 2:
		fmt.Println("...also runs two because of fallthrough")
	}
}

func deferDemo() {
	fmt.Println("\n-- defer --")

	// `defer` schedules a call to run when the surrounding function returns.
	// Deferred calls run in LIFO order (last deferred runs first).
	// JAVA: like a `finally` block, but attached to a single statement and stackable.
	// You'll use this everywhere to close files, unlock mutexes, etc.
	defer fmt.Println("3) deferred first -> runs last")
	defer fmt.Println("2) deferred second -> runs second")
	fmt.Println("1) normal line runs first")

	// EXERCISE 1: Write a FizzBuzz from 1..20 using a for loop + switch.
	// EXERCISE 2: Add a third nested loop to the labeled-break example.
	// EXERCISE 3: Add another `defer` and predict the print order before running.
}
