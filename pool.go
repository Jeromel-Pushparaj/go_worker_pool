// Package workerpool provides a flexible, type-safe worker pool implementation
// with support for generics, context cancellation, and result handling.
package workerpool

import (
	"fmt"
	"sync"
)

// WorkerPool manages a pool of workers that process tasks from a queue.
// It supports dynamic scaling, graceful shutdown, and various task types.
type WorkerPool struct {
	taskQueue  chan Executable // Buffered channel to hold incoming tasks
	numWorkers int             // Current number of active workers
	stopChan   chan struct{}   // Channel to signal workers to stop
	wg         sync.WaitGroup  // WaitGroup to track active workers
	mu         sync.Mutex      // Mutex to protect numWorkers from race conditions
}

// NewWorkerPool creates a new worker pool with the specified queue size.
// Workers are not started automatically - call Start() to begin processing.
//
// Parameters:
//   - queueSize: The maximum number of tasks that can be queued before Submit blocks
//
// Returns:
//   - A pointer to the newly created WorkerPool
//
// Example:
//   pool := NewWorkerPool(100)
//   pool.Start(5)  // Start with 5 workers
func NewWorkerPool(queueSize int) *WorkerPool {
	wp := &WorkerPool{
		taskQueue:  make(chan Executable, queueSize),
		numWorkers: 0,
		stopChan:   make(chan struct{}),
	}
	return wp
}

// Start launches the specified number of workers to process tasks.
// Each worker runs in its own goroutine and waits for tasks from the queue.
//
// Parameters:
//   - numWorkers: The number of worker goroutines to start
//
// Example:
//   pool.Start(10)  // Start 10 concurrent workers
func (wp *WorkerPool) Start(numWorkers int) {
	for i := 0; i < numWorkers; i++ {
		wp.wg.Add(1)   // Increment WaitGroup counter
		go wp.worker() // Launch worker in a new goroutine

		wp.mu.Lock()    // Lock before modifying numWorkers
		wp.numWorkers++ // Track the number of active workers
		wp.mu.Unlock()  // Unlock after modifying
	}
}

// Submit adds a simple task to the queue for workers to process.
// If the queue is full, this will block until space is available.
//
// Parameters:
//   - fn: A function with no parameters or return values
//
// Example:
//   pool.Submit(func() {
//       fmt.Println("Processing task")
//   })
func (wp *WorkerPool) Submit(fn func()) {
	task := Task{Fn: fn}
	wp.taskQueue <- task
}

// AddWorkers dynamically adds more workers to the pool while it's running.
// This allows scaling up the pool to handle more concurrent tasks.
//
// Parameters:
//   - count: The number of additional workers to add
//
// Example:
//   pool.AddWorkers(5)  // Add 5 more workers to the pool
func (wp *WorkerPool) AddWorkers(count int) {
	for i := 0; i < count; i++ {
		wp.wg.Add(1)   // Increment WaitGroup counter
		go wp.worker() // Launch worker in a new goroutine

		wp.mu.Lock()    // Lock before modifying numWorkers
		wp.numWorkers++ // Track the number of active workers
		wp.mu.Unlock()  // Unlock after modifying
	}

	// Read numWorkers safely for printing
	wp.mu.Lock()
	total := wp.numWorkers
	wp.mu.Unlock()
	fmt.Printf("Added %d workers (total: %d)\n", count, total)
}

// GetWorkerCount returns the current number of active workers.
// This method is thread-safe and can be called from any goroutine.
//
// Returns:
//   - The current number of active workers
//
// Example:
//   count := pool.GetWorkerCount()
//   fmt.Printf("Active workers: %d\n", count)
func (wp *WorkerPool) GetWorkerCount() int {
	wp.mu.Lock()
	defer wp.mu.Unlock()
	return wp.numWorkers
}

// Shutdown gracefully stops all workers.
// It closes the stop channel to signal workers to exit,
// then waits for all workers to finish their current tasks.
//
// Example:
//   pool.Shutdown()  // Wait for all workers to stop
func (wp *WorkerPool) Shutdown() {
	close(wp.stopChan)     // Signal all workers to stop
	wp.wg.Wait()           // Wait for all workers to finish
	fmt.Println("All workers stopped")
}

// worker is the main worker loop that processes tasks from the queue.
// It runs in a goroutine and listens on two channels:
// 1. taskQueue - to receive and execute tasks
// 2. stopChan - to receive shutdown signal and exit
func (wp *WorkerPool) worker() {
	defer wp.wg.Done() // Decrement WaitGroup counter when worker exits
	for {
		select {
		case task := <-wp.taskQueue:
			// Task received from queue, execute it
			task.Execute()
		case <-wp.stopChan:
			// Stop signal received, exit the worker
			return
		}
	}
}

