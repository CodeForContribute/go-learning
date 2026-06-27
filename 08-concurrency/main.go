// Run with: go run ./08-concurrency
//
// ⭐ THIS IS THE MOST IMPORTANT CHAPTER. Concurrency is the #1 reason to learn Go.
//
// Coming from Java: forget Thread, Runnable, ExecutorService, synchronized, and
// Future for a moment. Go's model is:
//   - goroutines: insanely cheap "threads" (you can run millions). Start with `go`.
//   - channels:   typed pipes goroutines use to communicate safely.
//
// The mantra: "Don't communicate by sharing memory; share memory by communicating."
package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func main() {
	fmt.Println("== 08 CONCURRENCY ==")
	goroutines()
	channels()
	bufferedChannels()
	selectDemo()
	waitGroups()
	mutexes()
	workerPool() // <- the pattern you'll reuse constantly
	contextDemo()
}

func goroutines() {
	fmt.Println("\n-- goroutines --")

	// Prefix ANY function call with `go` to run it concurrently.
	// JAVA: like `new Thread(r).start()` but ~1000x cheaper and one keyword.
	go fmt.Println("  hello from a goroutine")

	// PROBLEM: main might exit before the goroutine runs. We need to coordinate.
	// (Sleeping is a HACK just to demonstrate — real code uses channels/WaitGroup.)
	time.Sleep(50 * time.Millisecond)
	fmt.Println("  main continues")
}

func channels() {
	fmt.Println("\n-- channels (unbuffered) --")

	// A channel is a typed conduit. `chan string` carries strings.
	ch := make(chan string)

	// Send in a goroutine; receive in main. Unbuffered channels BLOCK until both
	// sides are ready — this synchronizes the two goroutines.
	go func() {
		ch <- "ping" // send (blocks until someone receives)
	}()

	msg := <-ch // receive (blocks until someone sends)
	fmt.Println("  received:", msg)

	// Closing a channel + ranging over it: a common producer/consumer pattern.
	nums := make(chan int)
	go func() {
		for i := 1; i <= 3; i++ {
			nums <- i
		}
		close(nums) // signal "no more values". NEVER send on a closed channel.
	}()
	for n := range nums { // loops until the channel is closed
		fmt.Println("  got", n)
	}
}

func bufferedChannels() {
	fmt.Println("\n-- buffered channels --")

	// A buffered channel holds N values without a receiver ready.
	// Sends block only when the buffer is full; receives block only when empty.
	ch := make(chan int, 2)
	ch <- 1 // doesn't block (buffer has room)
	ch <- 2 // doesn't block
	fmt.Println("  buffered:", <-ch, <-ch)
}

func selectDemo() {
	fmt.Println("\n-- select (wait on multiple channels) --")

	c1 := make(chan string)
	c2 := make(chan string)
	go func() { time.Sleep(20 * time.Millisecond); c1 <- "from c1" }()
	go func() { time.Sleep(40 * time.Millisecond); c2 <- "from c2" }()

	// select blocks until ONE of its cases can proceed.
	// JAVA: there's no clean equivalent — this is a Go superpower.
	for i := 0; i < 2; i++ {
		select {
		case m := <-c1:
			fmt.Println(" ", m)
		case m := <-c2:
			fmt.Println(" ", m)
		}
	}

	// select with a timeout — extremely common in real code.
	slow := make(chan string)
	select {
	case m := <-slow:
		fmt.Println(m)
	case <-time.After(10 * time.Millisecond):
		fmt.Println("  timed out waiting for slow channel")
	}
}

func waitGroups() {
	fmt.Println("\n-- sync.WaitGroup (wait for N goroutines) --")

	// WaitGroup waits for a collection of goroutines to finish.
	// JAVA: like CountDownLatch / awaiting a list of Futures.
	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Add(1) // increment counter BEFORE starting the goroutine
		go func(id int) {
			defer wg.Done() // decrement when this goroutine finishes
			fmt.Printf("  worker %d done\n", id)
		}(i) // pass i as an arg to avoid the classic loop-variable capture bug
	}
	wg.Wait() // block until the counter hits 0
	fmt.Println("  all workers finished")
}

func mutexes() {
	fmt.Println("\n-- sync.Mutex (protect shared state) --")

	// When goroutines DO share memory, guard it with a mutex.
	// JAVA: like `synchronized` / ReentrantLock.
	var (
		mu      sync.Mutex
		counter int
		wg      sync.WaitGroup
	)
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			counter++ // critical section — only one goroutine at a time
			mu.Unlock()
		}()
	}
	wg.Wait()
	fmt.Println("  counter (should be 100):", counter)
	// TIP: run with `go run -race ./08-concurrency` to catch data races.
}

// workerPool: THE pattern to internalize. A fixed number of workers pull jobs
// from a channel and push results to another channel. This is the heart of the
// "job queue" project — and Go's answer to Java's ThreadPoolExecutor.
func workerPool() {
	fmt.Println("\n-- worker pool (the pattern to memorize) --")

	const numJobs = 9
	const numWorkers = 3

	jobs := make(chan int, numJobs)
	results := make(chan int, numJobs)

	// Define a worker: read jobs until the channel is closed, write results.
	worker := func(id int, jobs <-chan int, results chan<- int) {
		// Note the directional channel types: <-chan = receive-only, chan<- = send-only.
		for j := range jobs {
			results <- j * j // pretend this is real work
		}
	}

	// Start the workers.
	for w := 1; w <= numWorkers; w++ {
		go worker(w, jobs, results)
	}

	// Send jobs, then close so workers know to stop.
	for j := 1; j <= numJobs; j++ {
		jobs <- j
	}
	close(jobs)

	// Collect results.
	total := 0
	for a := 1; a <= numJobs; a++ {
		total += <-results
	}
	fmt.Println("  sum of squares 1..9 =", total)
}

func contextDemo() {
	fmt.Println("\n-- context (cancellation & deadlines) --")

	// context.Context propagates cancellation across goroutines/API boundaries.
	// You'll thread a ctx through almost every real service and HTTP handler.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel() // always cancel to release resources

	work := make(chan struct{})
	go func() {
		time.Sleep(100 * time.Millisecond) // simulate slow work
		close(work)
	}()

	select {
	case <-work:
		fmt.Println("  work finished")
	case <-ctx.Done():
		fmt.Println("  cancelled:", ctx.Err()) // deadline exceeded
	}

	// EXERCISE 1: Change numWorkers to 1 — does the result change? (No — that's the point.)
	// EXERCISE 2: Make workerPool also send back WHICH worker did the job.
	// EXERCISE 3: Add a `done chan bool` to a goroutine and signal completion without time.Sleep.
	// EXERCISE 4: Run `go run -race ./08-concurrency` after REMOVING the mutex Lock/Unlock — watch it catch the race.
}
