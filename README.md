# Go Tutor - Interactive Go Learning Application

An interactive CLI application that teaches Go programming from beginner to advanced levels with a progression-based system, quizzes, and enterprise-focused content.

## Features

- **Comprehensive Curriculum**: 12 lessons covering beginner to advanced topics
- **Progressive Learning**: Lessons unlock as you complete previous ones
- **Interactive Quizzes**: Test your knowledge with multiple-choice and true/false questions
- **Progress Tracking**: Your progress is automatically saved and tracked
- **Enterprise Focus**: Content designed for professional programming scenarios
- **Clean Architecture**: Well-organized code using centralized types and clear separation of concerns

## Quick Start

### Build and Run

```bash
# Build the application
go build -o go-tutor cmd/go-tutor/main.go

# Run the application
./go-tutor
```

Or run directly:

```bash
go run cmd/go-tutor/main.go
```

## Project Structure

```
go-tutorial/
├── cmd/
│   └── go-tutor/
│       └── main.go              # Application entry point
├── internal/
│   ├── content/                 # Lesson content
│   │   ├── content.go          # Content management
│   │   ├── beginner.go         # Beginner lessons
│   │   ├── intermediate.go     # Intermediate lessons
│   │   └── advanced.go         # Advanced lessons
│   ├── progress/                # Progress tracking
│   │   └── progress.go         # Save/load progress
│   ├── quiz/                    # Quiz system
│   │   └── quiz.go             # Quiz runner
│   └── ui/                      # User interface
│       └── ui.go               # CLI interface
├── types/
│   └── types.go                # Shared type definitions
└── go.mod
```

## Learning Modules

### 1. Go Fundamentals (Beginner)
- Welcome to Go
- Variables and Types
- Control Flow
- Functions

### 2. Object-Oriented Go (Intermediate)
- Structs and Methods
- Interfaces
- Error Handling
- Packages and Modules

### 3. Enterprise Go (Advanced)
- Goroutines and Concurrency
- Channels
- Context and Cancellation
- Testing and Benchmarking

## How It Works

1. **Browse Lessons**: Navigate through three main modules, each with 4 comprehensive lessons
2. **Learn**: Read detailed explanations, study code examples, and review key takeaways
3. **Take Quizzes**: Test your understanding with 3 questions per lesson (70% required to pass)
4. **Progress**: Unlock new lessons as you master previous topics
5. **Track**: View your overall progress and module completion percentages

## Progress Storage

Your progress is automatically saved to `~/.go-tutor-progress.json` and persists between sessions.

## Quiz Passing Requirements

- Each lesson has a quiz with 3 questions
- You need 70% (2/3 correct) to pass and unlock the next lesson
- You can retake quizzes as many times as needed
- Your best score is tracked for each lesson

## Design Principles

- **Centralized Types**: All type definitions in `/types` package to avoid duplication
- **Clean Separation**: Clear boundaries between content, UI, quiz logic, and progress tracking
- **Enterprise Focus**: Real-world patterns and best practices throughout the curriculum
- **User-Friendly**: Clear navigation, progress indicators, and helpful feedback

## Customization

To add new lessons:

1. Define lesson content in appropriate module file (`beginner.go`, `intermediate.go`, `advanced.go`)
2. Follow the existing structure with Content, CodeExample, KeyPoints, and Quiz
3. The system automatically handles unlocking and progress tracking

## Requirements

- Go 1.16 or higher
- Terminal with Unicode support (for progress bars and icons)

## License

MIT License - Feel free to use and modify for your learning needs.

---

Happy learning! Master Go from fundamentals to advanced enterprise patterns. 🚀
