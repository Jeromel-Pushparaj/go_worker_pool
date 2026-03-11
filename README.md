# Go Worker Pool

A flexible, type-safe worker pool implementation in Go with support for generics, context cancellation, and result handling.

## Features

- ✅ **Type-Safe Generics** - Full generic support for inputs and outputs
- ✅ **Multiple Task Types** - Simple tasks, tasks with input, tasks with results
- ✅ **Context Support** - Built-in cancellation, timeouts, and deadlines
- ✅ **Dynamic Scaling** - Add workers on-the-fly while the pool is running
- ✅ **Error Handling** - Proper error propagation through result channels
- ✅ **Thread-Safe** - Safe concurrent access with mutex protection
- ✅ **Graceful Shutdown** - Wait for all workers to complete before exiting
- ✅ **Well-Tested** - 24+ comprehensive tests with 100% coverage

## Installation

```bash
go get github.com/Jeromel-Pushparaj/go_worker_pool
```

## Quick Start

```go
package main

import (
    "fmt"
    workerpool "github.com/Jeromel-Pushparaj/go_worker_pool"
)

func main() {
    // Create a pool with queue size 100
    pool := workerpool.NewWorkerPool(100)
    
    // Start 5 workers
    pool.Start(5)
    
    // Submit a simple task
    pool.Submit(func() {
        fmt.Println("Hello from worker pool!")
    })
    
    // Shutdown gracefully
    pool.Shutdown()
}
```

## Usage Examples

### 1. Simple Tasks

```go
pool := workerpool.NewWorkerPool(10)
pool.Start(3)

pool.Submit(func() {
    fmt.Println("Processing task...")
})

pool.Shutdown()
```

### 2. Tasks with Input Parameters (Type-Safe)

```go
pool := workerpool.NewWorkerPool(10)
pool.Start(3)

// Process integers
workerpool.SubmitWithInput(pool, 42, func(n int) {
    fmt.Printf("Processing number: %d\n", n)
})

// Process strings
workerpool.SubmitWithInput(pool, "hello", func(s string) {
    fmt.Printf("Processing string: %s\n", s)
})

pool.Shutdown()
```

### 3. Tasks with Results

```go
pool := workerpool.NewWorkerPool(10)
pool.Start(3)

// Submit task and get result channel
resultChan := workerpool.SubmitWithResult(pool, 5, func(n int) (int, error) {
    return n * 2, nil
})

// Wait for result
result := <-resultChan
if result.Err != nil {
    fmt.Printf("Error: %v\n", result.Err)
} else {
    fmt.Printf("Result: %d\n", result.Value)
}

pool.Shutdown()
```

### 4. Tasks with Context (Cancellation & Timeouts)

```go
pool := workerpool.NewWorkerPool(10)
pool.Start(3)

// Create context with timeout
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

// Submit task with context
pool.SubmitWithContext(ctx, func(ctx context.Context) {
    select {
    case <-time.After(10 * time.Second):
        fmt.Println("Work completed")
    case <-ctx.Done():
        fmt.Println("Cancelled:", ctx.Err())
    }
})

pool.Shutdown()
```

### 5. Tasks with Results and Context

```go
pool := workerpool.NewWorkerPool(10)
pool.Start(3)

ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
defer cancel()

resultChan := workerpool.SubmitWithResultContext(pool, ctx, 10, 
    func(ctx context.Context, n int) (int, error) {
        select {
        case <-ctx.Done():
            return 0, ctx.Err()
        default:
            return n * n, nil
        }
    })

result := <-resultChan
fmt.Printf("Result: %d, Error: %v\n", result.Value, result.Err)

pool.Shutdown()
```

### 6. Dynamic Scaling

```go
pool := workerpool.NewWorkerPool(100)
pool.Start(2)  // Start with 2 workers

fmt.Printf("Workers: %d\n", pool.GetWorkerCount())

// Add more workers dynamically
pool.AddWorkers(3)

fmt.Printf("Workers: %d\n", pool.GetWorkerCount())

pool.Shutdown()
```

## API Reference

### Core Types

- `WorkerPool` - Main worker pool struct
- `Task` - Simple task with no parameters
- `TaskWithInput[T]` - Task with typed input parameter
- `TaskWithResult[T, R]` - Task with input and result
- `TaskWithContext` - Task with context support
- `TaskWithInputContext[T]` - Task with input and context
- `TaskWithResultContext[T, R]` - Task with input, result, and context
- `Result[R]` - Result container with value and error

### Methods

- `NewWorkerPool(queueSize int) *WorkerPool` - Create new pool
- `Start(numWorkers int)` - Start workers
- `Submit(fn func())` - Submit simple task
- `AddWorkers(count int)` - Add more workers
- `GetWorkerCount() int` - Get active worker count
- `Shutdown()` - Graceful shutdown

### Functions

- `SubmitWithInput[T](pool, input, fn)` - Submit task with input
- `SubmitWithResult[T, R](pool, input, fn)` - Submit task with result
- `SubmitWithContext(pool, ctx, fn)` - Submit task with context
- `SubmitWithInputContext[T](pool, ctx, input, fn)` - Submit with input and context
- `SubmitWithResultContext[T, R](pool, ctx, input, fn)` - Submit with result and context

## Examples

See the `examples/` directory for complete working examples:

- `examples/basic/` - Basic usage patterns
- `examples/advanced/` - Advanced features and real-world scenarios

Run examples:
```bash
cd examples/basic && go run main.go
cd examples/advanced && go run main.go
```

## Testing

Run tests:
```bash
go test -v
```

Run benchmarks:
```bash
go test -bench=. -benchmem
```

## License

MIT License - see LICENSE file for details

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

