package main

import (
	"fmt"
	"time"
)

// simulateIO mensimulasikan operasi I/O (misal HTTP request, DB query, dsb)
func simulateIO(id int, delay time.Duration) {
	fmt.Printf("Task %d started\n", id)
	time.Sleep(delay) // simulasi waktu tunggu I/O
	fmt.Printf("Task %d finished after %v\n", id, delay)
}

// Sequential version — blocking
func sequential() {
	start := time.Now()
	fmt.Println("=== Sequential Execution ===")

	simulateIO(1, 2*time.Second)
	simulateIO(2, 2*time.Second)
	simulateIO(3, 2*time.Second)

	fmt.Printf("Total time: %v\n", time.Since(start))
}

// Concurrent version — non-blocking dengan goroutine
func concurrent() {
	start := time.Now()
	fmt.Println("=== Concurrent Execution ===")

	done := make(chan bool)

	for i := 1; i <= 3; i++ {
		go func(id int) {
			simulateIO(id, 2*time.Second)
			done <- true
		}(i)
	}

	// Tunggu semua selesai
	for i := 0; i < 3; i++ {
		<-done
	}

	fmt.Printf("Total time: %v\n", time.Since(start))
}

func main() {
	sequential()
	fmt.Println()
	concurrent()
}
