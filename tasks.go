// Package workerpool provides a flexible, type-safe worker pool implementation
// with support for generics, context cancellation, and result handling.
package workerpool

import "context"

// Executable is the interface that all tasks must implement.
// This allows the worker pool to handle different types of tasks uniformly.
type Executable interface {
	Execute()
}

// Task represents a simple unit of work with no parameters or return values.
type Task struct {
	Fn func()
}

// Execute runs the task's function.
func (t Task) Execute() {
	t.Fn()
}

// TaskWithInput represents a unit of work that takes an input parameter.
// It uses generics to provide type-safe input handling.
type TaskWithInput[T any] struct {
	Input T
	Fn    func(T)
}

// Execute runs the task's function with the provided input.
func (t TaskWithInput[T]) Execute() {
	t.Fn(t.Input)
}

// Result holds the result of a task execution along with any error.
type Result[R any] struct {
	Value R
	Err   error
}

// TaskWithResult represents a unit of work that takes input and returns a result.
// It uses generics for type-safe input and output handling.
// Results are sent to the provided channel when the task completes.
type TaskWithResult[T, R any] struct {
	Input      T
	Fn         func(T) (R, error)
	ResultChan chan Result[R]
}

// Execute runs the task's function and sends the result to the result channel.
func (t TaskWithResult[T, R]) Execute() {
	value, err := t.Fn(t.Input)
	result := Result[R]{
		Value: value,
		Err:   err,
	}
	t.ResultChan <- result
}

// TaskWithContext represents a simple task that receives a context for cancellation.
type TaskWithContext struct {
	Ctx context.Context
	Fn  func(context.Context)
}

// Execute runs the task's function with the context.
func (t TaskWithContext) Execute() {
	t.Fn(t.Ctx)
}

// TaskWithInputContext represents a task with input and context support.
type TaskWithInputContext[T any] struct {
	Ctx   context.Context
	Input T
	Fn    func(context.Context, T)
}

// Execute runs the task's function with context and input.
func (t TaskWithInputContext[T]) Execute() {
	t.Fn(t.Ctx, t.Input)
}

// TaskWithResultContext represents a task with input, output, and context support.
type TaskWithResultContext[T, R any] struct {
	Ctx        context.Context
	Input      T
	Fn         func(context.Context, T) (R, error)
	ResultChan chan Result[R]
}

// Execute runs the task's function with context and sends the result to the result channel.
func (t TaskWithResultContext[T, R]) Execute() {
	value, err := t.Fn(t.Ctx, t.Input)
	result := Result[R]{
		Value: value,
		Err:   err,
	}
	t.ResultChan <- result
}

