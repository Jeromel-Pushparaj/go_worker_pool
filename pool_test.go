package workerpool

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestBasicWorkerPool tests basic pool creation and task execution
func TestBasicWorkerPool(t *testing.T) {
	pool := NewWorkerPool(10)
	pool.Start(2)

	// Counter to track task execution
	var counter int32
	var wg sync.WaitGroup

	// Submit 5 tasks
	for i := 0; i < 5; i++ {
		wg.Add(1)
		pool.Submit(func() {
			atomic.AddInt32(&counter, 1)
			wg.Done()
		})
	}

	// Wait for all tasks to complete
	wg.Wait()

	// Verify all tasks executed
	if counter != 5 {
		t.Errorf("Expected 5 tasks to execute, got %d", counter)
	}

	pool.Shutdown()
}

// TestWorkerCount tests that GetWorkerCount returns accurate count
func TestWorkerCount(t *testing.T) {
	pool := NewWorkerPool(10)

	// Initially 0 workers
	if count := pool.GetWorkerCount(); count != 0 {
		t.Errorf("Expected 0 workers initially, got %d", count)
	}

	// Start 3 workers
	pool.Start(3)
	if count := pool.GetWorkerCount(); count != 3 {
		t.Errorf("Expected 3 workers after Start(3), got %d", count)
	}

	// Add 2 more workers
	pool.AddWorkers(2)
	if count := pool.GetWorkerCount(); count != 5 {
		t.Errorf("Expected 5 workers after AddWorkers(2), got %d", count)
	}

	pool.Shutdown()
}

// TestConcurrentExecution tests that multiple workers run concurrently
func TestConcurrentExecution(t *testing.T) {
	pool := NewWorkerPool(10)
	pool.Start(3)

	// Track concurrent execution
	var activeCount int32
	var maxConcurrent int32
	var mu sync.Mutex

	var wg sync.WaitGroup

	// Submit 6 tasks that run for 100ms each
	for i := 0; i < 6; i++ {
		wg.Add(1)
		pool.Submit(func() {
			// Increment active count
			current := atomic.AddInt32(&activeCount, 1)

			// Track max concurrent
			mu.Lock()
			if current > maxConcurrent {
				maxConcurrent = current
			}
			mu.Unlock()

			// Simulate work
			time.Sleep(100 * time.Millisecond)

			// Decrement active count
			atomic.AddInt32(&activeCount, -1)
			wg.Done()
		})
	}

	wg.Wait()

	// With 3 workers, we should see at least 3 concurrent tasks
	if maxConcurrent < 3 {
		t.Errorf("Expected at least 3 concurrent tasks, got %d", maxConcurrent)
	}

	pool.Shutdown()
}

// TestDynamicScaling tests adding workers while pool is running
func TestDynamicScaling(t *testing.T) {
	pool := NewWorkerPool(20)
	pool.Start(2)

	var counter int32
	var wg sync.WaitGroup

	// Submit 10 tasks
	for i := 0; i < 10; i++ {
		wg.Add(1)
		pool.Submit(func() {
			time.Sleep(50 * time.Millisecond)
			atomic.AddInt32(&counter, 1)
			wg.Done()
		})
	}

	// Add more workers while tasks are running
	time.Sleep(25 * time.Millisecond)
	pool.AddWorkers(3)

	// Verify worker count
	if count := pool.GetWorkerCount(); count != 5 {
		t.Errorf("Expected 5 workers after adding, got %d", count)
	}

	wg.Wait()

	// Verify all tasks completed
	if counter != 10 {
		t.Errorf("Expected 10 tasks to complete, got %d", counter)
	}

	pool.Shutdown()
}

// TestShutdown tests graceful shutdown
func TestShutdown(t *testing.T) {
	pool := NewWorkerPool(10)
	pool.Start(3)

	var counter int32
	var wg sync.WaitGroup

	// Submit tasks
	for i := 0; i < 5; i++ {
		wg.Add(1)
		pool.Submit(func() {
			time.Sleep(50 * time.Millisecond)
			atomic.AddInt32(&counter, 1)
			wg.Done()
		})
	}

	// Wait for tasks to complete
	wg.Wait()

	// Shutdown should wait for all workers to finish
	pool.Shutdown()

	// All tasks should have completed
	if counter != 5 {
		t.Errorf("Expected 5 tasks to complete before shutdown, got %d", counter)
	}
}

