package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

// heavyComputation CPU-bound operation
func heavyComputation(id int, wg *sync.WaitGroup) {
	defer wg.Done()

	sum := 0
	for i := 0; i < 500_000_000; i++ {
		sum += (i * id) % 7
	}

	fmt.Printf("Worker %d done. Result: %d\n", id, sum)
}

func main() {
	numWorkers := 4

	fmt.Println("=== 1. Concurrency Mode (GOMAXPROCS = 1) ===")
	runtime.GOMAXPROCS(1) // only 1 core
	run(numWorkers)

	fmt.Println("\n=== 2. Parallel Mode (GOMAXPROCS = NumCPU) ===")
	runtime.GOMAXPROCS(runtime.NumCPU()) // use all cpu's cores
	run(numWorkers)
}

func run(numWorkers int) {
	start := time.Now()

	var wg sync.WaitGroup
	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go heavyComputation(i, &wg)
	}
	wg.Wait()

	fmt.Printf("Total time: %v\n", time.Since(start))
}
