package store

import (
	"fmt"
	"sync"
)

// MemStore is a thread-safe in-memory implementation of Store.
//
// Key scheme:
//
//	slides:       "uid:cid:lnum" → int
//	completed:    "uid:cid"      → map[int]bool
//	certificates: "uid:cid"      → bool  (monotonic — never unset once true)
type MemStore struct {
	mu           sync.RWMutex
	slides       map[string]int
	completed    map[string]map[int]bool
	certificates map[string]bool
}

func NewMemStore() *MemStore {
	return &MemStore{
		slides:       make(map[string]int),
		completed:    make(map[string]map[int]bool),
		certificates: make(map[string]bool),
	}
}

func slideKey(userID, courseID string, lessonNum int) string {
	return fmt.Sprintf("%s:%s:%d", userID, courseID, lessonNum)
}

func courseKey(userID, courseID string) string {
	return fmt.Sprintf("%s:%s", userID, courseID)
}

func (m *MemStore) SaveSlide(userID, courseID string, lessonNum, slide int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	ck := courseKey(userID, courseID)
	if done := m.completed[ck]; done != nil && done[lessonNum] {
		// Lesson already completed — a late or replayed slide request is
		// silently ignored. Completed lessons restart from slide 0 on next open.
		return nil
	}

	m.slides[slideKey(userID, courseID, lessonNum)] = slide
	return nil
}

func (m *MemStore) GetSlide(userID, courseID string, lessonNum int) (int, bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	slide, ok := m.slides[slideKey(userID, courseID, lessonNum)]
	return slide, ok, nil
}

func (m *MemStore) CompleteLesson(userID, courseID string, lessonNum, totalLessons int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	ck := courseKey(userID, courseID)

	if m.completed[ck] == nil {
		m.completed[ck] = make(map[int]bool)
	}
	m.completed[ck][lessonNum] = true

	delete(m.slides, slideKey(userID, courseID, lessonNum))

	// Earn certificate once all lessons are complete. Monotonic: the bool
	// is never unset, so replayed complete requests leave it true.
	if !m.certificates[ck] && totalLessons > 0 && len(m.completed[ck]) >= totalLessons {
		m.certificates[ck] = true
	}

	return nil
}

func (m *MemStore) GetProgress(userID, courseID string, totalLessons int) Progress {
	m.mu.RLock()
	defer m.mu.RUnlock()

	ck := courseKey(userID, courseID)
	completedCount := len(m.completed[ck])

	var percent float64
	if totalLessons > 0 {
		percent = float64(completedCount) / float64(totalLessons) * 100
	}

	return Progress{
		Completed:   completedCount,
		Total:       totalLessons,
		Percent:     percent,
		Certificate: m.certificates[ck],
	}
}
