package quiz

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"go-tutor/types"
)

// Runner handles quiz execution
type Runner struct {
	reader *bufio.Reader
}

// NewRunner creates a new quiz runner
func NewRunner() *Runner {
	return &Runner{
		reader: bufio.NewReader(os.Stdin),
	}
}

// Run executes a quiz and returns the result
func (r *Runner) Run(quiz types.Quiz, lessonID string) types.QuizResult {
	result := types.QuizResult{
		LessonID:       lessonID,
		TotalQuestions: len(quiz.Questions),
		CorrectAnswers: 0,
	}

	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("                       QUIZ TIME!")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("Answer all %d questions to complete this lesson.\n\n", len(quiz.Questions))

	for i, question := range quiz.Questions {
		fmt.Printf("\nQuestion %d of %d:\n", i+1, len(quiz.Questions))
		correct := r.askQuestion(question)

		if correct {
			result.CorrectAnswers++
			fmt.Println("✓ Correct!")
			if question.Explanation != "" {
				fmt.Printf("  %s\n", question.Explanation)
			}
		} else {
			fmt.Println("✗ Incorrect.")
			if question.Explanation != "" {
				fmt.Printf("  %s\n", question.Explanation)
			}
		}

		// Show progress
		fmt.Printf("  Score so far: %d/%d\n", result.CorrectAnswers, i+1)
	}

	// Calculate final score
	result.Score = (float64(result.CorrectAnswers) / float64(result.TotalQuestions)) * 100
	result.Passed = result.Score >= 70.0

	// Display final results
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("                    QUIZ RESULTS")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("Correct Answers: %d / %d\n", result.CorrectAnswers, result.TotalQuestions)
	fmt.Printf("Score: %.1f%%\n", result.Score)

	if result.Passed {
		fmt.Println("\n🎉 Congratulations! You passed!")
		fmt.Println("You can now move on to the next lesson.")
	} else {
		fmt.Println("\n📚 Keep studying!")
		fmt.Println("You need 70% to pass. Review the lesson and try again.")
	}
	fmt.Println(strings.Repeat("=", 60) + "\n")

	return result
}

// askQuestion asks a single question and returns whether it was answered correctly
func (r *Runner) askQuestion(q types.Question) bool {
	fmt.Println(q.Text)
	fmt.Println()

	switch q.Type {
	case "multiple_choice":
		return r.askMultipleChoice(q)
	case "true_false":
		return r.askTrueFalse(q)
	default:
		fmt.Println("Unknown question type:", q.Type)
		return false
	}
}

// askMultipleChoice handles multiple choice questions
func (r *Runner) askMultipleChoice(q types.Question) bool {
	for i, option := range q.Options {
		fmt.Printf("  %d) %s\n", i+1, option)
	}
	fmt.Println()

	for {
		fmt.Print("Your answer (enter number): ")
		input, err := r.reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading input:", err)
			continue
		}

		input = strings.TrimSpace(input)
		choice, err := strconv.Atoi(input)
		if err != nil || choice < 1 || choice > len(q.Options) {
			fmt.Printf("Please enter a number between 1 and %d\n", len(q.Options))
			continue
		}

		// Convert to 0-indexed
		userAnswer := choice - 1

		// Get correct answer (should be int for multiple choice)
		correctAnswer, ok := q.CorrectAnswer.(int)
		if !ok {
			fmt.Println("Error: invalid correct answer format")
			return false
		}

		return userAnswer == correctAnswer
	}
}

// askTrueFalse handles true/false questions
func (r *Runner) askTrueFalse(q types.Question) bool {
	fmt.Println("  1) True")
	fmt.Println("  2) False")
	fmt.Println()

	for {
		fmt.Print("Your answer (1 for True, 2 for False): ")
		input, err := r.reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading input:", err)
			continue
		}

		input = strings.TrimSpace(input)
		choice, err := strconv.Atoi(input)
		if err != nil || (choice != 1 && choice != 2) {
			fmt.Println("Please enter 1 for True or 2 for False")
			continue
		}

		// Convert to 0-indexed
		userAnswer := choice - 1

		// Get correct answer
		correctAnswer, ok := q.CorrectAnswer.(int)
		if !ok {
			fmt.Println("Error: invalid correct answer format")
			return false
		}

		return userAnswer == correctAnswer
	}
}

// GetInput gets a line of input from the user
func (r *Runner) GetInput(prompt string) string {
	fmt.Print(prompt)
	input, err := r.reader.ReadString('\n')
	if err != nil {
		return ""
	}
	return strings.TrimSpace(input)
}
