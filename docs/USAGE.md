# Usage Guide

This guide shows you how to use the Go Worker Pool library in your projects.

## Installation

### Step 1: Add to your project

```bash
go get github.com/Jeromel-Pushparaj/go_worker_pool
```

### Step 2: Import in your code

```go
import workerpool "github.com/Jeromel-Pushparaj/go_worker_pool"
```

## Basic Workflow

Every worker pool follows this pattern:

1. **Create** the pool
2. **Start** workers
3. **Submit** tasks
4. **Shutdown** gracefully

```go
// 1. Create
pool := workerpool.NewWorkerPool(100)  // queue size

// 2. Start
pool.Start(5)  // number of workers

// 3. Submit
pool.Submit(func() {
    // your work here
})

// 4. Shutdown
pool.Shutdown()
```

## Common Use Cases

### Use Case 1: Processing a List of Items

```go
package main

import (
    "fmt"
    "sync"
    workerpool "github.com/Jeromel-Pushparaj/go_worker_pool"
)

func main() {
    pool := workerpool.NewWorkerPool(50)
    pool.Start(10)
    
    var wg sync.WaitGroup
    items := []string{"item1", "item2", "item3", "item4", "item5"}
    
    for _, item := range items {
        wg.Add(1)
        workerpool.SubmitWithInput(pool, item, func(i string) {
            fmt.Printf("Processing: %s\n", i)
            // Do your processing here
            wg.Done()
        })
    }
    
    wg.Wait()
    pool.Shutdown()
}
```

### Use Case 2: API Requests with Results

```go
package main

import (
    "fmt"
    workerpool "github.com/Jeromel-Pushparaj/go_worker_pool"
)

type User struct {
    ID   int
    Name string
}

func main() {
    pool := workerpool.NewWorkerPool(20)
    pool.Start(5)
    
    userIDs := []int{1, 2, 3, 4, 5}
    resultChans := make([]chan workerpool.Result[User], len(userIDs))
    
    // Submit all requests
    for i, id := range userIDs {
        resultChans[i] = workerpool.SubmitWithResult(pool, id, 
            func(userID int) (User, error) {
                // Simulate API call
                return User{ID: userID, Name: fmt.Sprintf("User%d", userID)}, nil
            })
    }
    
    // Collect all results
    for i, ch := range resultChans {
        result := <-ch
        if result.Err != nil {
            fmt.Printf("Error fetching user %d: %v\n", userIDs[i], result.Err)
        } else {
            fmt.Printf("Got user: %+v\n", result.Value)
        }
    }
    
    pool.Shutdown()
}
```

### Use Case 3: Tasks with Timeout

```go
package main

import (
    "context"
    "fmt"
    "time"
    workerpool "github.com/Jeromel-Pushparaj/go_worker_pool"
)

func main() {
    pool := workerpool.NewWorkerPool(10)
    pool.Start(3)
    
    // Create context with 5 second timeout
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    
    resultChan := workerpool.SubmitWithResultContext(pool, ctx, "data",
        func(ctx context.Context, data string) (string, error) {
            // Simulate long-running task
            select {
            case <-time.After(10 * time.Second):
                return "completed", nil
            case <-ctx.Done():
                return "", ctx.Err()  // Will timeout after 5 seconds
            }
        })
    
    result := <-resultChan
    if result.Err != nil {
        fmt.Printf("Task failed: %v\n", result.Err)
    } else {
        fmt.Printf("Task completed: %s\n", result.Value)
    }
    
    pool.Shutdown()
}
```

### Use Case 4: Dynamic Scaling Based on Load

```go
package main

import (
    "fmt"
    "sync"
    workerpool "github.com/Jeromel-Pushparaj/go_worker_pool"
)

func main() {
    pool := workerpool.NewWorkerPool(1000)
    pool.Start(5)  // Start with 5 workers
    
    var wg sync.WaitGroup
    
    // Submit initial batch
    for i := 0; i < 100; i++ {
        wg.Add(1)
        pool.Submit(func() {
            // work
            wg.Done()
        })
    }
    
    // Detect high load and scale up
    if pool.GetWorkerCount() < 20 {
        pool.AddWorkers(10)  // Add 10 more workers
        fmt.Println("Scaled up to handle load")
    }
    
    wg.Wait()
    pool.Shutdown()
}
```

## Best Practices

### 1. Always Use WaitGroup for Synchronization

```go
var wg sync.WaitGroup
wg.Add(1)
pool.Submit(func() {
    defer wg.Done()
    // your work
})
wg.Wait()  // Wait for completion
```

### 2. Handle Errors Properly

```go
resultChan := workerpool.SubmitWithResult(pool, input, fn)
result := <-resultChan
if result.Err != nil {
    log.Printf("Task failed: %v", result.Err)
    // Handle error
}
```

### 3. Use Context for Cancellation

```go
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

// Can cancel all tasks by calling cancel()
pool.SubmitWithContext(ctx, func(ctx context.Context) {
    select {
    case <-ctx.Done():
        return  // Cancelled
    default:
        // Do work
    }
})
```

### 4. Choose Appropriate Queue Size

- Small queue (10-50): Low memory, backpressure
- Medium queue (100-500): Balanced
- Large queue (1000+): High throughput, more memory

### 5. Choose Appropriate Worker Count

- CPU-bound tasks: `runtime.NumCPU()`
- I/O-bound tasks: 2-10x `runtime.NumCPU()`
- Mixed workload: Start small, scale up as needed

## Troubleshooting

### Tasks Not Executing

- Make sure you called `Start()` to launch workers
- Check if queue is full (increase queue size)

### Memory Issues

- Reduce queue size
- Reduce number of workers
- Process results immediately instead of collecting all

### Deadlocks

- Always use `defer pool.Shutdown()`
- Use WaitGroup correctly
- Don't submit tasks from within tasks without proper synchronization

## Next Steps

- Check out `examples/` directory for more examples
- Read the API documentation with `go doc`
- Run tests to see all features: `go test -v`

