package content

import "go-tutor/types"

// GetAllModules returns all learning modules
func GetAllModules() []types.Module {
	return []types.Module{
		GetBeginnerModule(),
		GetIntermediateModule(),
		GetAdvancedModule(),
	}
}

// GetModuleByID returns a module by its ID
func GetModuleByID(id string) *types.Module {
	modules := GetAllModules()
	for _, module := range modules {
		if module.ID == id {
			return &module
		}
	}
	return nil
}

// GetLessonByID finds a lesson across all modules
func GetLessonByID(lessonID string) *types.Lesson {
	modules := GetAllModules()
	for _, module := range modules {
		for _, lesson := range module.Lessons {
			if lesson.ID == lessonID {
				return &lesson
			}
		}
	}
	return nil
}

// GetTotalLessonCount returns the total number of lessons across all modules
func GetTotalLessonCount() int {
	total := 0
	modules := GetAllModules()
	for _, module := range modules {
		total += len(module.Lessons)
	}
	return total
}
