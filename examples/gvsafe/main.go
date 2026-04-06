package main

import (
	"fmt"
	"sync"

	"github.com/gnemade360/go-gv/pkg/gvsafe"
)

func main() {
	fmt.Println("=== GVSafe (Thread-Safe) Examples ===")
	fmt.Println()

	basicUsage()
	concurrentReads()
}

func basicUsage() {
	fmt.Println("1. Basic GVSafe usage:")

	v := gvsafe.NewGVSafe("42")

	fmt.Printf("   Input: \"42\"\n")
	fmt.Printf("   Int: %d\n", v.Int())
	fmt.Printf("   Float64: %f\n", v.Float64())
	fmt.Printf("   String: %s\n\n", v.String())
}

func concurrentReads() {
	fmt.Println("2. Concurrent reads (thread-safe):")

	v := gvsafe.NewGVSafe("100")

	var wg sync.WaitGroup
	results := make(chan int, 10)

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			val := v.Int()
			results <- val
		}(i)
	}

	wg.Wait()
	close(results)

	fmt.Printf("   All 10 goroutines read value: ")
	for val := range results {
		fmt.Printf("%d ", val)
	}
	fmt.Println()
	fmt.Println()
}
