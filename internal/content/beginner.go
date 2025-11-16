package content

import "go-tutor/types"

// GetBeginnerModule returns the beginner module with all lessons
func GetBeginnerModule() types.Module {
	return types.Module{
		ID:          "beginner",
		Name:        "Go Fundamentals",
		Description: "Master the basics of Go programming",
		Level:       "beginner",
		Lessons: []types.Lesson{
			{
				ID:          "beginner-01",
				Title:       "Welcome to Go",
				Description: "Introduction to Go and setting up your environment",
				Content: `Go (or Golang) is a statically typed, compiled programming language designed at Google.
It's known for its simplicity, efficiency, and excellent support for concurrent programming.

Why Go?
• Simple and easy to learn
• Fast compilation and execution
• Built-in concurrency with goroutines
• Excellent standard library
• Great for building scalable systems, APIs, and cloud services

Go is used by companies like Google, Uber, Docker, Kubernetes, and many more for
building high-performance backend systems, microservices, and cloud infrastructure.`,
				CodeExample: `package main

import "fmt"

func main() {
	fmt.Println("Hello, Go!")
}`,
				KeyPoints: []string{
					"Go is a compiled, statically typed language",
					"Every Go program starts with a package declaration",
					"The main package and main() function are the entry point",
					"fmt package provides formatted I/O functions",
				},
				Quiz: types.Quiz{
					Questions: []types.Question{
						{
							ID:      "beginner-01-q1",
							Text:    "What is the entry point of a Go program?",
							Type:    "multiple_choice",
							Options: []string{"start()", "main()", "init()", "begin()"},
							CorrectAnswer: 1,
							Explanation: "The main() function in the main package is the entry point of every Go program.",
							Points:      10,
						},
						{
							ID:            "beginner-01-q2",
							Text:          "Go is an interpreted language.",
							Type:          "true_false",
							Options:       []string{"True", "False"},
							CorrectAnswer: 1,
							Explanation:   "False. Go is a compiled language, not interpreted.",
							Points:        10,
						},
						{
							ID:      "beginner-01-q3",
							Text:    "Which company created Go?",
							Type:    "multiple_choice",
							Options: []string{"Microsoft", "Apple", "Google", "Amazon"},
							CorrectAnswer: 2,
							Explanation: "Go was created at Google by Robert Griesemer, Rob Pike, and Ken Thompson.",
							Points:      10,
						},
					},
				},
			},
			{
				ID:          "beginner-02",
				Title:       "Variables and Types",
				Description: "Learn about Go's type system and variable declarations",
				Content: `Go is statically typed, meaning variable types are known at compile time.

Basic Types:
• bool: true or false
• string: text data
• int, int8, int16, int32, int64: integers
• uint, uint8, uint16, uint32, uint64: unsigned integers
• float32, float64: floating-point numbers
• byte: alias for uint8
• rune: alias for int32 (represents a Unicode code point)

Variable Declaration:
1. var keyword: var name string = "Go"
2. Short declaration: name := "Go" (type inferred)
3. Multiple variables: var x, y int = 1, 2

Zero Values:
Variables declared without explicit initial value get their zero value:
• 0 for numeric types
• false for booleans
• "" (empty string) for strings`,
				CodeExample: `package main

import "fmt"

func main() {
	// Explicit type declaration
	var name string = "Alice"
	var age int = 30

	// Type inference
	var isEmployed = true

	// Short declaration (most common)
	city := "San Francisco"
	salary := 150000.50

	// Multiple declarations
	var (
		company    = "Tech Corp"
		department = "Engineering"
	)

	fmt.Printf("%s is %d years old\n", name, age)
	fmt.Printf("Employed: %v, City: %s\n", isEmployed, city)
	fmt.Printf("Salary: $%.2f at %s - %s\n",
		salary, company, department)
}`,
				KeyPoints: []string{
					"Go is statically typed with type inference",
					"Use := for short variable declaration (most common)",
					"Variables have zero values if not initialized",
					"Use var for package-level variables or explicit types",
				},
				Quiz: types.Quiz{
					Questions: []types.Question{
						{
							ID:      "beginner-02-q1",
							Text:    "What is the zero value of an int in Go?",
							Type:    "multiple_choice",
							Options: []string{"null", "undefined", "0", "1"},
							CorrectAnswer: 2,
							Explanation: "The zero value for numeric types like int is 0.",
							Points:      10,
						},
						{
							ID:      "beginner-02-q2",
							Text:    "Which declaration syntax is most commonly used in Go?",
							Type:    "multiple_choice",
							Options: []string{"var x int = 5", "x := 5", "int x = 5", "let x = 5"},
							CorrectAnswer: 1,
							Explanation: "The short declaration := is most commonly used for local variables.",
							Points:      10,
						},
						{
							ID:            "beginner-02-q3",
							Text:          "A rune in Go represents a Unicode code point.",
							Type:          "true_false",
							Options:       []string{"True", "False"},
							CorrectAnswer: 0,
							Explanation:   "True. A rune is an alias for int32 and represents a Unicode code point.",
							Points:        10,
						},
					},
				},
			},
			{
				ID:          "beginner-03",
				Title:       "Control Flow",
				Description: "Master if statements, loops, and switch cases",
				Content: `Go has simple and powerful control flow structures.

If Statements:
• No parentheses required around condition
• Braces are mandatory
• Can include a short statement before condition

For Loops:
• Go has only one loop keyword: for
• Traditional: for i := 0; i < 10; i++ {}
• While-style: for condition {}
• Infinite: for {}
• Range: for i, v := range collection {}

Switch Statements:
• No automatic fallthrough (no break needed)
• Can switch on any type
• Cases don't need to be constants
• Can have multiple values in a case

Defer:
• Defers function execution until surrounding function returns
• Used for cleanup operations
• Multiple defers execute in LIFO order`,
				CodeExample: `package main

import "fmt"

func main() {
	// If with short statement
	if num := 9; num < 0 {
		fmt.Println("Negative")
	} else if num < 10 {
		fmt.Println("Single digit")
	} else {
		fmt.Println("Multiple digits")
	}

	// For loop variations
	for i := 0; i < 3; i++ {
		fmt.Printf("Count: %d\n", i)
	}

	// While-style loop
	count := 0
	for count < 3 {
		fmt.Printf("While count: %d\n", count)
		count++
	}

	// Switch statement
	day := "Tuesday"
	switch day {
	case "Monday", "Tuesday":
		fmt.Println("Early week")
	case "Wednesday":
		fmt.Println("Mid week")
	default:
		fmt.Println("Late week or weekend")
	}

	// Type switch
	var i interface{} = "hello"
	switch v := i.(type) {
	case int:
		fmt.Printf("Integer: %d\n", v)
	case string:
		fmt.Printf("String: %s\n", v)
	default:
		fmt.Printf("Unknown type\n")
	}

	// Defer example
	defer fmt.Println("This prints last!")
	fmt.Println("This prints first!")
}`,
				KeyPoints: []string{
					"If statements don't use parentheses but require braces",
					"For is the only loop keyword in Go",
					"Switch cases don't fall through automatically",
					"Defer is used for cleanup and executes in LIFO order",
				},
				Quiz: types.Quiz{
					Questions: []types.Question{
						{
							ID:            "beginner-03-q1",
							Text:          "Braces are optional in Go if statements.",
							Type:          "true_false",
							Options:       []string{"True", "False"},
							CorrectAnswer: 1,
							Explanation:   "False. Braces are mandatory in Go if statements.",
							Points:        10,
						},
						{
							ID:      "beginner-03-q2",
							Text:    "What is the only loop keyword in Go?",
							Type:    "multiple_choice",
							Options: []string{"while", "loop", "for", "foreach"},
							CorrectAnswer: 2,
							Explanation: "Go only has the 'for' keyword for all types of loops.",
							Points:      10,
						},
						{
							ID:      "beginner-03-q3",
							Text:    "In what order do multiple defer statements execute?",
							Type:    "multiple_choice",
							Options: []string{"FIFO (First In, First Out)", "LIFO (Last In, First Out)", "Random order", "Alphabetical order"},
							CorrectAnswer: 1,
							Explanation: "Defer statements execute in LIFO order - last deferred, first executed.",
							Points:      10,
						},
					},
				},
			},
			{
				ID:          "beginner-04",
				Title:       "Functions",
				Description: "Understanding functions, multiple return values, and variadic functions",
				Content: `Functions are central to Go programming.

Function Basics:
• Declared with func keyword
• Can return multiple values
• Named return values are possible
• First-class citizens (can be passed around)

Multiple Return Values:
• Commonly used for returning result and error
• Values returned in order specified
• Can use named return values for clarity

Variadic Functions:
• Accept variable number of arguments
• Use ...Type syntax
• Arguments accessed as slice

Function as Values:
• Functions can be assigned to variables
• Can be passed as arguments
• Enable functional programming patterns

Closures:
• Functions that reference variables from outer scope
• Commonly used for encapsulation and callbacks`,
				CodeExample: `package main

import "fmt"

// Basic function
func greet(name string) string {
	return "Hello, " + name
}

// Multiple return values
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	return a / b, nil
}

// Named return values
func getCoordinates() (x, y int) {
	x = 10
	y = 20
	return // naked return
}

// Variadic function
func sum(nums ...int) int {
	total := 0
	for _, num := range nums {
		total += num
	}
	return total
}

// Function as value and closure
func counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

func main() {
	fmt.Println(greet("Alice"))

	result, err := divide(10, 2)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("Result: %.2f\n", result)
	}

	x, y := getCoordinates()
	fmt.Printf("Coordinates: (%d, %d)\n", x, y)

	fmt.Println("Sum:", sum(1, 2, 3, 4, 5))

	// Closure example
	next := counter()
	fmt.Println(next()) // 1
	fmt.Println(next()) // 2
	fmt.Println(next()) // 3
}`,
				KeyPoints: []string{
					"Functions can return multiple values",
					"Error handling uses multiple return values (result, error)",
					"Variadic functions use ...Type syntax",
					"Functions are first-class citizens in Go",
					"Closures capture variables from outer scope",
				},
				Quiz: types.Quiz{
					Questions: []types.Question{
						{
							ID:      "beginner-04-q1",
							Text:    "What is the common pattern for error handling in Go?",
							Type:    "multiple_choice",
							Options: []string{"try-catch blocks", "throw statements", "Multiple return values (result, error)", "error callbacks"},
							CorrectAnswer: 2,
							Explanation: "Go uses multiple return values to return both a result and an error.",
							Points:      10,
						},
						{
							ID:            "beginner-04-q2",
							Text:          "Functions in Go can be assigned to variables.",
							Type:          "true_false",
							Options:       []string{"True", "False"},
							CorrectAnswer: 0,
							Explanation:   "True. Functions are first-class citizens and can be assigned to variables.",
							Points:        10,
						},
						{
							ID:      "beginner-04-q3",
							Text:    "What does the ...int syntax indicate in a function parameter?",
							Type:    "multiple_choice",
							Options: []string{"Optional parameter", "Pointer to int", "Variadic parameter (variable number of ints)", "Array of ints"},
							CorrectAnswer: 2,
							Explanation: "The ...Type syntax indicates a variadic parameter that accepts a variable number of arguments.",
							Points:      10,
						},
					},
				},
			},
		},
	}
}
