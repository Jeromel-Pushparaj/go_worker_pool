package main

import (
	"fmt"
	"sync"
	"time"

	workerpool "github.com/Jeromel-Pushparaj/go_worker_pool"
)

func main() {
	fmt.Println("=== Basic Worker Pool Usage ===\n")

	// Example 1: Simple tasks
	example1_SimpleTasks()

	// Example 2: Tasks with input
	example2_TasksWithInput()

	// Example 3: Tasks with results
	example3_TasksWithResults()
}

func example1_SimpleTasks() {
	fmt.Println("Example 1: Simple Tasks")
	fmt.Println("------------------------")

	// Create a worker pool with queue size 10
	pool := workerpool.NewWorkerPool(10)

	// Start 3 workers
	pool.Start(3)
	fmt.Printf("Started %d workers\n", pool.GetWorkerCount())

	var wg sync.WaitGroup

	// Submit 5 simple tasks
	for i := 1; i <= 5; i++ {
		taskID := i
		wg.Add(1)
		pool.Submit(func() {
			fmt.Printf("  Task %d executing\n", taskID)
			time.Sleep(500 * time.Millisecond)
			fmt.Printf("  Task %d completed\n", taskID)
			wg.Done()
		})
	}

	// Wait for all tasks to complete
	wg.Wait()

	// Shutdown the pool
	pool.Shutdown()
	fmt.Println()
}

func example2_TasksWithInput() {
	fmt.Println("Example 2: Tasks with Input Parameters")
	fmt.Println("---------------------------------------")

	pool := workerpool.NewWorkerPool(10)
	pool.Start(3)

	var wg sync.WaitGroup

	// Process a list of numbers
	numbers := []int{10, 20, 30, 40, 50}
	for _, num := range numbers {
		wg.Add(1)
		workerpool.SubmitWithInput(pool, num, func(n int) {
			result := n * 2
			fmt.Printf("  %d * 2 = %d\n", n, result)
			time.Sleep(200 * time.Millisecond)
			wg.Done()
		})
	}

	wg.Wait()
	pool.Shutdown()
	fmt.Println()
}

func example3_TasksWithResults() {
	fmt.Println("Example 3: Tasks with Results")
	fmt.Println("------------------------------")

	pool := workerpool.NewWorkerPool(10)
	pool.Start(3)

	// Submit tasks and collect results
	numbers := []int{2, 3, 4, 5}
	resultChans := make([]chan workerpool.Result[int], len(numbers))

	for i, num := range numbers {
		resultChans[i] = workerpool.SubmitWithResult(pool, num, func(n int) (int, error) {
			time.Sleep(200 * time.Millisecond)
			return n * n, nil
		})
	}

	// Collect and display results
	for i, ch := range resultChans {
		result := <-ch
		if result.Err != nil {
			fmt.Printf("  Error: %v\n", result.Err)
		} else {
			fmt.Printf("  %d² = %d\n", numbers[i], result.Value)
		}
	}

	pool.Shutdown()
	fmt.Println()
}

