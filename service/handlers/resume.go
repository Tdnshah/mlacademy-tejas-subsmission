package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/tdnshah/mlacademy/service/courses"
	"github.com/tdnshah/mlacademy/service/models"
	"github.com/tdnshah/mlacademy/service/store"
)

type ResumeHandler struct {
	Store   store.Store
	Courses map[string]courses.Course
}

// ServeHTTP handles GET /resume/{userId}/{courseId}/{lessonNumber}.
// Returns the saved slide, or 404 if no slide has been saved (first visit
// or after lesson completion — caller should start from slide 0).
func (h *ResumeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	// Parse path: /resume/{userId}/{courseId}/{lessonNumber}
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/resume/"), "/")
	if len(parts) != 3 {
		writeError(w, http.StatusBadRequest, "path must be /resume/{userId}/{courseId}/{lessonNumber}")
		return
	}

	userID, courseID, lessonStr := parts[0], parts[1], parts[2]
	if userID == "" || courseID == "" || lessonStr == "" {
		writeError(w, http.StatusBadRequest, "userId, courseId, and lessonNumber are required")
		return
	}

	if _, ok := h.Courses[courseID]; !ok {
		writeError(w, http.StatusBadRequest, "unknown courseId")
		return
	}

	lessonNum, err := strconv.Atoi(lessonStr)
	if err != nil || lessonNum < 1 {
		writeError(w, http.StatusBadRequest, "lessonNumber must be a positive integer")
		return
	}

	slide, found, err := h.Store.GetSlide(userID, courseID, lessonNum)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	if !found {
		writeError(w, http.StatusNotFound, "no saved slide for this lesson")
		return
	}

	writeJSON(w, http.StatusOK, models.SlideResponse{Slide: slide})
}