// TestThreadSafety tests concurrent access to worker pool
func TestThreadSafety(t *testing.T) {
	pool := NewWorkerPool(100)
	pool.Start(5)

	var wg sync.WaitGroup

	// Multiple goroutines adding workers simultaneously
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			pool.AddWorkers(2)
		}()
	}

	wg.Wait()

	// Should have 5 initial + (5 * 2) added = 15 workers
	if count := pool.GetWorkerCount(); count != 15 {
		t.Errorf("Expected 15 workers, got %d", count)
	}

	pool.Shutdown()
}

// TestQueueCapacity tests that queue handles capacity correctly
func TestQueueCapacity(t *testing.T) {
	pool := NewWorkerPool(5) // Small queue
	pool.Start(1)            // Single worker

	var counter int32
	var wg sync.WaitGroup

	// Submit tasks equal to queue size
	for i := 0; i < 5; i++ {
		wg.Add(1)
		pool.Submit(func() {
			time.Sleep(10 * time.Millisecond)
			atomic.AddInt32(&counter, 1)
			wg.Done()
		})
	}

	wg.Wait()

	if counter != 5 {
		t.Errorf("Expected 5 tasks to complete, got %d", counter)
	}

	pool.Shutdown()
}

// TestMultipleSubmitters tests multiple goroutines submitting tasks
func TestMultipleSubmitters(t *testing.T) {
	pool := NewWorkerPool(50)
	pool.Start(5)

	var counter int32
	var wg sync.WaitGroup

	// 10 goroutines each submitting 10 tasks
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				pool.Submit(func() {
					atomic.AddInt32(&counter, 1)
				})
			}
		}()
	}

	wg.Wait()
	time.Sleep(100 * time.Millisecond) // Let tasks complete

	// Should have executed 100 tasks
	if counter != 100 {
		t.Errorf("Expected 100 tasks to execute, got %d", counter)
	}

	pool.Shutdown()
}

// TestNoWorkers tests submitting tasks with no workers (edge case)
func TestNoWorkers(t *testing.T) {
	pool := NewWorkerPool(10)
	// Don't start any workers

	if count := pool.GetWorkerCount(); count != 0 {
		t.Errorf("Expected 0 workers, got %d", count)
	}

	// Submit a task (it will sit in queue)
	submitted := make(chan bool)
	go func() {
		pool.Submit(func() {
			// This should not execute
		})
		submitted <- true
	}()

	// Task should be submitted (not blocked)
	select {
	case <-submitted:
		// Good, submission didn't block
	case <-time.After(100 * time.Millisecond):
		t.Error("Submit blocked when it shouldn't")
	}

	pool.Shutdown()
}

// TestSubmitWithInput tests the new generic input parameter functionality
func TestSubmitWithInput(t *testing.T) {
	pool := NewWorkerPool(10)
	pool.Start(3)

	var wg sync.WaitGroup
	var results []int
	var mu sync.Mutex

	// Submit tasks with integer inputs
	for i := 1; i <= 5; i++ {
		wg.Add(1)
		SubmitWithInput(pool, i, func(n int) {
			result := n * 2
			mu.Lock()
			results = append(results, result)
			mu.Unlock()
			wg.Done()
		})
	}

	wg.Wait()

	// Verify all tasks executed
	if len(results) != 5 {
		t.Errorf("Expected 5 results, got %d", len(results))
	}

	// Verify results contain expected values (order may vary)
	expected := map[int]bool{2: true, 4: true, 6: true, 8: true, 10: true}
	for _, r := range results {
		if !expected[r] {
			t.Errorf("Unexpected result: %d", r)
		}
	}

	pool.Shutdown()
}

// TestSubmitWithInputString tests SubmitWithInput with string type
func TestSubmitWithInputString(t *testing.T) {
	pool := NewWorkerPool(10)
	pool.Start(2)

	var wg sync.WaitGroup
	var results []string
	var mu sync.Mutex

	inputs := []string{"hello", "world", "test"}
	for _, str := range inputs {
		wg.Add(1)
		SubmitWithInput(pool, str, func(s string) {
			mu.Lock()
			results = append(results, s)
			mu.Unlock()
			wg.Done()
		})
	}

	wg.Wait()

	if len(results) != 3 {
		t.Errorf("Expected 3 results, got %d", len(results))
	}

	pool.Shutdown()
}

