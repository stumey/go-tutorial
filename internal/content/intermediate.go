package content

import "go-tutor/types"

// GetIntermediateModule returns the intermediate module with all lessons
func GetIntermediateModule() types.Module {
	return types.Module{
		ID:          "intermediate",
		Name:        "Object-Oriented Go",
		Description: "Master structs, interfaces, and Go's approach to OOP",
		Level:       "intermediate",
		Lessons: []types.Lesson{
			{
				ID:          "intermediate-01",
				Title:       "Structs and Methods",
				Description: "Learn about Go's composite types and methods",
				Content: `Structs are Go's way of creating custom types with named fields.

Struct Basics:
• Composite data type grouping fields
• Can have methods associated with them
• Passed by value (copy) by default
• Use pointers for large structs or mutations

Methods:
• Functions with a receiver argument
• Receiver can be value or pointer
• Pointer receivers can modify the receiver
• Value receivers work on a copy

Embedding:
• Go doesn't have inheritance
• Use composition via embedding
• Embedded fields promote their methods
• Provides a form of "inheritance"

Constructor Pattern:
• Use New* functions for initialization
• Validate and set defaults
• Return pointers for large structs`,
				CodeExample: `package main

import "fmt"

// User struct representing a user in the system
type User struct {
	ID        int
	FirstName string
	LastName  string
	Email     string
	Role      string
}

// Value receiver - doesn't modify original
func (u User) FullName() string {
	return u.FirstName + " " + u.LastName
}

// Pointer receiver - can modify original
func (u *User) Promote(newRole string) {
	u.Role = newRole
}

// Constructor pattern
func NewUser(id int, firstName, lastName, email string) *User {
	return &User{
		ID:        id,
		FirstName: firstName,
		LastName:  lastName,
		Email:     email,
		Role:      "user", // default role
	}
}

// Embedding example
type Address struct {
	Street  string
	City    string
	ZipCode string
}

type Employee struct {
	User              // embedding
	Address           // embedding
	EmployeeID string
	Department string
}

func main() {
	// Creating a user
	user := NewUser(1, "Alice", "Smith", "alice@example.com")
	fmt.Println("Full Name:", user.FullName())

	// Modifying via pointer receiver
	user.Promote("admin")
	fmt.Println("New Role:", user.Role)

	// Embedding in action
	emp := Employee{
		User: User{
			ID:        2,
			FirstName: "Bob",
			LastName:  "Johnson",
			Email:     "bob@company.com",
			Role:      "employee",
		},
		Address: Address{
			Street:  "123 Main St",
			City:    "San Francisco",
			ZipCode: "94102",
		},
		EmployeeID: "EMP-001",
		Department: "Engineering",
	}

	// Access embedded fields directly
	fmt.Printf("%s works in %s at %s\n",
		emp.FullName(), emp.Department, emp.City)
}`,
				KeyPoints: []string{
					"Structs group related data into custom types",
					"Methods have receiver arguments (value or pointer)",
					"Pointer receivers can modify the struct",
					"Embedding provides composition over inheritance",
					"Use constructor functions for initialization",
				},
				Quiz: types.Quiz{
					Questions: []types.Question{
						{
							ID:      "intermediate-01-q1",
							Text:    "What type of receiver should you use if a method needs to modify the struct?",
							Type:    "multiple_choice",
							Options: []string{"Value receiver", "Pointer receiver", "Either works the same", "Reference receiver"},
							CorrectAnswer: 1,
							Explanation: "Pointer receivers can modify the original struct, while value receivers work on a copy.",
							Points:      10,
						},
						{
							ID:            "intermediate-01-q2",
							Text:          "Go supports traditional class inheritance.",
							Type:          "true_false",
							Options:       []string{"True", "False"},
							CorrectAnswer: 1,
							Explanation:   "False. Go uses composition via embedding instead of inheritance.",
							Points:        10,
						},
						{
							ID:      "intermediate-01-q3",
							Text:    "What is the conventional prefix for constructor functions in Go?",
							Type:    "multiple_choice",
							Options: []string{"Create", "Make", "New", "Init"},
							CorrectAnswer: 2,
							Explanation: "The convention is to use 'New' as a prefix (e.g., NewUser, NewServer).",
							Points:      10,
						},
					},
				},
			},
			{
				ID:          "intermediate-02",
				Title:       "Interfaces",
				Description: "Understanding Go's powerful interface system",
				Content: `Interfaces are one of Go's most powerful features.

Interface Basics:
• Define behavior (method signatures)
• Implemented implicitly (no "implements" keyword)
• Any type with matching methods satisfies the interface
• Enable polymorphism and loose coupling

Empty Interface:
• interface{} accepts any type
• Used when type is unknown
• Type assertions recover concrete type
• Go 1.18+ uses 'any' as alias

Type Assertions:
• value.(Type) asserts concrete type
• value, ok := value.(Type) safe assertion
• Type switches for multiple type checks

Common Patterns:
• Accept interfaces, return structs
• Small interfaces are better (1-3 methods)
• Many standard library interfaces (io.Reader, io.Writer)
• Interfaces enable dependency injection

Interface Composition:
• Interfaces can embed other interfaces
• Build complex interfaces from simple ones
• Common in standard library (io.ReadWriter)`,
				CodeExample: `package main

import (
	"fmt"
	"strings"
)

// Small, focused interface
type Speaker interface {
	Speak() string
}

type Mover interface {
	Move() string
}

// Composed interface
type Animal interface {
	Speaker
	Mover
}

// Dog implements Animal
type Dog struct {
	Name string
}

func (d Dog) Speak() string {
	return "Woof!"
}

func (d Dog) Move() string {
	return "Running on four legs"
}

// Cat implements Animal
type Cat struct {
	Name string
}

func (c Cat) Speak() string {
	return "Meow!"
}

func (c Cat) Move() string {
	return "Sneaking quietly"
}

// Person implements Speaker only
type Person struct {
	Name string
}

func (p Person) Speak() string {
	return "Hello, I'm " + p.Name
}

// Function accepting interface
func MakeSound(s Speaker) {
	fmt.Println(s.Speak())
}

// Dependency injection example
type Logger interface {
	Log(message string)
}

type ConsoleLogger struct{}

func (l ConsoleLogger) Log(message string) {
	fmt.Println("[LOG]:", message)
}

type Service struct {
	logger Logger
}

func NewService(logger Logger) *Service {
	return &Service{logger: logger}
}

func (s *Service) DoWork() {
	s.logger.Log("Starting work")
	// ... do work ...
	s.logger.Log("Work completed")
}

func main() {
	dog := Dog{Name: "Buddy"}
	cat := Cat{Name: "Whiskers"}
	person := Person{Name: "Alice"}

	// All implement Speaker
	MakeSound(dog)
	MakeSound(cat)
	MakeSound(person)

	// Type assertion
	var speaker Speaker = dog
	if animal, ok := speaker.(Animal); ok {
		fmt.Println(animal.Move())
	}

	// Empty interface and type switch
	describe := func(i interface{}) {
		switch v := i.(type) {
		case string:
			fmt.Printf("String: %s (length: %d)\n", v, len(v))
		case int:
			fmt.Printf("Integer: %d\n", v)
		case Animal:
			fmt.Printf("Animal that says: %s\n", v.Speak())
		default:
			fmt.Printf("Unknown type: %T\n", v)
		}
	}

	describe("Hello")
	describe(42)
	describe(cat)

	// Dependency injection
	service := NewService(ConsoleLogger{})
	service.DoWork()
}`,
				KeyPoints: []string{
					"Interfaces define behavior, not data",
					"Types implement interfaces implicitly",
					"Small interfaces are more flexible and reusable",
					"'Accept interfaces, return structs' is a best practice",
					"Interfaces enable dependency injection and testing",
				},
				Quiz: types.Quiz{
					Questions: []types.Question{
						{
							ID:            "intermediate-02-q1",
							Text:          "Go requires explicit declaration to implement an interface.",
							Type:          "true_false",
							Options:       []string{"True", "False"},
							CorrectAnswer: 1,
							Explanation:   "False. Go interfaces are implemented implicitly - any type with matching methods satisfies the interface.",
							Points:        10,
						},
						{
							ID:      "intermediate-02-q2",
							Text:    "What is the Go 1.18+ alias for interface{}?",
							Type:    "multiple_choice",
							Options: []string{"object", "any", "void", "unknown"},
							CorrectAnswer: 1,
							Explanation: "'any' is the built-in alias for interface{} introduced in Go 1.18.",
							Points:      10,
						},
						{
							ID:      "intermediate-02-q3",
							Text:    "What is the best practice for function parameters and return values?",
							Type:    "multiple_choice",
							Options: []string{"Accept structs, return interfaces", "Accept interfaces, return structs", "Always use interfaces", "Never use interfaces"},
							CorrectAnswer: 1,
							Explanation: "'Accept interfaces, return structs' makes functions flexible while keeping implementations concrete.",
							Points:      10,
						},
					},
				},
			},
			{
				ID:          "intermediate-03",
				Title:       "Error Handling",
				Description: "Master Go's explicit error handling patterns",
				Content: `Go uses explicit error handling rather than exceptions.

Error Basics:
• error is a built-in interface
• Functions return errors as last return value
• Always check returned errors
• nil error means success

Creating Errors:
• errors.New() for simple errors
• fmt.Errorf() for formatted errors
• Custom error types for rich errors
• Error wrapping with %w in fmt.Errorf()

Error Wrapping (Go 1.13+):
• Wrap errors to preserve context
• errors.Unwrap() to access wrapped error
• errors.Is() to check specific error
• errors.As() to extract error type

Custom Errors:
• Implement error interface
• Add context and structured data
• Enable better error handling
• Common in production code

Best Practices:
• Check errors immediately
• Add context when wrapping
• Don't ignore errors
• Log errors at boundaries
• Return errors, don't panic`,
				CodeExample: `package main

import (
	"errors"
	"fmt"
	"time"
)

// Custom error type
type ValidationError struct {
	Field   string
	Message string
	Time    time.Time
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error [%s]: %s (at %s)",
		e.Field, e.Message, e.Time.Format(time.RFC3339))
}

// Sentinel errors (known error values)
var (
	ErrNotFound     = errors.New("resource not found")
	ErrUnauthorized = errors.New("unauthorized access")
	ErrInvalidInput = errors.New("invalid input")
)

// User represents a user in the system
type User struct {
	ID    int
	Email string
	Age   int
}

// ValidateUser validates user data
func ValidateUser(user *User) error {
	if user.Email == "" {
		return &ValidationError{
			Field:   "email",
			Message: "email is required",
			Time:    time.Now(),
		}
	}

	if user.Age < 18 {
		return &ValidationError{
			Field:   "age",
			Message: "must be 18 or older",
			Time:    time.Now(),
		}
	}

	return nil
}

// FindUser simulates finding a user
func FindUser(id int) (*User, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid user ID: %w", ErrInvalidInput)
	}

	// Simulate not found
	if id == 999 {
		return nil, ErrNotFound
	}

	return &User{ID: id, Email: "user@example.com", Age: 25}, nil
}

// CreateUser creates a user with validation
func CreateUser(email string, age int) (*User, error) {
	user := &User{Email: email, Age: age}

	if err := ValidateUser(user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Simulate creation logic
	user.ID = 123
	return user, nil
}

func main() {
	// Basic error checking
	user, err := FindUser(1)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("Found user: %+v\n", user)

	// Checking for specific errors
	_, err = FindUser(999)
	if errors.Is(err, ErrNotFound) {
		fmt.Println("User not found, handling gracefully")
	}

	// Invalid input
	_, err = FindUser(-1)
	if errors.Is(err, ErrInvalidInput) {
		fmt.Println("Invalid input detected")
	}

	// Custom error handling
	_, err = CreateUser("", 15)
	if err != nil {
		var validationErr *ValidationError
		if errors.As(err, &validationErr) {
			fmt.Printf("Validation failed - Field: %s, Message: %s\n",
				validationErr.Field, validationErr.Message)
		} else {
			fmt.Println("Error:", err)
		}
	}

	// Success case
	newUser, err := CreateUser("alice@example.com", 30)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("Created user: %+v\n", newUser)
}`,
				KeyPoints: []string{
					"Always check returned errors explicitly",
					"Use error wrapping to preserve context",
					"errors.Is() checks for specific errors",
					"errors.As() extracts typed errors",
					"Custom error types provide rich error information",
					"Panic only for truly unrecoverable situations",
				},
				Quiz: types.Quiz{
					Questions: []types.Question{
						{
							ID:      "intermediate-03-q1",
							Text:    "What does a nil error value indicate?",
							Type:    "multiple_choice",
							Options: []string{"An error occurred", "Success (no error)", "Unknown state", "Operation pending"},
							CorrectAnswer: 1,
							Explanation: "A nil error indicates success - no error occurred.",
							Points:      10,
						},
						{
							ID:      "intermediate-03-q2",
							Text:    "Which function should you use to check if an error matches a specific error value?",
							Type:    "multiple_choice",
							Options: []string{"errors.Check()", "errors.Is()", "errors.Equals()", "errors.Match()"},
							CorrectAnswer: 1,
							Explanation: "errors.Is() checks if an error matches or wraps a specific error value.",
							Points:      10,
						},
						{
							ID:            "intermediate-03-q3",
							Text:          "It's acceptable to ignore errors in production code if you're confident the operation will succeed.",
							Type:          "true_false",
							Options:       []string{"True", "False"},
							CorrectAnswer: 1,
							Explanation:   "False. Always check errors - unexpected failures can and will occur in production.",
							Points:        10,
						},
					},
				},
			},
			{
				ID:          "intermediate-04",
				Title:       "Packages and Modules",
				Description: "Organizing code with packages and Go modules",
				Content: `Go's package system enables code organization and reuse.

Packages:
• Every Go file belongs to a package
• Package name should match directory name
• main package creates executable
• Exported names start with capital letter
• Unexported (private) names start with lowercase

Go Modules (go.mod):
• Module is collection of packages
• go.mod defines module path and dependencies
• Semantic versioning for dependencies
• Replace directives for local development
• go.sum ensures reproducible builds

Package Organization:
• Flat is better than nested
• Group by domain, not by type
• internal/ for private packages
• cmd/ for application entry points
• Use meaningful package names

Importing:
• Import path is module path + package path
• Named imports avoid conflicts
• Blank import (_) for side effects
• Dot import (.) not recommended

Best Practices:
• Keep packages focused and cohesive
• Minimize dependencies between packages
• Use internal/ for implementation details
• Document exported APIs
• Write package documentation in doc.go`,
				CodeExample: `// Example project structure:
//
// myapp/
// ├── go.mod
// ├── go.sum
// ├── cmd/
// │   └── server/
// │       └── main.go           (package main)
// ├── internal/
// │   ├── auth/
// │   │   └── auth.go           (package auth)
// │   ├── database/
// │   │   └── database.go       (package database)
// │   └── handlers/
// │       └── handlers.go       (package handlers)
// └── pkg/
//     └── models/
//         └── models.go          (package models)

// ============================================
// File: cmd/server/main.go
// ============================================
package main

import (
	"fmt"
	"log"

	// Internal packages (not accessible outside module)
	"myapp/internal/auth"
	"myapp/internal/database"

	// Public packages (can be imported by other modules)
	"myapp/pkg/models"

	// Standard library
	"net/http"

	// Third-party packages
	"github.com/gorilla/mux"
)

func main() {
	// Initialize database
	db, err := database.Connect("postgres://localhost")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Setup authentication
	authService := auth.NewService(db)

	// Create router
	router := mux.NewRouter()

	// Example using public package
	user := models.User{
		ID:    1,
		Email: "user@example.com",
	}

	fmt.Printf("Starting server with user: %+v\n", user)
	log.Fatal(http.ListenAndServe(":8080", router))
}

// ============================================
// File: pkg/models/models.go
// ============================================
package models

// User is exported (capital U)
type User struct {
	ID    int
	Email string
	Name  string
}

// Validate is an exported method
func (u *User) Validate() error {
	if u.Email == "" {
		return fmt.Errorf("email is required")
	}
	return nil
}

// internal helper (unexported)
func sanitize(input string) string {
	// ... sanitization logic
	return input
}

// ============================================
// File: internal/auth/auth.go
// ============================================
package auth

import "myapp/pkg/models"

// Service handles authentication (exported)
type Service struct {
	db Database
}

// NewService creates an auth service (exported)
func NewService(db Database) *Service {
	return &Service{db: db}
}

// Authenticate verifies user credentials (exported)
func (s *Service) Authenticate(email, password string) (*models.User, error) {
	// Implementation
	return nil, nil
}

// Database interface for dependency injection
type Database interface {
	FindUser(email string) (*models.User, error)
}

// ============================================
// File: go.mod
// ============================================
// module myapp
//
// go 1.21
//
// require (
//     github.com/gorilla/mux v1.8.0
// )`,
				KeyPoints: []string{
					"Packages group related functionality",
					"Capital letter = exported, lowercase = unexported",
					"Go modules manage dependencies and versioning",
					"internal/ packages are module-private",
					"cmd/ contains application entry points",
					"Organize by domain, not by type",
				},
				Quiz: types.Quiz{
					Questions: []types.Question{
						{
							ID:      "intermediate-04-q1",
							Text:    "How do you make a function or type visible outside its package?",
							Type:    "multiple_choice",
							Options: []string{"Use the 'public' keyword", "Start name with capital letter", "Add export tag", "Declare in main package"},
							CorrectAnswer: 1,
							Explanation: "Names starting with a capital letter are exported (public), lowercase names are unexported (private).",
							Points:      10,
						},
						{
							ID:      "intermediate-04-q2",
							Text:    "What is the purpose of the internal/ directory?",
							Type:    "multiple_choice",
							Options: []string{"Store internal documentation", "Temporary files", "Private packages not importable outside the module", "Testing utilities"},
							CorrectAnswer: 2,
							Explanation: "Packages in internal/ can only be imported by code within the same module.",
							Points:      10,
						},
						{
							ID:            "intermediate-04-q3",
							Text:          "The go.mod file defines module dependencies and versions.",
							Type:          "true_false",
							Options:       []string{"True", "False"},
							CorrectAnswer: 0,
							Explanation:   "True. go.mod specifies the module path, Go version, and all dependencies.",
							Points:        10,
						},
					},
				},
			},
		},
	}
}
