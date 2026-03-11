# How to Use This Library in Your Other Projects

This guide shows you how to use the Go Worker Pool library across all your Go projects.

## Step 1: Publish to GitHub (One-time setup)

### Option A: Already on GitHub

If your code is already on GitHub at `github.com/Jeromel-Pushparaj/go_worker_pool`, you're done! Skip to Step 2.

### Option B: Push to GitHub

```bash
cd /Users/jeromelp/work/go_worker_pool

# Initialize git (if not already done)
git init

# Add all files
git add .

# Commit
git commit -m "Initial commit: Go Worker Pool library"

# Add remote (replace with your GitHub repo URL)
git remote add origin https://github.com/Jeromel-Pushparaj/go_worker_pool.git

# Push
git push -u origin main
```

## Step 2: Use in Any Project

### Create a New Project

```bash
# Create new project directory
mkdir my-new-project
cd my-new-project

# Initialize Go module
go mod init github.com/yourusername/my-new-project

# Get the worker pool library
go get github.com/Jeromel-Pushparaj/go_worker_pool
```

### Use in Your Code

Create `main.go`:

```go
package main

import (
    "fmt"
    "sync"
    workerpool "github.com/Jeromel-Pushparaj/go_worker_pool"
)

func main() {
    // Create and use the worker pool
    pool := workerpool.NewWorkerPool(100)
    pool.Start(10)
    
    var wg sync.WaitGroup
    
    // Example: Process 100 tasks
    for i := 1; i <= 100; i++ {
        wg.Add(1)
        taskID := i
        pool.Submit(func() {
            fmt.Printf("Processing task %d\n", taskID)
            wg.Done()
        })
    }
    
    wg.Wait()
    pool.Shutdown()
}
```

Run it:
```bash
go run main.go
```

## Step 3: Update the Library

When you make changes to the worker pool library:

```bash
# In the worker pool repo
cd /Users/jeromelp/work/go_worker_pool
git add .
git commit -m "Add new feature"
git push

# Tag a version (optional but recommended)
git tag v1.0.0
git push --tags
```

In your project, update to the latest version:

```bash
# In your project
go get -u github.com/Jeromel-Pushparaj/go_worker_pool
```

## Real-World Example: Web Scraper

```go
package main

import (
    "context"
    "fmt"
    "time"
    workerpool "github.com/Jeromel-Pushparaj/go_worker_pool"
)

type ScrapeResult struct {
    URL  string
    Data string
}

func main() {
    pool := workerpool.NewWorkerPool(100)
    pool.Start(20)  // 20 concurrent scrapers
    
    urls := []string{
        "https://example.com/page1",
        "https://example.com/page2",
        "https://example.com/page3",
        // ... more URLs
    }
    
    resultChans := make([]chan workerpool.Result[ScrapeResult], len(urls))
    
    // Submit all scraping tasks
    for i, url := range urls {
        ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
        defer cancel()
        
        resultChans[i] = workerpool.SubmitWithResultContext(pool, ctx, url,
            func(ctx context.Context, url string) (ScrapeResult, error) {
                // Your scraping logic here
                select {
                case <-ctx.Done():
                    return ScrapeResult{}, ctx.Err()
                default:
                    // Simulate scraping
                    return ScrapeResult{URL: url, Data: "scraped data"}, nil
                }
            })
    }
    
    // Collect results
    for i, ch := range resultChans {
        result := <-ch
        if result.Err != nil {
            fmt.Printf("Failed to scrape %s: %v\n", urls[i], result.Err)
        } else {
            fmt.Printf("Scraped %s: %s\n", result.Value.URL, result.Value.Data)
        }
    }
    
    pool.Shutdown()
}
```

## Real-World Example: Batch Image Processing

```go
package main

import (
    "fmt"
    "sync"
    workerpool "github.com/Jeromel-Pushparaj/go_worker_pool"
)

func main() {
    pool := workerpool.NewWorkerPool(50)
    pool.Start(10)  // 10 concurrent processors
    
    var wg sync.WaitGroup
    imageFiles := []string{"img1.jpg", "img2.jpg", "img3.jpg"}
    
    for _, file := range imageFiles {
        wg.Add(1)
        workerpool.SubmitWithInput(pool, file, func(filename string) {
            defer wg.Done()
            fmt.Printf("Processing image: %s\n", filename)
            // Your image processing logic here
            // e.g., resize, compress, apply filters
        })
    }
    
    wg.Wait()
    pool.Shutdown()
    fmt.Println("All images processed!")
}
```

## Tips for Using Across Projects

### 1. Create a Wrapper (Optional)

For consistent usage across projects, create a wrapper:

```go
// pkg/workers/pool.go
package workers

import workerpool "github.com/Jeromel-Pushparaj/go_worker_pool"

func NewDefaultPool() *workerpool.WorkerPool {
    pool := workerpool.NewWorkerPool(100)
    pool.Start(10)
    return pool
}
```

### 2. Use in Multiple Packages

```go
// In any package
import workerpool "github.com/Jeromel-Pushparaj/go_worker_pool"

func ProcessData(pool *workerpool.WorkerPool, data []string) {
    // Use the pool
}
```

### 3. Dependency Management

Your `go.mod` will automatically track the version:

```
module github.com/yourusername/your-project

go 1.21

require github.com/Jeromel-Pushparaj/go_worker_pool v1.0.0
```

## Troubleshooting

### "Cannot find module"

```bash
go get github.com/Jeromel-Pushparaj/go_worker_pool
go mod tidy
```

### "Version not found"

Make sure the library is pushed to GitHub and publicly accessible.

### Import Issues

Always use the full import path:
```go
import workerpool "github.com/Jeromel-Pushparaj/go_worker_pool"
```

## Summary

1. ✅ Library is at: `github.com/Jeromel-Pushparaj/go_worker_pool`
2. ✅ Install with: `go get github.com/Jeromel-Pushparaj/go_worker_pool`
3. ✅ Import with: `import workerpool "github.com/Jeromel-Pushparaj/go_worker_pool"`
4. ✅ Use anywhere in your Go projects!

Happy coding! 🚀

