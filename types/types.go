package types

import "time"

// Module represents a collection of lessons (e.g., Beginner, Intermediate, Advanced)
type Module struct {
	ID          string
	Name        string
	Description string
	Lessons     []Lesson
	Level       string // "beginner", "intermediate", "advanced"
}

// Lesson represents a single learning unit
type Lesson struct {
	ID          string
	Title       string
	Description string
	Content     string
	CodeExample string
	KeyPoints   []string
	Quiz        Quiz
}

// Quiz represents a quiz at the end of a lesson
type Quiz struct {
	Questions []Question
}

// Question represents a single quiz question
type Question struct {
	ID            string
	Text          string
	Type          string // "multiple_choice", "code", "true_false"
	Options       []string
	CorrectAnswer interface{} // Can be int (index) or string (code/text)
	Explanation   string
	Points        int
}

// QuizResult stores the results of a quiz attempt
type QuizResult struct {
	LessonID       string
	TotalQuestions int
	CorrectAnswers int
	Score          float64
	Passed         bool
}

// Progress tracks user's learning progress
type Progress struct {
	CurrentModuleID  string
	CurrentLessonID  string
	CompletedLessons map[string]LessonProgress
	TotalScore       int
	StartedAt        time.Time
	LastAccessedAt   time.Time
}

// LessonProgress tracks progress for a specific lesson
type LessonProgress struct {
	LessonID     string
	Completed    bool
	QuizAttempts []QuizResult
	BestScore    float64
	CompletedAt  time.Time
	TimeSpent    time.Duration
}

// NewProgress creates a new progress tracker
func NewProgress() *Progress {
	return &Progress{
		CompletedLessons: make(map[string]LessonProgress),
		StartedAt:        time.Now(),
		LastAccessedAt:   time.Now(),
	}
}

// MarkLessonComplete marks a lesson as completed
func (p *Progress) MarkLessonComplete(lessonID string, quizResult QuizResult) {
	lessonProg, exists := p.CompletedLessons[lessonID]
	if !exists {
		lessonProg = LessonProgress{
			LessonID:     lessonID,
			QuizAttempts: []QuizResult{},
		}
	}

	lessonProg.QuizAttempts = append(lessonProg.QuizAttempts, quizResult)

	if quizResult.Score > lessonProg.BestScore {
		lessonProg.BestScore = quizResult.Score
	}

	if quizResult.Passed {
		lessonProg.Completed = true
		lessonProg.CompletedAt = time.Now()
	}

	p.CompletedLessons[lessonID] = lessonProg
	p.LastAccessedAt = time.Now()
}

// GetCompletionPercentage returns the percentage of lessons completed
func (p *Progress) GetCompletionPercentage(totalLessons int) float64 {
	completed := 0
	for _, lesson := range p.CompletedLessons {
		if lesson.Completed {
			completed++
		}
	}
	if totalLessons == 0 {
		return 0
	}
	return (float64(completed) / float64(totalLessons)) * 100
}

// IsLessonUnlocked checks if a lesson is unlocked based on completion of previous lessons
func (p *Progress) IsLessonUnlocked(moduleID string, lessonIndex int, lessons []Lesson) bool {
	// First lesson is always unlocked
	if lessonIndex == 0 {
		return true
	}

	// Check if previous lesson is completed
	prevLessonID := lessons[lessonIndex-1].ID
	lessonProg, exists := p.CompletedLessons[prevLessonID]
	return exists && lessonProg.Completed
}
