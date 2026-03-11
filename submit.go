// Package workerpool provides a flexible, type-safe worker pool implementation
// with support for generics, context cancellation, and result handling.
package workerpool

import "context"

// SubmitWithInput adds a task with input parameter to the queue.
// Uses generics to provide type-safe input handling.
// If the queue is full, this will block until space is available.
// Note: This is a standalone function because Go doesn't support generic methods.
//
// Type Parameters:
//   - T: The type of the input parameter
//
// Parameters:
//   - wp: The WorkerPool to submit the task to
//   - input: The input value to pass to the task function
//   - fn: A function that takes input of type T
//
// Example:
//   SubmitWithInput(pool, "hello", func(s string) {
//       fmt.Println("Processing:", s)
//   })
func SubmitWithInput[T any](wp *WorkerPool, input T, fn func(T)) {
	task := TaskWithInput[T]{
		Input: input,
		Fn:    fn,
	}
	wp.taskQueue <- task
}

// SubmitWithResult adds a task with input and output to the queue.
// Returns a channel that will receive the result when the task completes.
// Uses generics to provide type-safe input and output handling.
// If the queue is full, this will block until space is available.
//
// Type Parameters:
//   - T: The type of the input parameter
//   - R: The type of the return value
//
// Parameters:
//   - wp: The WorkerPool to submit the task to
//   - input: The input value to pass to the task function
//   - fn: A function that takes input of type T and returns (R, error)
//
// Returns:
//   - A channel that will receive the Result[R] when the task completes
//
// Example:
//   resultChan := SubmitWithResult(pool, 5, func(n int) (int, error) {
//       return n * 2, nil
//   })
//   result := <-resultChan
//   if result.Err != nil {
//       // handle error
//   }
//   fmt.Println(result.Value)
func SubmitWithResult[T, R any](wp *WorkerPool, input T, fn func(T) (R, error)) chan Result[R] {
	resultChan := make(chan Result[R], 1) // Buffered to prevent blocking
	task := TaskWithResult[T, R]{
		Input:      input,
		Fn:         fn,
		ResultChan: resultChan,
	}
	wp.taskQueue <- task
	return resultChan
}

// SubmitWithContext adds a simple task with context support to the queue.
// The context can be used for cancellation, timeouts, and deadlines.
// If the queue is full, this will block until space is available.
//
// Parameters:
//   - ctx: The context for cancellation and timeout control
//   - fn: A function that receives the context
//
// Example:
//   ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
//   defer cancel()
//   pool.SubmitWithContext(ctx, func(ctx context.Context) {
//       select {
//       case <-time.After(10 * time.Second):
//           fmt.Println("Work done")
//       case <-ctx.Done():
//           fmt.Println("Cancelled:", ctx.Err())
//       }
//   })
func (wp *WorkerPool) SubmitWithContext(ctx context.Context, fn func(context.Context)) {
	task := TaskWithContext{
		Ctx: ctx,
		Fn:  fn,
	}
	wp.taskQueue <- task
}

// SubmitWithInputContext adds a task with input and context support to the queue.
// Uses generics for type-safe input handling and context for cancellation.
// If the queue is full, this will block until space is available.
//
// Type Parameters:
//   - T: The type of the input parameter
//
// Parameters:
//   - wp: The WorkerPool to submit the task to
//   - ctx: The context for cancellation and timeout control
//   - input: The input value to pass to the task function
//   - fn: A function that receives context and input of type T
//
// Example:
//   ctx := context.Background()
//   SubmitWithInputContext(pool, ctx, 42, func(ctx context.Context, n int) {
//       fmt.Printf("Processing: %d\n", n)
//   })
func SubmitWithInputContext[T any](wp *WorkerPool, ctx context.Context, input T, fn func(context.Context, T)) {
	task := TaskWithInputContext[T]{
		Ctx:   ctx,
		Input: input,
		Fn:    fn,
	}
	wp.taskQueue <- task
}

// SubmitWithResultContext adds a task with input, output, and context support.
// Returns a channel that will receive the result when the task completes.
// The context can be used for cancellation, timeouts, and deadlines.
// If the queue is full, this will block until space is available.
//
// Type Parameters:
//   - T: The type of the input parameter
//   - R: The type of the return value
//
// Parameters:
//   - wp: The WorkerPool to submit the task to
//   - ctx: The context for cancellation and timeout control
//   - input: The input value to pass to the task function
//   - fn: A function that receives context and input, returns (R, error)
//
// Returns:
//   - A channel that will receive the Result[R] when the task completes
//
// Example:
//   ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
//   defer cancel()
//   resultChan := SubmitWithResultContext(pool, ctx, 5, func(ctx context.Context, n int) (int, error) {
//       select {
//       case <-ctx.Done():
//           return 0, ctx.Err()
//       default:
//           return n * 2, nil
//       }
//   })
func SubmitWithResultContext[T, R any](wp *WorkerPool, ctx context.Context, input T, fn func(context.Context, T) (R, error)) chan Result[R] {
	resultChan := make(chan Result[R], 1)
	task := TaskWithResultContext[T, R]{
		Ctx:        ctx,
		Input:      input,
		Fn:         fn,
		ResultChan: resultChan,
	}
	wp.taskQueue <- task
	return resultChan
}

