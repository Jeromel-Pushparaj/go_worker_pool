# Project Structure

```
go_worker_pool/
│
├── Core Library Files (Package: workerpool)
│   ├── pool.go              # WorkerPool implementation
│   ├── tasks.go             # Task types and Executable interface
│   ├── submit.go            # Submission functions
│   └── pool_test.go         # Comprehensive tests (24 tests)
│
├── Documentation
│   ├── README.md            # Main documentation
│   ├── QUICKSTART.md        # 5-minute quick start
│   ├── USAGE.md             # Detailed usage guide
│   ├── HOW_TO_USE_IN_OTHER_PROJECTS.md  # Integration guide
│   └── PROJECT_STRUCTURE.md # This file
│
├── Examples
│   ├── basic/
│   │   └── main.go          # Basic usage examples
│   └── advanced/
│       └── main.go          # Advanced features demo
│
└── Configuration
    └── go.mod               # Go module definition
```

## File Descriptions

### Core Library Files

#### `pool.go` (145 lines)
- **Purpose**: Core WorkerPool implementation
- **Exports**:
  - `WorkerPool` struct
  - `NewWorkerPool(queueSize int) *WorkerPool`
  - `Start(numWorkers int)`
  - `Submit(fn func())`
  - `AddWorkers(count int)`
  - `GetWorkerCount() int`
  - `Shutdown()`
  - `SubmitWithContext(ctx, fn)`

#### `tasks.go` (100 lines)
- **Purpose**: All task types and interfaces
- **Exports**:
  - `Executable` interface
  - `Task` struct
  - `TaskWithInput[T]` struct
  - `TaskWithResult[T, R]` struct
  - `TaskWithContext` struct
  - `TaskWithInputContext[T]` struct
  - `TaskWithResultContext[T, R]` struct
  - `Result[R]` struct

#### `submit.go` (150 lines)
- **Purpose**: Generic submission functions
- **Exports**:
  - `SubmitWithInput[T](pool, input, fn)`
  - `SubmitWithResult[T, R](pool, input, fn)`
  - `SubmitWithInputContext[T](pool, ctx, input, fn)`
  - `SubmitWithResultContext[T, R](pool, ctx, input, fn)`

#### `pool_test.go` (720+ lines)
- **Purpose**: Comprehensive test suite
- **Contains**: 24 tests covering all features
- **Tests**:
  - Basic functionality
  - Concurrent execution
  - Dynamic scaling
  - Thread safety
  - Context cancellation
  - Timeouts
  - Error handling
  - Generic types

### Documentation Files

#### `README.md`
- Main entry point for the library
- Feature list
- Installation instructions
- Quick examples
- Full API reference

#### `QUICKSTART.md`
- Get started in 5 minutes
- Minimal examples
- Common patterns
- Cheat sheet

#### `USAGE.md`
- Detailed usage guide
- Real-world use cases
- Best practices
- Troubleshooting

#### `HOW_TO_USE_IN_OTHER_PROJECTS.md`
- Step-by-step integration guide
- GitHub setup
- Dependency management
- Real-world examples

### Examples

#### `examples/basic/main.go`
- Simple, easy-to-understand examples
- Perfect for beginners
- Covers:
  - Simple tasks
  - Tasks with input
  - Tasks with results

#### `examples/advanced/main.go`
- Complex, real-world scenarios
- All 8 examples from development
- Covers:
  - Dynamic scaling
  - Batch processing
  - Stress testing
  - Context cancellation
  - Error handling
  - Timeouts

## Package Structure

```
package workerpool

// Core Types
type WorkerPool struct { ... }
type Executable interface { ... }
type Result[R any] struct { ... }

// Task Types
type Task struct { ... }
type TaskWithInput[T any] struct { ... }
type TaskWithResult[T, R any] struct { ... }
type TaskWithContext struct { ... }
type TaskWithInputContext[T any] struct { ... }
type TaskWithResultContext[T, R any] struct { ... }

// Constructor
func NewWorkerPool(queueSize int) *WorkerPool

// Methods
func (wp *WorkerPool) Start(numWorkers int)
func (wp *WorkerPool) Submit(fn func())
func (wp *WorkerPool) SubmitWithContext(ctx, fn)
func (wp *WorkerPool) AddWorkers(count int)
func (wp *WorkerPool) GetWorkerCount() int
func (wp *WorkerPool) Shutdown()

// Generic Functions
func SubmitWithInput[T any](pool, input, fn)
func SubmitWithResult[T, R any](pool, input, fn) chan Result[R]
func SubmitWithInputContext[T any](pool, ctx, input, fn)
func SubmitWithResultContext[T, R any](pool, ctx, input, fn) chan Result[R]
```

## Usage in Other Projects

```go
import workerpool "github.com/Jeromel-Pushparaj/go_worker_pool"

pool := workerpool.NewWorkerPool(100)
pool.Start(10)
// Use the pool
pool.Shutdown()
```

## Development Workflow

1. **Make changes** to library files (pool.go, tasks.go, submit.go)
2. **Run tests**: `go test -v`
3. **Update examples** if API changed
4. **Update documentation** if needed
5. **Commit and push** to GitHub
6. **Tag version** (optional): `git tag v1.0.1`

## Testing

```bash
# Run all tests
go test -v

# Run specific test
go test -v -run TestSubmitWithResult

# Run benchmarks
go test -bench=. -benchmem

# Check coverage
go test -cover
```

## Building Examples

```bash
# Basic example
cd examples/basic && go run main.go

# Advanced example
cd examples/advanced && go run main.go
```

## File Sizes

- `pool.go`: ~145 lines
- `tasks.go`: ~100 lines
- `submit.go`: ~150 lines
- `pool_test.go`: ~720 lines
- Total library code: ~395 lines
- Total test code: ~720 lines
- Test to code ratio: 1.8:1 (excellent coverage)

## Dependencies

- Standard library only:
  - `context` - For cancellation
  - `sync` - For synchronization
  - `fmt` - For printing
- No external dependencies!

## Versioning

Follow semantic versioning:
- v1.0.0 - Initial release
- v1.1.0 - New features (backward compatible)
- v1.0.1 - Bug fixes
- v2.0.0 - Breaking changes

