package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"

	workerpool "github.com/Jeromel-Pushparaj/go_worker_pool"
)

// Example1_BasicUsage demonstrates basic worker pool usage
func Example1_BasicUsage() {
	fmt.Println("=== Example 1: Basic Usage ===")
	pool := workerpool.NewWorkerPool(10)
	pool.Start(3)

	var wg sync.WaitGroup
	for i := 1; i <= 5; i++ {
		taskID := i
		wg.Add(1)
		pool.Submit(func() {
			fmt.Printf("Task %d executing\n", taskID)
			time.Sleep(500 * time.Millisecond)
			fmt.Printf("Task %d completed\n", taskID)
			wg.Done()
		})
	}

	wg.Wait()
	pool.Shutdown()
	fmt.Println()
}

// Example2_DynamicScaling demonstrates scaling workers based on load
func Example2_DynamicScaling() {
	fmt.Println("=== Example 2: Dynamic Scaling ===")
	pool := workerpool.NewWorkerPool(50)
	pool.Start(2)
	fmt.Printf("Started with %d workers\n", pool.GetWorkerCount())

	var wg sync.WaitGroup

	// Submit initial batch of tasks
	for i := 1; i <= 10; i++ {
		taskID := i
		wg.Add(1)
		pool.Submit(func() {
			fmt.Printf("Task %d processing...\n", taskID)
			time.Sleep(300 * time.Millisecond)
			wg.Done()
		})
	}

	// Simulate detecting high load and scaling up
	time.Sleep(200 * time.Millisecond)
	fmt.Println("High load detected! Scaling up...")
	pool.AddWorkers(3)
	fmt.Printf("Now running with %d workers\n", pool.GetWorkerCount())

	wg.Wait()
	pool.Shutdown()
	fmt.Println()
}

// Example3_RealWorldSimulation simulates processing user requests
func Example3_RealWorldSimulation() {
	fmt.Println("=== Example 3: Real-World Simulation (Processing User Requests) ===")
	pool := workerpool.NewWorkerPool(100)
	pool.Start(5)

	var wg sync.WaitGroup
	var successCount, errorCount int32
	var mu sync.Mutex

	// Simulate 20 user requests
	for i := 1; i <= 20; i++ {
		requestID := i
		wg.Add(1)
		pool.Submit(func() {
			// Simulate processing time
			processingTime := time.Duration(rand.Intn(500)+100) * time.Millisecond
			time.Sleep(processingTime)

			// Simulate random success/failure
			success := rand.Float32() > 0.2 // 80% success rate

			mu.Lock()
			if success {
				successCount++
				fmt.Printf("✓ Request %d processed successfully (%v)\n", requestID, processingTime)
			} else {
				errorCount++
				fmt.Printf("✗ Request %d failed (%v)\n", requestID, processingTime)
			}
			mu.Unlock()

			wg.Done()
		})
	}

	wg.Wait()
	fmt.Printf("\nResults: %d successful, %d failed\n", successCount, errorCount)
	pool.Shutdown()
	fmt.Println()
}

// Example4_BatchProcessing demonstrates processing batches of data
func Example4_BatchProcessing() {
	fmt.Println("=== Example 4: Batch Processing ===")
	pool := workerpool.NewWorkerPool(50)
	pool.Start(4)

	// Simulate processing 3 batches of data
	batches := [][]int{
		{1, 2, 3, 4, 5},
		{6, 7, 8, 9, 10},
		{11, 12, 13, 14, 15},
	}

	var wg sync.WaitGroup
	for batchNum, batch := range batches {
		batchID := batchNum + 1
		batchData := batch

		wg.Add(1)
		pool.Submit(func() {
			fmt.Printf("Processing batch %d with %d items...\n", batchID, len(batchData))
			time.Sleep(500 * time.Millisecond)
			sum := 0
			for _, item := range batchData {
				sum += item
			}
			fmt.Printf("Batch %d completed. Sum: %d\n", batchID, sum)
			wg.Done()
		})
	}

	wg.Wait()
	pool.Shutdown()
	fmt.Println()
}

// Example5_StressTest demonstrates handling high load
func Example5_StressTest() {
	fmt.Println("=== Example 5: Stress Test (1000 tasks) ===")
	pool := workerpool.NewWorkerPool(500)
	pool.Start(10)

	startTime := time.Now()
	var wg sync.WaitGroup
	var completed int32
	var mu sync.Mutex

	// Submit 1000 tasks
	for i := 1; i <= 1000; i++ {
		wg.Add(1)
		pool.Submit(func() {
			time.Sleep(10 * time.Millisecond) // Simulate work
			mu.Lock()
			completed++
			mu.Unlock()
			wg.Done()
		})
	}

	wg.Wait()
	duration := time.Since(startTime)

	fmt.Printf("Completed %d tasks in %v\n", completed, duration)
	fmt.Printf("Throughput: %.2f tasks/second\n", float64(completed)/duration.Seconds())
	pool.Shutdown()
	fmt.Println()
}

