package store

// Progress holds computed course progress for one user+course pair.
type Progress struct {
	Completed   int
	Total       int
	Percent     float64
	Certificate bool
}

// Store is the persistence boundary. Handler code depends only on this
// interface; swap in a DB-backed implementation without touching handlers.
type Store interface {
	// SaveSlide records the slide a learner is on. Repeated calls with the
	// same arguments are idempotent (last-write wins). A call for a lesson
	// that is already completed is silently ignored.
	SaveSlide(userID, courseID string, lessonNum, slide int) error

	// GetSlide returns the saved slide. found=false when no slide has been
	// saved (e.g. first visit or after completion).
	GetSlide(userID, courseID string, lessonNum int) (slide int, found bool, err error)

	// CompleteLesson marks a lesson done, clears its saved slide, and
	// atomically earns the certificate if all totalLessons are now complete.
	// Calling it more than once for the same lesson is idempotent.
	CompleteLesson(userID, courseID string, lessonNum, totalLessons int) error

	// GetProgress returns completion stats. totalLessons comes from the
	// course catalogue rather than being inferred from stored data.
	GetProgress(userID, courseID string, totalLessons int) Progress
}
