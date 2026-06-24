package handlers

import (
	"net/http"
	"strings"

	"github.com/tdnshah/mlacademy/service/courses"
	"github.com/tdnshah/mlacademy/service/store"
)

type CourseHandler struct {
	Store   store.Store
	Courses map[string]courses.Course
}

// ServeHTTP handles GET /course/{userId}/{courseId}.
// Returns completion stats and certificate status for the user+course pair.
func (h *CourseHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	// Parse path: /course/{userId}/{courseId}
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/course/"), "/")
	if len(parts) != 2 {
		writeError(w, http.StatusBadRequest, "path must be /course/{userId}/{courseId}")
		return
	}

	userID, courseID := parts[0], parts[1]
	if userID == "" || courseID == "" {
		writeError(w, http.StatusBadRequest, "userId and courseId are required")
		return
	}

	course, ok := h.Courses[courseID]
	if !ok {
		writeError(w, http.StatusBadRequest, "unknown courseId")
		return
	}

	progress := h.Store.GetProgress(userID, courseID, course.LessonCount)

	writeJSON(w, http.StatusOK, map[string]any{
		"completed":   progress.Completed,
		"total":       progress.Total,
		"percent":     progress.Percent,
		"certificate": progress.Certificate,
	})
}
