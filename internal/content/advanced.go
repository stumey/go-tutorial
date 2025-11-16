package content

import "go-tutor/types"

// GetAdvancedModule returns the advanced module with all lessons
func GetAdvancedModule() types.Module {
	return types.Module{
		ID:          "advanced",
		Name:        "Enterprise Go",
		Description: "Master concurrency, performance, and production patterns",
		Level:       "advanced",
		Lessons: []types.Lesson{
			{
				ID:          "advanced-01",
				Title:       "Goroutines and Concurrency",
				Description: "Master Go's lightweight concurrency with goroutines",
				Content: `Goroutines are Go's approach to concurrent programming.

Goroutines:
• Lightweight threads managed by Go runtime
• Start with 'go' keyword
• Thousands can run simultaneously
• Cheap to create (~2KB stack)
• Communicate via channels

Concurrency vs Parallelism:
• Concurrency: dealing with multiple things at once
• Parallelism: doing multiple things at once
• Go provides concurrency, runtime schedules parallelism
• GOMAXPROCS controls parallel execution

WaitGroups:
• Coordinate goroutine completion
• Add() before starting goroutine
• Done() when goroutine completes
• Wait() blocks until counter is zero

Best Practices:
• Don't leak goroutines
• Always have a way to stop goroutines
• Be mindful of goroutine lifecycles
• Use context for cancellation
• Avoid shared memory, use channels

Common Patterns:
• Worker pools
• Fan-out/fan-in
• Pipeline pattern
• Timeout and cancellation`,
				CodeExample: `package main

import (
	"fmt"
	"sync"
	"time"
)

// Simple goroutine example
func printNumbers() {
	for i := 1; i <= 5; i++ {
		fmt.Printf("Number: %d\n", i)
		time.Sleep(100 * time.Millisecond)
	}
}

// Worker pool pattern
func worker(id int, jobs <-chan int, results chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()

	for job := range jobs {
		fmt.Printf("Worker %d processing job %d\n", id, job)
		time.Sleep(time.Second) // Simulate work
		results <- job * 2
	}
}

// Download simulation
func download(url string, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("Downloading %s...\n", url)
	time.Sleep(time.Second) // Simulate download
	fmt.Printf("Finished %s\n", url)
}

func main() {
	fmt.Println("=== Simple Goroutine ===")
	go printNumbers()
	go printNumbers()
	time.Sleep(600 * time.Millisecond)

	fmt.Println("\n=== WaitGroup Example ===")
	var wg sync.WaitGroup
	urls := []string{
		"https://example.com/file1",
		"https://example.com/file2",
		"https://example.com/file3",
	}

	for _, url := range urls {
		wg.Add(1)
		go download(url, &wg)
	}
	wg.Wait()
	fmt.Println("All downloads complete!")

	fmt.Println("\n=== Worker Pool ===")
	numJobs := 5
	numWorkers := 3

	jobs := make(chan int, numJobs)
	results := make(chan int, numJobs)

	// Start workers
	var workerWg sync.WaitGroup
	for w := 1; w <= numWorkers; w++ {
		workerWg.Add(1)
		go worker(w, jobs, results, &workerWg)
	}

	// Send jobs
	for j := 1; j <= numJobs; j++ {
		jobs <- j
	}
	close(jobs)

	// Wait for workers and close results
	go func() {
		workerWg.Wait()
		close(results)
	}()

	// Collect results
	for result := range results {
		fmt.Printf("Result: %d\n", result)
	}
}`,
				KeyPoints: []string{
					"Goroutines are lightweight concurrent functions",
					"Use WaitGroup to coordinate goroutine completion",
					"Don't leak goroutines - always ensure they can exit",
					"Worker pools manage concurrent task processing",
					"Goroutines communicate via channels",
				},
				Quiz: types.Quiz{
					Questions: []types.Question{
						{
							ID:      "advanced-01-q1",
							Text:    "How do you start a goroutine?",
							Type:    "multiple_choice",
							Options: []string{"thread myFunc()", "async myFunc()", "go myFunc()", "spawn myFunc()"},
							CorrectAnswer: 2,
							Explanation: "Use the 'go' keyword before a function call to run it as a goroutine.",
							Points:      10,
						},
						{
							ID:      "advanced-01-q2",
							Text:    "What is the typical stack size of a goroutine?",
							Type:    "multiple_choice",
							Options: []string{"~2KB", "~1MB", "~10MB", "~100KB"},
							CorrectAnswer: 0,
							Explanation: "Goroutines start with a small stack of about 2KB, which can grow as needed.",
							Points:      10,
						},
						{
							ID:            "advanced-01-q3",
							Text:          "It's safe to let goroutines run indefinitely without cleanup.",
							Type:          "true_false",
							Options:       []string{"True", "False"},
							CorrectAnswer: 1,
							Explanation:   "False. Goroutine leaks can cause memory issues. Always ensure goroutines can exit.",
							Points:        10,
						},
					},
				},
			},
			{
				ID:          "advanced-02",
				Title:       "Channels",
				Description: "Master channel patterns for goroutine communication",
				Content: `Channels are Go's way of communicating between goroutines.

Channel Basics:
• Type-safe communication pipes
• make(chan Type) creates unbuffered channel
• make(chan Type, capacity) creates buffered channel
• Send: ch <- value
• Receive: value := <-ch
• Close: close(ch)

Buffered vs Unbuffered:
• Unbuffered: send blocks until receive
• Buffered: send blocks only when full
• Receive blocks when empty
• Use buffering to decouple senders/receivers

Select Statement:
• Handle multiple channel operations
• First ready case executes
• default case for non-blocking
• timeout patterns with time.After()

Channel Directions:
• chan T: bidirectional
• chan<- T: send-only
• <-chan T: receive-only
• Improves type safety

Patterns:
• Pipeline: chain of channel operations
• Fan-out: multiple goroutines read from same channel
• Fan-in: multiplex multiple channels
• Done channel for cancellation
• Timeout and rate limiting

Best Practices:
• Senders close channels
• Range over channels until closed
• Select with timeout for robustness
• Avoid closing channels receivers read from`,
				CodeExample: `package main

import (
	"fmt"
	"time"
)

// Pipeline pattern: stage 1
func generator(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		for _, n := range nums {
			out <- n
		}
		close(out)
	}()
	return out
}

// Pipeline pattern: stage 2
func square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		for n := range in {
			out <- n * n
		}
		close(out)
	}()
	return out
}

// Fan-in pattern: merge multiple channels
func merge(channels ...<-chan int) <-chan int {
	out := make(chan int)
	for _, ch := range channels {
		ch := ch // capture range variable
		go func() {
			for n := range ch {
				out <- n
			}
		}()
	}
	return out
}

// Worker with done channel
func worker(id int, jobs <-chan int, results chan<- int, done <-chan struct{}) {
	for {
		select {
		case job, ok := <-jobs:
			if !ok {
				return
			}
			fmt.Printf("Worker %d processing %d\n", id, job)
			results <- job * 2
		case <-done:
			fmt.Printf("Worker %d cancelled\n", id)
			return
		}
	}
}

func main() {
	fmt.Println("=== Pipeline Pattern ===")
	nums := generator(1, 2, 3, 4, 5)
	squared := square(nums)
	for n := range squared {
		fmt.Printf("Squared: %d\n", n)
	}

	fmt.Println("\n=== Select with Timeout ===")
	ch := make(chan string)
	go func() {
		time.Sleep(2 * time.Second)
		ch <- "result"
	}()

	select {
	case result := <-ch:
		fmt.Println("Received:", result)
	case <-time.After(1 * time.Second):
		fmt.Println("Timeout!")
	}

	fmt.Println("\n=== Buffered Channel ===")
	messages := make(chan string, 2)
	messages <- "buffered"
	messages <- "channel"
	fmt.Println(<-messages)
	fmt.Println(<-messages)

	fmt.Println("\n=== Done Channel Pattern ===")
	jobs := make(chan int, 5)
	results := make(chan int, 5)
	done := make(chan struct{})

	// Start workers
	for w := 1; w <= 2; w++ {
		go worker(w, jobs, results, done)
	}

	// Send some jobs
	for j := 1; j <= 3; j++ {
		jobs <- j
	}

	// Collect some results
	for i := 1; i <= 3; i++ {
		fmt.Printf("Result: %d\n", <-results)
	}

	// Cancel workers
	close(done)
	close(jobs)
	time.Sleep(100 * time.Millisecond)
}`,
				KeyPoints: []string{
					"Channels provide type-safe communication between goroutines",
					"Unbuffered channels synchronize sender and receiver",
					"Select handles multiple channel operations",
					"Pipeline pattern chains processing stages",
					"Done channels enable graceful cancellation",
					"Senders typically close channels, not receivers",
				},
				Quiz: types.Quiz{
					Questions: []types.Question{
						{
							ID:      "advanced-02-q1",
							Text:    "What happens when you send to an unbuffered channel?",
							Type:    "multiple_choice",
							Options: []string{"Send completes immediately", "Send blocks until someone receives", "Channel grows dynamically", "Send fails with error"},
							CorrectAnswer: 1,
							Explanation: "Unbuffered channels block the sender until a receiver is ready.",
							Points:      10,
						},
						{
							ID:      "advanced-02-q2",
							Text:    "Which statement handles multiple channel operations?",
							Type:    "multiple_choice",
							Options: []string{"switch", "select", "match", "choose"},
							CorrectAnswer: 1,
							Explanation: "The select statement lets you wait on multiple channel operations.",
							Points:      10,
						},
						{
							ID:      "advanced-02-q3",
							Text:    "Who should typically close a channel?",
							Type:    "multiple_choice",
							Options: []string{"The receiver", "The sender", "Either one", "Channels close automatically"},
							CorrectAnswer: 1,
							Explanation: "The sender should close the channel to signal no more values will be sent.",
							Points:      10,
						},
					},
				},
			},
			{
				ID:          "advanced-03",
				Title:       "Context and Cancellation",
				Description: "Managing goroutine lifecycles with context",
				Content: `The context package manages cancellation, deadlines, and request-scoped values.

Context Basics:
• Carries deadlines, cancellation signals, values
• Passed as first parameter to functions
• Forms a tree structure
• Canceling parent cancels all children
• Never store context in struct

Creating Contexts:
• context.Background(): root context
• context.TODO(): placeholder context
• context.WithCancel(): manual cancellation
• context.WithTimeout(): time-based cancellation
• context.WithDeadline(): absolute time cancellation
• context.WithValue(): request-scoped values

Cancellation:
• Call cancel() to cancel context
• Listen on ctx.Done() channel
• Use ctx.Err() to get cancellation reason
• Always defer cancel() to prevent leaks

Request-Scoped Values:
• Store request metadata (user ID, trace ID)
• Use typed keys (avoid string keys)
• Don't use for function parameters
• Only for request-scoped data

Enterprise Patterns:
• HTTP middleware for request context
• Database query timeouts
• Graceful shutdown
• Distributed tracing
• Cancellation propagation`,
				CodeExample: `package main

import (
	"context"
	"fmt"
	"time"
)

// Simulate database query with timeout
func queryDatabase(ctx context.Context, query string) error {
	// Create channel for result
	done := make(chan error, 1)

	go func() {
		// Simulate slow query
		time.Sleep(2 * time.Second)
		done <- nil
	}()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Worker that respects context cancellation
func worker(ctx context.Context, id int) {
	for {
		select {
		case <-ctx.Done():
			fmt.Printf("Worker %d cancelled: %v\n", id, ctx.Err())
			return
		default:
			fmt.Printf("Worker %d working...\n", id)
			time.Sleep(500 * time.Millisecond)
		}
	}
}

// Context with value example
type contextKey string

const userIDKey contextKey = "userID"

func processRequest(ctx context.Context) {
	// Extract value from context
	if userID, ok := ctx.Value(userIDKey).(string); ok {
		fmt.Printf("Processing request for user: %s\n", userID)
	}

	// Simulate work
	time.Sleep(100 * time.Millisecond)
}

func main() {
	fmt.Println("=== Timeout Context ===")
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	err := queryDatabase(ctx, "SELECT * FROM users")
	if err != nil {
		fmt.Printf("Query failed: %v\n", err)
	}

	fmt.Println("\n=== Cancellation Context ===")
	ctx2, cancel2 := context.WithCancel(context.Background())

	// Start multiple workers
	for i := 1; i <= 3; i++ {
		go worker(ctx2, i)
	}

	// Let them work for a bit
	time.Sleep(1500 * time.Millisecond)

	// Cancel all workers
	fmt.Println("Cancelling workers...")
	cancel2()

	// Give time to see cancellation
	time.Sleep(100 * time.Millisecond)

	fmt.Println("\n=== Context with Value ===")
	ctx3 := context.WithValue(context.Background(), userIDKey, "user123")
	processRequest(ctx3)

	fmt.Println("\n=== Deadline Context ===")
	deadline := time.Now().Add(500 * time.Millisecond)
	ctx4, cancel4 := context.WithDeadline(context.Background(), deadline)
	defer cancel4()

	select {
	case <-time.After(1 * time.Second):
		fmt.Println("Work completed")
	case <-ctx4.Done():
		fmt.Printf("Deadline exceeded: %v\n", ctx4.Err())
	}

	fmt.Println("\n=== Context Tree ===")
	parent := context.Background()
	child1, cancel1 := context.WithCancel(parent)
	child2, _ := context.WithTimeout(child1, 2*time.Second)

	// Cancel parent cancels all children
	go func() {
		<-child2.Done()
		fmt.Println("Child2 cancelled")
	}()

	time.Sleep(100 * time.Millisecond)
	cancel1() // Cancels child1 and child2
	time.Sleep(100 * time.Millisecond)
}`,
				KeyPoints: []string{
					"Context manages cancellation, deadlines, and values",
					"Always pass context as first parameter",
					"Call cancel() to prevent context leaks",
					"Listen on ctx.Done() for cancellation",
					"Use WithTimeout for time-bounded operations",
					"Context values for request-scoped data only",
				},
				Quiz: types.Quiz{
					Questions: []types.Question{
						{
							ID:      "advanced-03-q1",
							Text:    "Where should context typically be passed in a function signature?",
							Type:    "multiple_choice",
							Options: []string{"Last parameter", "First parameter", "As a struct field", "As a global variable"},
							CorrectAnswer: 1,
							Explanation: "Context is conventionally the first parameter of a function.",
							Points:      10,
						},
						{
							ID:            "advanced-03-q2",
							Text:          "You should store context in a struct field for reuse.",
							Type:          "true_false",
							Options:       []string{"True", "False"},
							CorrectAnswer: 1,
							Explanation:   "False. Never store context in structs - pass it explicitly through function calls.",
							Points:        10,
						},
						{
							ID:      "advanced-03-q3",
							Text:    "What happens when you cancel a parent context?",
							Type:    "multiple_choice",
							Options: []string{"Only the parent is cancelled", "All child contexts are cancelled", "Nothing happens", "An error is returned"},
							CorrectAnswer: 1,
							Explanation: "Canceling a parent context cancels all of its children recursively.",
							Points:      10,
						},
					},
				},
			},
			{
				ID:          "advanced-04",
				Title:       "Testing and Benchmarking",
				Description: "Write robust tests and performance benchmarks",
				Content: `Go has excellent built-in testing support.

Test Basics:
• Test files end with _test.go
• Test functions start with Test
• Receive *testing.T parameter
• Use t.Error/t.Fatal for failures
• Run with 'go test'

Table-Driven Tests:
• Common Go testing pattern
• Define test cases in slice
• Loop and run each case
• Clear and maintainable
• Easy to add new cases

Subtests:
• t.Run() creates subtests
• Each subtest runs independently
• Can run subtests in parallel
• Better error reporting

Benchmarks:
• Function starts with Benchmark
• Receive *testing.B parameter
• Loop b.N times
• Reports ns/op, allocations
• Run with 'go test -bench=.'

Test Coverage:
• go test -cover
• go test -coverprofile=coverage.out
• go tool cover -html=coverage.out
• Aim for high coverage on critical paths

Mocking:
• Use interfaces for dependencies
• Create mock implementations
• Inject mocks in tests
• Table-driven mocks for scenarios

Best Practices:
• Test behavior, not implementation
• Write tests alongside code
• Use descriptive test names
• Keep tests simple and focused`,
				CodeExample: `package main

import (
	"testing"
	"time"
)

// ============================================
// Code to test
// ============================================

// Calculator performs basic math operations
type Calculator struct{}

func (c Calculator) Add(a, b int) int {
	return a + b
}

func (c Calculator) Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	return a / b, nil
}

// ============================================
// Tests
// ============================================

// Basic test
func TestCalculatorAdd(t *testing.T) {
	calc := Calculator{}
	result := calc.Add(2, 3)

	if result != 5 {
		t.Errorf("Add(2, 3) = %d; want 5", result)
	}
}

// Table-driven test
func TestCalculatorAddTable(t *testing.T) {
	calc := Calculator{}

	tests := []struct {
		name     string
		a, b     int
		expected int
	}{
		{"positive numbers", 2, 3, 5},
		{"negative numbers", -2, -3, -5},
		{"zero", 0, 5, 5},
		{"large numbers", 1000000, 2000000, 3000000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calc.Add(tt.a, tt.b)
			if result != tt.expected {
				t.Errorf("Add(%d, %d) = %d; want %d",
					tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

// Test with error handling
func TestCalculatorDivide(t *testing.T) {
	calc := Calculator{}

	t.Run("successful division", func(t *testing.T) {
		result, err := calc.Divide(10, 2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result != 5 {
			t.Errorf("Divide(10, 2) = %d; want 5", result)
		}
	})

	t.Run("division by zero", func(t *testing.T) {
		_, err := calc.Divide(10, 0)
		if err == nil {
			t.Error("expected error for division by zero")
		}
	})
}

// ============================================
// Benchmarks
// ============================================

func BenchmarkCalculatorAdd(b *testing.B) {
	calc := Calculator{}
	for i := 0; i < b.N; i++ {
		calc.Add(2, 3)
	}
}

// Benchmark with setup
func BenchmarkComplexOperation(b *testing.B) {
	// Setup (not timed)
	data := make([]int, 1000)
	for i := range data {
		data[i] = i
	}

	b.ResetTimer() // Start timing here

	for i := 0; i < b.N; i++ {
		sum := 0
		for _, v := range data {
			sum += v
		}
	}
}

// ============================================
// Example with interface mocking
// ============================================

// Database interface
type Database interface {
	GetUser(id int) (*User, error)
}

// User service
type UserService struct {
	db Database
}

func (s *UserService) GetUserName(id int) (string, error) {
	user, err := s.db.GetUser(id)
	if err != nil {
		return "", err
	}
	return user.Name, nil
}

// Mock database for testing
type MockDatabase struct {
	users map[int]*User
}

func (m *MockDatabase) GetUser(id int) (*User, error) {
	user, ok := m.users[id]
	if !ok {
		return nil, fmt.Errorf("user not found")
	}
	return user, nil
}

// Test using mock
func TestUserService(t *testing.T) {
	mockDB := &MockDatabase{
		users: map[int]*User{
			1: {ID: 1, Name: "Alice"},
		},
	}

	service := &UserService{db: mockDB}

	name, err := service.GetUserName(1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if name != "Alice" {
		t.Errorf("got %s; want Alice", name)
	}
}`,
				KeyPoints: []string{
					"Test files use _test.go suffix",
					"Table-driven tests are idiomatic in Go",
					"Subtests with t.Run() improve organization",
					"Benchmarks measure performance with b.N",
					"Use interfaces and mocks for testing dependencies",
					"go test -cover shows code coverage",
				},
				Quiz: types.Quiz{
					Questions: []types.Question{
						{
							ID:      "advanced-04-q1",
							Text:    "What suffix do Go test files use?",
							Type:    "multiple_choice",
							Options: []string{"_spec.go", "_test.go", ".test.go", "_unittest.go"},
							CorrectAnswer: 1,
							Explanation: "Go test files must end with _test.go.",
							Points:      10,
						},
						{
							ID:      "advanced-04-q2",
							Text:    "What is the parameter to a benchmark function?",
							Type:    "multiple_choice",
							Options: []string{"*testing.T", "*testing.B", "*testing.M", "*testing.BM"},
							CorrectAnswer: 1,
							Explanation: "Benchmark functions receive a *testing.B parameter.",
							Points:      10,
						},
						{
							ID:            "advanced-04-q3",
							Text:          "Table-driven tests are a common idiom in Go testing.",
							Type:          "true_false",
							Options:       []string{"True", "False"},
							CorrectAnswer: 0,
							Explanation:   "True. Table-driven tests are the idiomatic way to test multiple scenarios in Go.",
							Points:        10,
						},
					},
				},
			},
		},
	}
}
