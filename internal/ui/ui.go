package ui

import (
	"fmt"
	"strings"

	"go-tutor/internal/content"
	"go-tutor/internal/progress"
	"go-tutor/internal/quiz"
	"go-tutor/types"
)

// App represents the main application
type App struct {
	progress        *types.Progress
	progressManager *progress.Manager
	quizRunner      *quiz.Runner
}

// NewApp creates a new application
func NewApp() *App {
	pm := progress.NewManager()
	prog, err := pm.Load()
	if err != nil {
		fmt.Println("Warning: Could not load progress:", err)
		prog = types.NewProgress()
	}

	return &App{
		progress:        prog,
		progressManager: pm,
		quizRunner:      quiz.NewRunner(),
	}
}

// Run starts the application
func (a *App) Run() {
	a.showWelcome()

	for {
		a.showMainMenu()
		choice := a.quizRunner.GetInput("\nEnter your choice: ")

		switch choice {
		case "1":
			a.browseModules()
		case "2":
			a.showProgress()
		case "3":
			a.resetProgress()
		case "4":
			a.showAbout()
		case "5":
			fmt.Println("\nThank you for learning Go! Keep coding! 👋")
			return
		default:
			fmt.Println("\nInvalid choice. Please try again.")
		}
	}
}

// showWelcome displays the welcome screen
func (a *App) showWelcome() {
	clearScreen()
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println("                          GO TUTOR")
	fmt.Println("          Master Go Programming from Beginner to Advanced")
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println()
}

// showMainMenu displays the main menu
func (a *App) showMainMenu() {
	fmt.Println("\n" + strings.Repeat("-", 70))
	fmt.Println("MAIN MENU")
	fmt.Println(strings.Repeat("-", 70))
	fmt.Println("1. Browse Lessons")
	fmt.Println("2. View Progress")
	fmt.Println("3. Reset Progress")
	fmt.Println("4. About")
	fmt.Println("5. Exit")
	fmt.Println(strings.Repeat("-", 70))
}

// browseModules shows all modules and lessons
func (a *App) browseModules() {
	modules := content.GetAllModules()

	for {
		clearScreen()
		fmt.Println(strings.Repeat("=", 70))
		fmt.Println("                         LEARNING MODULES")
		fmt.Println(strings.Repeat("=", 70))

		for i, module := range modules {
			completedCount := a.getModuleCompletedCount(module)
			totalCount := len(module.Lessons)
			percentage := 0.0
			if totalCount > 0 {
				percentage = (float64(completedCount) / float64(totalCount)) * 100
			}

			fmt.Printf("\n%d. %s [%s]\n", i+1, module.Name, module.Level)
			fmt.Printf("   %s\n", module.Description)
			fmt.Printf("   Progress: %d/%d lessons (%.0f%%)\n", completedCount, totalCount, percentage)
		}

		fmt.Println("\n" + strings.Repeat("-", 70))
		fmt.Println("Enter module number to view lessons, or 'back' to return")
		choice := a.quizRunner.GetInput("Choice: ")

		if strings.ToLower(choice) == "back" {
			return
		}

		var moduleIndex int
		if _, err := fmt.Sscanf(choice, "%d", &moduleIndex); err == nil {
			if moduleIndex >= 1 && moduleIndex <= len(modules) {
				a.showModule(modules[moduleIndex-1])
			} else {
				fmt.Println("\nInvalid module number.")
				a.quizRunner.GetInput("Press Enter to continue...")
			}
		}
	}
}

// showModule displays lessons in a module
func (a *App) showModule(module types.Module) {
	for {
		clearScreen()
		fmt.Println(strings.Repeat("=", 70))
		fmt.Printf("                    %s - %s\n", module.Name, strings.ToUpper(module.Level))
		fmt.Println(strings.Repeat("=", 70))

		for i, lesson := range module.Lessons {
			status := a.getLessonStatus(lesson.ID)
			unlocked := a.progress.IsLessonUnlocked(module.ID, i, module.Lessons)

			icon := "🔒"
			if unlocked {
				if status == "completed" {
					icon = "✅"
				} else {
					icon = "📖"
				}
			}

			fmt.Printf("\n%d. %s %s\n", i+1, icon, lesson.Title)
			fmt.Printf("   %s\n", lesson.Description)

			if !unlocked {
				fmt.Printf("   🔒 Complete previous lesson to unlock\n")
			} else if status == "completed" {
				lessonProg := a.progress.CompletedLessons[lesson.ID]
				fmt.Printf("   ✓ Completed with %.0f%% score\n", lessonProg.BestScore)
			}
		}

		fmt.Println("\n" + strings.Repeat("-", 70))
		fmt.Println("Enter lesson number to start, or 'back' to return")
		choice := a.quizRunner.GetInput("Choice: ")

		if strings.ToLower(choice) == "back" {
			return
		}

		var lessonIndex int
		if _, err := fmt.Sscanf(choice, "%d", &lessonIndex); err == nil {
			if lessonIndex >= 1 && lessonIndex <= len(module.Lessons) {
				lesson := module.Lessons[lessonIndex-1]
				if a.progress.IsLessonUnlocked(module.ID, lessonIndex-1, module.Lessons) {
					a.showLesson(lesson)
				} else {
					fmt.Println("\n🔒 This lesson is locked. Complete the previous lesson first.")
					a.quizRunner.GetInput("Press Enter to continue...")
				}
			} else {
				fmt.Println("\nInvalid lesson number.")
				a.quizRunner.GetInput("Press Enter to continue...")
			}
		}
	}
}