// Example6_WithInputParameters demonstrates using SubmitWithInput with type-safe parameters
func Example6_WithInputParameters() {
	fmt.Println("=== Example 6: Tasks with Input Parameters (Generics) ===")
	pool := workerpool.NewWorkerPool(20)
	pool.Start(3)

	var wg sync.WaitGroup

	// Example 1: Process strings
	fmt.Println("Processing strings:")
	messages := []string{"Hello", "World", "From", "Worker", "Pool"}
	for _, msg := range messages {
		wg.Add(1)
		workerpool.SubmitWithInput(pool, msg, func(message string) {
			fmt.Printf("  Processing: %s (length: %d)\n", message, len(message))
			time.Sleep(200 * time.Millisecond)
			wg.Done()
		})
	}
	wg.Wait()

	// Example 2: Process integers
	fmt.Println("\nProcessing integers:")
	numbers := []int{10, 20, 30, 40, 50}
	for _, num := range numbers {
		wg.Add(1)
		workerpool.SubmitWithInput(pool, num, func(n int) {
			result := n * n
			fmt.Printf("  %d squared = %d\n", n, result)
			time.Sleep(200 * time.Millisecond)
			wg.Done()
		})
	}
	wg.Wait()

	// Example 3: Process custom structs
	type User struct {
		ID   int
		Name string
	}

	fmt.Println("\nProcessing user data:")
	users := []User{
		{ID: 1, Name: "Alice"},
		{ID: 2, Name: "Bob"},
		{ID: 3, Name: "Charlie"},
	}
	for _, user := range users {
		wg.Add(1)
		workerpool.SubmitWithInput(pool, user, func(u User) {
			fmt.Printf("  Processing user #%d: %s\n", u.ID, u.Name)
			time.Sleep(200 * time.Millisecond)
			wg.Done()
		})
	}
	wg.Wait()

	pool.Shutdown()
	fmt.Println()
}

// Example7_WithResultsAndErrors demonstrates tasks that return results and handle errors
func Example7_WithResultsAndErrors() {
	fmt.Println("=== Example 7: Tasks with Results and Error Handling ===")
	pool := workerpool.NewWorkerPool(20)
	pool.Start(4)

	// Example 1: Simple calculations with results
	fmt.Println("Calculating squares:")
	numbers := []int{2, 3, 4, 5}
	resultChans := make([]chan workerpool.Result[int], len(numbers))

	for i, num := range numbers {
		resultChans[i] = workerpool.SubmitWithResult(pool, num, func(n int) (int, error) {
			time.Sleep(100 * time.Millisecond)
			return n * n, nil
		})
	}

	// Collect results
	for i, ch := range resultChans {
		result := <-ch
		if result.Err != nil {
			fmt.Printf("  Error calculating square of %d: %v\n", numbers[i], result.Err)
		} else {
			fmt.Printf("  %d² = %d\n", numbers[i], result.Value)
		}
	}

	// Example 2: Division with error handling
	fmt.Println("\nDivision operations (with error handling):")
	type DivInput struct {
		Numerator   int
		Denominator int
	}

	divisions := []DivInput{
		{10, 2},
		{15, 3},
		{20, 0}, // This will cause an error
		{25, 5},
	}

	divResultChans := make([]chan workerpool.Result[float64], len(divisions))
	for i, div := range divisions {
		divResultChans[i] = workerpool.SubmitWithResult(pool, div, func(d DivInput) (float64, error) {
			if d.Denominator == 0 {
				return 0, fmt.Errorf("division by zero")
			}
			return float64(d.Numerator) / float64(d.Denominator), nil
		})
	}

	// Collect division results
	for i, ch := range divResultChans {
		result := <-ch
		div := divisions[i]
		if result.Err != nil {
			fmt.Printf("  ✗ %d ÷ %d: Error - %v\n", div.Numerator, div.Denominator, result.Err)
		} else {
			fmt.Printf("  ✓ %d ÷ %d = %.2f\n", div.Numerator, div.Denominator, result.Value)
		}
	}

	// Example 3: String processing with results
	fmt.Println("\nString processing:")
	words := []string{"hello", "world", "golang", "worker", "pool"}
	wordResultChans := make([]chan workerpool.Result[string], len(words))

	for i, word := range words {
		wordResultChans[i] = workerpool.SubmitWithResult(pool, word, func(w string) (string, error) {
			time.Sleep(50 * time.Millisecond)
			// Convert to uppercase
			result := ""
			for _, c := range w {
				if c >= 'a' && c <= 'z' {
					result += string(c - 32)
				} else {
					result += string(c)
				}
			}
			return result, nil
		})
	}

	// Collect string results
	for i, ch := range wordResultChans {
		result := <-ch
		if result.Err == nil {
			fmt.Printf("  '%s' → '%s'\n", words[i], result.Value)
		}
	}

	pool.Shutdown()
	fmt.Println()
}

