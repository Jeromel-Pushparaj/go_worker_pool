# Quick Start Guide

Get started with Go Worker Pool in 5 minutes!

## Installation

```bash
go get github.com/Jeromel-Pushparaj/go_worker_pool
```

## Your First Worker Pool

Create a file `main.go`:

```go
package main

import (
    "fmt"
    workerpool "github.com/Jeromel-Pushparaj/go_worker_pool"
)

func main() {
    // Create pool with queue size 10
    pool := workerpool.NewWorkerPool(10)
    
    // Start 3 workers
    pool.Start(3)
    
    // Submit a task
    pool.Submit(func() {
        fmt.Println("Hello from worker pool!")
    })
    
    // Shutdown gracefully
    pool.Shutdown()
}
```

Run it:
```bash
go run main.go
```

## Common Patterns

### Pattern 1: Process Multiple Items

```go
import (
    "sync"
    workerpool "github.com/Jeromel-Pushparaj/go_worker_pool"
)

pool := workerpool.NewWorkerPool(50)
pool.Start(10)

var wg sync.WaitGroup
items := []int{1, 2, 3, 4, 5}

for _, item := range items {
    wg.Add(1)
    workerpool.SubmitWithInput(pool, item, func(n int) {
        // Process item
        wg.Done()
    })
}

wg.Wait()
pool.Shutdown()
```

### Pattern 2: Get Results Back

```go
pool := workerpool.NewWorkerPool(10)
pool.Start(5)

resultChan := workerpool.SubmitWithResult(pool, 10, func(n int) (int, error) {
    return n * 2, nil
})

result := <-resultChan
if result.Err != nil {
    // Handle error
} else {
    fmt.Println(result.Value)  // 20
}

pool.Shutdown()
```

### Pattern 3: Add Timeout

```go
import (
    "context"
    "time"
    workerpool "github.com/Jeromel-Pushparaj/go_worker_pool"
)

pool := workerpool.NewWorkerPool(10)
pool.Start(3)

ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

pool.SubmitWithContext(ctx, func(ctx context.Context) {
    select {
    case <-ctx.Done():
        fmt.Println("Timeout!")
    default:
        // Do work
    }
})

pool.Shutdown()
```

## Cheat Sheet

| Task Type | Function | Use When |
|-----------|----------|----------|
| Simple | `pool.Submit(fn)` | No input/output needed |
| With Input | `SubmitWithInput(pool, input, fn)` | Need to pass data |
| With Result | `SubmitWithResult(pool, input, fn)` | Need return value |
| With Context | `pool.SubmitWithContext(ctx, fn)` | Need cancellation |
| Full Featured | `SubmitWithResultContext(pool, ctx, input, fn)` | Need everything |

## Next Steps

- Read [USAGE.md](USAGE.md) for detailed examples
- Check [README.md](README.md) for full API reference
- Explore `examples/` directory for real-world scenarios

## Need Help?

- Run examples: `cd examples/basic && go run main.go`
- Run tests: `go test -v`
- Check documentation: `go doc github.com/Jeromel-Pushparaj/go_worker_pool`