// showLesson displays a single lesson
func (a *App) showLesson(lesson types.Lesson) {
	clearScreen()
	fmt.Println(strings.Repeat("=", 70))
	fmt.Printf("                         %s\n", lesson.Title)
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println()
	fmt.Println(lesson.Content)
	fmt.Println()

	if lesson.CodeExample != "" {
		fmt.Println(strings.Repeat("-", 70))
		fmt.Println("CODE EXAMPLE:")
		fmt.Println(strings.Repeat("-", 70))
		fmt.Println(lesson.CodeExample)
		fmt.Println(strings.Repeat("-", 70))
		fmt.Println()
	}

	if len(lesson.KeyPoints) > 0 {
		fmt.Println("KEY TAKEAWAYS:")
		for _, point := range lesson.KeyPoints {
			fmt.Printf("  • %s\n", point)
		}
		fmt.Println()
	}

	fmt.Println(strings.Repeat("=", 70))
	fmt.Println("1. Take Quiz")
	fmt.Println("2. Back to Lessons")
	choice := a.quizRunner.GetInput("\nChoice: ")

	if choice == "1" {
		result := a.quizRunner.Run(lesson.Quiz, lesson.ID)
		a.progress.MarkLessonComplete(lesson.ID, result)
		a.progressManager.Save(a.progress)
		a.quizRunner.GetInput("\nPress Enter to continue...")
	}
}

// showProgress displays user progress
func (a *App) showProgress() {
	clearScreen()
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println("                        YOUR PROGRESS")
	fmt.Println(strings.Repeat("=", 70))

	totalLessons := content.GetTotalLessonCount()
	completionPct := a.progress.GetCompletionPercentage(totalLessons)

	fmt.Printf("\nOverall Completion: %.1f%%\n", completionPct)
	fmt.Printf("Lessons Completed: %d / %d\n", len(a.getCompletedLessons()), totalLessons)
	fmt.Printf("Started: %s\n", a.progress.StartedAt.Format("2006-01-02"))
	fmt.Printf("Last Accessed: %s\n", a.progress.LastAccessedAt.Format("2006-01-02 15:04"))

	modules := content.GetAllModules()
	fmt.Println("\nProgress by Module:")

	for _, module := range modules {
		completed := a.getModuleCompletedCount(module)
		total := len(module.Lessons)
		pct := 0.0
		if total > 0 {
			pct = (float64(completed) / float64(total)) * 100
		}
		fmt.Printf("\n  %s:\n", module.Name)
		fmt.Printf("    Completed: %d/%d (%.0f%%)\n", completed, total, pct)
		a.showProgressBar(pct, 30)
	}

	fmt.Println("\n" + strings.Repeat("=", 70))
	a.quizRunner.GetInput("\nPress Enter to continue...")
}

// showProgressBar displays a visual progress bar
func (a *App) showProgressBar(percentage float64, width int) {
	filled := int((percentage / 100) * float64(width))
	empty := width - filled

	fmt.Print("    [")
	fmt.Print(strings.Repeat("█", filled))
	fmt.Print(strings.Repeat("░", empty))
	fmt.Printf("] %.0f%%\n", percentage)
}

// resetProgress resets all progress
func (a *App) resetProgress() {
	fmt.Println("\n⚠️  WARNING: This will delete all your progress!")
	confirm := a.quizRunner.GetInput("Type 'yes' to confirm: ")

	if strings.ToLower(confirm) == "yes" {
		a.progressManager.Reset()
		a.progress = types.NewProgress()
		fmt.Println("\n✓ Progress has been reset.")
	} else {
		fmt.Println("\nCancelled.")
	}
	a.quizRunner.GetInput("Press Enter to continue...")
}

// showAbout displays information about the app
func (a *App) showAbout() {
	clearScreen()
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println("                         ABOUT GO TUTOR")
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println()
	fmt.Println("Go Tutor is an interactive learning application designed to teach")
	fmt.Println("Go programming from beginner to advanced levels.")
	fmt.Println()
	fmt.Println("Features:")
	fmt.Println("  • Comprehensive curriculum covering all Go fundamentals")
	fmt.Println("  • Enterprise-focused content for professional development")
	fmt.Println("  • Interactive quizzes to test your knowledge")
	fmt.Println("  • Progress tracking and unlockable lessons")
	fmt.Println("  • Hands-on code examples for every topic")
	fmt.Println()
	fmt.Println("Topics Covered:")
	fmt.Println("  • Beginner: Syntax, types, control flow, functions")
	fmt.Println("  • Intermediate: Structs, interfaces, error handling, packages")
	fmt.Println("  • Advanced: Concurrency, channels, context, testing")
	fmt.Println()
	fmt.Println("Happy learning! 🚀")
	fmt.Println(strings.Repeat("=", 70))
	a.quizRunner.GetInput("\nPress Enter to continue...")
}

// Helper methods

func (a *App) getLessonStatus(lessonID string) string {
	if lessonProg, exists := a.progress.CompletedLessons[lessonID]; exists {
		if lessonProg.Completed {
			return "completed"
		}
		return "in_progress"
	}
	return "not_started"
}

func (a *App) getModuleCompletedCount(module types.Module) int {
	count := 0
	for _, lesson := range module.Lessons {
		if lessonProg, exists := a.progress.CompletedLessons[lesson.ID]; exists {
			if lessonProg.Completed {
				count++
			}
		}
	}
	return count
}

func (a *App) getCompletedLessons() []string {
	completed := []string{}
	for id, lessonProg := range a.progress.CompletedLessons {
		if lessonProg.Completed {
			completed = append(completed, id)
		}
	}
	return completed
}

func clearScreen() {
	fmt.Print("\033[H\033[2J")
}