// Example8_WithContextSupport demonstrates context for cancellation and timeouts
func Example8_WithContextSupport() {
	fmt.Println("=== Example 8: Context Support (Cancellation & Timeouts) ===")
	pool := workerpool.NewWorkerPool(20)
	pool.Start(4)

	// Example 1: Task with timeout
	fmt.Println("Example 1: Task with timeout (500ms):")
	ctx1, cancel1 := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel1()

	var wg sync.WaitGroup
	wg.Add(1)
	pool.SubmitWithContext(ctx1, func(ctx context.Context) {
		defer wg.Done()
		select {
		case <-time.After(2 * time.Second):
			fmt.Println("  ✗ Task completed (should have timed out)")
		case <-ctx.Done():
			fmt.Printf("  ✓ Task cancelled: %v\n", ctx.Err())
		}
	})
	wg.Wait()

	// Example 2: Manual cancellation
	fmt.Println("\nExample 2: Manual cancellation:")
	ctx2, cancel2 := context.WithCancel(context.Background())

	wg.Add(1)
	pool.SubmitWithContext(ctx2, func(ctx context.Context) {
		defer wg.Done()
		for i := 0; i < 10; i++ {
			select {
			case <-ctx.Done():
				fmt.Printf("  ✓ Task cancelled after %d iterations\n", i)
				return
			default:
				time.Sleep(100 * time.Millisecond)
			}
		}
		fmt.Println("  ✗ Task completed without cancellation")
	})

	// Cancel after 250ms
	time.Sleep(250 * time.Millisecond)
	cancel2()
	wg.Wait()

	// Example 3: Task with result and timeout
	fmt.Println("\nExample 3: Task with result and timeout:")
	ctx3, cancel3 := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel3()

	resultChan := workerpool.SubmitWithResultContext(pool, ctx3, "slow-operation", func(ctx context.Context, op string) (string, error) {
		select {
		case <-time.After(1 * time.Second):
			return "completed", nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	})

	result := <-resultChan
	if result.Err != nil {
		fmt.Printf("  ✓ Operation timed out: %v\n", result.Err)
	} else {
		fmt.Printf("  ✗ Operation completed: %s\n", result.Value)
	}

	// Example 4: Multiple tasks with shared context
	fmt.Println("\nExample 4: Multiple tasks with shared cancellable context:")
	ctx4, cancel4 := context.WithCancel(context.Background())

	var completed int32
	var cancelled int32
	var mu sync.Mutex

	for i := 1; i <= 5; i++ {
		taskID := i
		wg.Add(1)
		workerpool.SubmitWithInputContext(pool, ctx4, taskID, func(ctx context.Context, id int) {
			defer wg.Done()
			select {
			case <-time.After(time.Duration(id*200) * time.Millisecond):
				mu.Lock()
				completed++
				mu.Unlock()
				fmt.Printf("  ✓ Task %d completed\n", id)
			case <-ctx.Done():
				mu.Lock()
				cancelled++
				mu.Unlock()
				fmt.Printf("  ✗ Task %d cancelled\n", id)
			}
		})
	}

	// Cancel after 500ms (should cancel tasks 3, 4, 5)
	time.Sleep(500 * time.Millisecond)
	cancel4()
	wg.Wait()

	fmt.Printf("\nSummary: %d completed, %d cancelled\n", completed, cancelled)

	// Example 5: Deadline-based task
	fmt.Println("\nExample 5: Task with deadline:")
	deadline := time.Now().Add(300 * time.Millisecond)
	ctx5, cancel5 := context.WithDeadline(context.Background(), deadline)
	defer cancel5()

	resultChan5 := workerpool.SubmitWithResultContext(pool, ctx5, 100, func(ctx context.Context, n int) (int, error) {
		for i := 0; i < 10; i++ {
			select {
			case <-ctx.Done():
				return 0, fmt.Errorf("deadline exceeded after %d iterations", i)
			default:
				time.Sleep(100 * time.Millisecond)
			}
		}
		return n * 2, nil
	})

	result5 := <-resultChan5
	if result5.Err != nil {
		fmt.Printf("  ✓ Task stopped: %v\n", result5.Err)
	} else {
		fmt.Printf("  ✗ Task completed: %d\n", result5.Value)
	}

	pool.Shutdown()
	fmt.Println()
}

// RunAllExamples runs all example scenarios
func RunAllExamples() {
	fmt.Println("╔════════════════════════════════════════════════════════╗")
	fmt.Println("║     Worker Pool - Complex Scenario Demonstrations     ║")
	fmt.Println("╚════════════════════════════════════════════════════════╝")
	fmt.Println()

	Example1_BasicUsage()
	time.Sleep(500 * time.Millisecond)

	Example2_DynamicScaling()
	time.Sleep(500 * time.Millisecond)

	Example3_RealWorldSimulation()
	time.Sleep(500 * time.Millisecond)

	Example4_BatchProcessing()
	time.Sleep(500 * time.Millisecond)

	Example5_StressTest()
	time.Sleep(500 * time.Millisecond)

	Example6_WithInputParameters()
	time.Sleep(500 * time.Millisecond)

	Example7_WithResultsAndErrors()
	time.Sleep(500 * time.Millisecond)

	Example8_WithContextSupport()

	fmt.Println("╔════════════════════════════════════════════════════════╗")
	fmt.Println("║              All Examples Completed!                  ║")
	fmt.Println("╚════════════════════════════════════════════════════════╝")
}