// TestSubmitWithInputStruct tests SubmitWithInput with custom struct
func TestSubmitWithInputStruct(t *testing.T) {
	type TestData struct {
		ID    int
		Value string
	}

	pool := NewWorkerPool(10)
	pool.Start(2)

	var wg sync.WaitGroup
	var processedIDs []int
	var mu sync.Mutex

	data := []TestData{
		{ID: 1, Value: "first"},
		{ID: 2, Value: "second"},
		{ID: 3, Value: "third"},
	}

	for _, d := range data {
		wg.Add(1)
		SubmitWithInput(pool, d, func(td TestData) {
			mu.Lock()
			processedIDs = append(processedIDs, td.ID)
			mu.Unlock()
			wg.Done()
		})
	}

	wg.Wait()

	if len(processedIDs) != 3 {
		t.Errorf("Expected 3 processed items, got %d", len(processedIDs))
	}

	pool.Shutdown()
}

// TestSubmitWithResult tests tasks that return results
func TestSubmitWithResult(t *testing.T) {
	pool := NewWorkerPool(10)
	pool.Start(3)

	// Test 1: Simple integer calculation
	resultChan := SubmitWithResult(pool, 5, func(n int) (int, error) {
		return n * 2, nil
	})

	result := <-resultChan
	if result.Err != nil {
		t.Errorf("Expected no error, got %v", result.Err)
	}
	if result.Value != 10 {
		t.Errorf("Expected 10, got %d", result.Value)
	}

	pool.Shutdown()
}

// TestSubmitWithResultError tests error handling in results
func TestSubmitWithResultError(t *testing.T) {
	pool := NewWorkerPool(10)
	pool.Start(2)

	// Test with error
	resultChan := SubmitWithResult(pool, 0, func(n int) (int, error) {
		if n == 0 {
			return 0, fmt.Errorf("cannot process zero")
		}
		return n * 2, nil
	})

	result := <-resultChan
	if result.Err == nil {
		t.Error("Expected error, got nil")
	}
	if result.Err.Error() != "cannot process zero" {
		t.Errorf("Expected 'cannot process zero', got %v", result.Err)
	}

	pool.Shutdown()
}

// TestSubmitWithResultMultiple tests multiple concurrent result tasks
func TestSubmitWithResultMultiple(t *testing.T) {
	pool := NewWorkerPool(20)
	pool.Start(5)

	// Submit multiple tasks and collect results
	type job struct {
		input  int
		result chan Result[int]
	}

	jobs := make([]job, 10)
	for i := 0; i < 10; i++ {
		jobs[i] = job{
			input:  i + 1,
			result: SubmitWithResult(pool, i+1, func(n int) (int, error) {
				time.Sleep(50 * time.Millisecond)
				return n * n, nil
			}),
		}
	}

	// Collect all results
	for i, j := range jobs {
		result := <-j.result
		if result.Err != nil {
			t.Errorf("Job %d: unexpected error: %v", i, result.Err)
		}
		expected := (i + 1) * (i + 1)
		if result.Value != expected {
			t.Errorf("Job %d: expected %d, got %d", i, expected, result.Value)
		}
	}

	pool.Shutdown()
}

// TestSubmitWithResultString tests result tasks with string types
func TestSubmitWithResultString(t *testing.T) {
	pool := NewWorkerPool(10)
	pool.Start(2)

	resultChan := SubmitWithResult(pool, "hello", func(s string) (string, error) {
		return s + " world", nil
	})

	result := <-resultChan
	if result.Err != nil {
		t.Errorf("Expected no error, got %v", result.Err)
	}
	if result.Value != "hello world" {
		t.Errorf("Expected 'hello world', got '%s'", result.Value)
	}

	pool.Shutdown()
}

// TestSubmitWithResultStruct tests result tasks with custom struct types
func TestSubmitWithResultStruct(t *testing.T) {
	type Input struct {
		A int
		B int
	}
	type Output struct {
		Sum     int
		Product int
	}

	pool := NewWorkerPool(10)
	pool.Start(2)

	input := Input{A: 5, B: 3}
	resultChan := SubmitWithResult(pool, input, func(in Input) (Output, error) {
		return Output{
			Sum:     in.A + in.B,
			Product: in.A * in.B,
		}, nil
	})

	result := <-resultChan
	if result.Err != nil {
		t.Errorf("Expected no error, got %v", result.Err)
	}
	if result.Value.Sum != 8 {
		t.Errorf("Expected sum 8, got %d", result.Value.Sum)
	}
	if result.Value.Product != 15 {
		t.Errorf("Expected product 15, got %d", result.Value.Product)
	}

	pool.Shutdown()
}

// TestSubmitWithContext tests basic context support
func TestSubmitWithContext(t *testing.T) {
	pool := NewWorkerPool(10)
	pool.Start(2)

	var executed int32
	var wg sync.WaitGroup

	ctx := context.Background()
	wg.Add(1)
	pool.SubmitWithContext(ctx, func(ctx context.Context) {
		atomic.AddInt32(&executed, 1)
		wg.Done()
	})

	wg.Wait()

	if executed != 1 {
		t.Errorf("Expected task to execute, got %d executions", executed)
	}

	pool.Shutdown()
}

