package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

// heavyComputation meniru CPU-bound task
func heavyComputation(id int, loops int) int {
	sum := 0
	for i := 0; i < loops; i++ {
		sum += (i * id) % 7
	}
	return sum
}

// ==============================
// PARALLEL tanpa concurrency
// ==============================
// Masing-masing worker menjalankan 1 tugas besar di core-nya sendiri
func parallelNoConcurrency(numWorkers int, loops int) {
	fmt.Println("=== Parallel tanpa concurrency ===")
	runtime.GOMAXPROCS(runtime.NumCPU())

	start := time.Now()
	var wg sync.WaitGroup

	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			result := heavyComputation(id, loops)
			fmt.Printf("[Worker %d] done: %d\n", id, result)
		}(i)
	}

	wg.Wait()
	fmt.Printf("Total time: %v\n\n", time.Since(start))
}

// ==============================
// PARALLEL dengan concurrency
// ==============================
// Setiap worker punya sub-task (goroutine) internal
func parallelWithConcurrency(numWorkers int, loops int) {
	fmt.Println("=== Parallel dengan concurrency ===")
	runtime.GOMAXPROCS(runtime.NumCPU())

	start := time.Now()
	var wg sync.WaitGroup

	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			var subWg sync.WaitGroup
			results := make(chan int, 3)

			// 3 subtask concurrent di dalam worker
			for j := 1; j <= 3; j++ {
				subWg.Add(1)
				go func(subID int) {
					defer subWg.Done()
					part := heavyComputation(id*subID, loops/3)
					results <- part
				}(j)
			}

			subWg.Wait()
			close(results)

			total := 0
			for r := range results {
				total += r
			}
			fmt.Printf("[Worker %d] done (3 subtasks): %d\n", id, total)
		}(i)
	}

	wg.Wait()
	fmt.Printf("Total time: %v\n", time.Since(start))
}

func main() {
	numWorkers := runtime.NumCPU() // satu worker per core
	loops := 600_000_000

	parallelNoConcurrency(numWorkers, loops)
	parallelWithConcurrency(numWorkers, loops)
}
