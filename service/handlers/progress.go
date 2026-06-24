package handlers

import (
	"net/http"

	"github.com/tdnshah/mlacademy/service/courses"
	"github.com/tdnshah/mlacademy/service/models"
	"github.com/tdnshah/mlacademy/service/store"
)

type ProgressHandler struct {
	Store   store.Store
	Courses map[string]courses.Course
}

// SlideHandler handles POST /progress/slide.
// Persists the slide a learner is currently on. Idempotent: repeated
// delivery of the same request leaves the system in the same state.
func (h *ProgressHandler) SlideHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req models.SlideRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	if req.UserID == "" || req.CourseID == "" {
		writeError(w, http.StatusBadRequest, "userId and courseId are required")
		return
	}

	if _, ok := h.Courses[req.CourseID]; !ok {
		writeError(w, http.StatusBadRequest, "unknown courseId")
		return
	}

	if req.Slide < 0 {
		writeError(w, http.StatusBadRequest, "slide must be non-negative")
		return
	}

	if req.LessonNumber < 1 {
		writeError(w, http.StatusBadRequest, "lessonNumber must be >= 1")
		return
	}

	if err := h.Store.SaveSlide(req.UserID, req.CourseID, req.LessonNumber, req.Slide); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	w.WriteHeader(http.StatusOK)
}

// CompleteHandler handles POST /progress/complete.
// Marks a lesson completed and clears its resume slide. Idempotent.
func (h *ProgressHandler) CompleteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req models.CompleteRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	if req.UserID == "" || req.CourseID == "" {
		writeError(w, http.StatusBadRequest, "userId and courseId are required")
		return
	}

	course, ok := h.Courses[req.CourseID]
	if !ok {
		writeError(w, http.StatusBadRequest, "unknown courseId")
		return
	}

	if req.LessonNumber < 1 {
		writeError(w, http.StatusBadRequest, "lessonNumber must be >= 1")
		return
	}

	if err := h.Store.CompleteLesson(req.UserID, req.CourseID, req.LessonNumber, course.LessonCount); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	w.WriteHeader(http.StatusOK)
}