// TestSubmitWithContextCancellation tests context cancellation
func TestSubmitWithContextCancellation(t *testing.T) {
	pool := NewWorkerPool(10)
	pool.Start(2)

	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	var cancelled int32

	wg.Add(1)
	pool.SubmitWithContext(ctx, func(ctx context.Context) {
		defer wg.Done()
		select {
		case <-time.After(2 * time.Second):
			// Should not reach here
		case <-ctx.Done():
			atomic.AddInt32(&cancelled, 1)
		}
	})

	// Cancel immediately
	cancel()
	wg.Wait()

	if cancelled != 1 {
		t.Errorf("Expected task to be cancelled, got %d cancellations", cancelled)
	}

	pool.Shutdown()
}

// TestSubmitWithContextTimeout tests context timeout
func TestSubmitWithContextTimeout(t *testing.T) {
	pool := NewWorkerPool(10)
	pool.Start(2)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	var wg sync.WaitGroup
	var timedOut int32

	wg.Add(1)
	pool.SubmitWithContext(ctx, func(ctx context.Context) {
		defer wg.Done()
		select {
		case <-time.After(1 * time.Second):
			// Should not reach here
		case <-ctx.Done():
			if ctx.Err() == context.DeadlineExceeded {
				atomic.AddInt32(&timedOut, 1)
			}
		}
	})

	wg.Wait()

	if timedOut != 1 {
		t.Errorf("Expected task to timeout, got %d timeouts", timedOut)
	}

	pool.Shutdown()
}

// TestSubmitWithInputContext tests input with context
func TestSubmitWithInputContext(t *testing.T) {
	pool := NewWorkerPool(10)
	pool.Start(2)

	ctx := context.Background()
	var wg sync.WaitGroup
	var result int32

	wg.Add(1)
	SubmitWithInputContext(pool, ctx, 5, func(ctx context.Context, n int) {
		atomic.AddInt32(&result, int32(n*2))
		wg.Done()
	})

	wg.Wait()

	if result != 10 {
		t.Errorf("Expected result 10, got %d", result)
	}

	pool.Shutdown()
}

// TestSubmitWithResultContext tests result with context
func TestSubmitWithResultContext(t *testing.T) {
	pool := NewWorkerPool(10)
	pool.Start(2)

	ctx := context.Background()
	resultChan := SubmitWithResultContext(pool, ctx, 7, func(ctx context.Context, n int) (int, error) {
		return n * 3, nil
	})

	result := <-resultChan
	if result.Err != nil {
		t.Errorf("Expected no error, got %v", result.Err)
	}
	if result.Value != 21 {
		t.Errorf("Expected 21, got %d", result.Value)
	}

	pool.Shutdown()
}

// TestSubmitWithResultContextCancellation tests cancellation with results
func TestSubmitWithResultContextCancellation(t *testing.T) {
	pool := NewWorkerPool(10)
	pool.Start(2)

	ctx, cancel := context.WithCancel(context.Background())

	resultChan := SubmitWithResultContext(pool, ctx, 5, func(ctx context.Context, n int) (int, error) {
		select {
		case <-time.After(2 * time.Second):
			return n * 2, nil
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	})

	// Cancel immediately
	cancel()

	result := <-resultChan
	if result.Err != context.Canceled {
		t.Errorf("Expected context.Canceled error, got %v", result.Err)
	}

	pool.Shutdown()
}

// TestSubmitWithResultContextTimeout tests timeout with results
func TestSubmitWithResultContextTimeout(t *testing.T) {
	pool := NewWorkerPool(10)
	pool.Start(2)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	resultChan := SubmitWithResultContext(pool, ctx, 5, func(ctx context.Context, n int) (int, error) {
		select {
		case <-time.After(1 * time.Second):
			return n * 2, nil
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	})

	result := <-resultChan
	if result.Err != context.DeadlineExceeded {
		t.Errorf("Expected context.DeadlineExceeded error, got %v", result.Err)
	}

	pool.Shutdown()
}

// BenchmarkWorkerPool benchmarks task submission and execution
func BenchmarkWorkerPool(b *testing.B) {
	pool := NewWorkerPool(1000)
	pool.Start(10)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var wg sync.WaitGroup
		wg.Add(1)
		pool.Submit(func() {
			// Minimal work
			_ = 1 + 1
			wg.Done()
		})
		wg.Wait()
	}

	pool.Shutdown()
}

