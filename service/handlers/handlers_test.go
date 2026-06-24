package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tdnshah/mlacademy/service/courses"
	"github.com/tdnshah/mlacademy/service/handlers"
	"github.com/tdnshah/mlacademy/service/models"
	"github.com/tdnshah/mlacademy/service/store"
)

var testCourses = map[string]courses.Course{
	"genai-101": {ID: "genai-101", Title: "Generative AI Foundations", LessonCount: 10},
}

func newProgressHandler() *handlers.ProgressHandler {
	return &handlers.ProgressHandler{
		Store:   store.NewMemStore(),
		Courses: testCourses,
	}
}

func postJSON(handler http.HandlerFunc, body any) *httptest.ResponseRecorder {
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	handler(rr, req)
	return rr
}

// TestSlideHandler_HappyPath saves a slide and expects 200.
func TestSlideHandler_HappyPath(t *testing.T) {
	h := newProgressHandler()
	rr := postJSON(h.SlideHandler, models.SlideRequest{
		UserID: "u1", CourseID: "genai-101", LessonNumber: 1, Slide: 7,
	})
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
}

// TestSlideHandler_UnknownCourse returns 400.
func TestSlideHandler_UnknownCourse(t *testing.T) {
	h := newProgressHandler()
	rr := postJSON(h.SlideHandler, models.SlideRequest{
		UserID: "u1", CourseID: "no-such-course", LessonNumber: 1, Slide: 0,
	})
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

// TestSlideHandler_NegativeSlide returns 400.
func TestSlideHandler_NegativeSlide(t *testing.T) {
	h := newProgressHandler()
	rr := postJSON(h.SlideHandler, models.SlideRequest{
		UserID: "u1", CourseID: "genai-101", LessonNumber: 1, Slide: -1,
	})
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

// TestSlideHandler_BadJSON returns 400.
func TestSlideHandler_BadJSON(t *testing.T) {
	h := newProgressHandler()
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString("not-json"))
	rr := httptest.NewRecorder()
	h.SlideHandler(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

// TestSlideHandler_WrongMethod returns 405.
func TestSlideHandler_WrongMethod(t *testing.T) {
	h := newProgressHandler()
	req := httptest.NewRequest(http.MethodGet, "/progress/slide", nil)
	rr := httptest.NewRecorder()
	h.SlideHandler(rr, req)
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rr.Code)
	}
}

// TestCompleteHandler_HappyPath marks a lesson complete, verifies 200.
func TestCompleteHandler_HappyPath(t *testing.T) {
	h := newProgressHandler()
	rr := postJSON(h.CompleteHandler, models.CompleteRequest{
		UserID: "u1", CourseID: "genai-101", LessonNumber: 1,
	})
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
}

// TestResumeAndComplete tests the full A4 acceptance scenario:
// save slide → complete → resume returns 404 → course reflects progress.
func TestResumeAndComplete(t *testing.T) {
	s := store.NewMemStore()
	ph := &handlers.ProgressHandler{Store: s, Courses: testCourses}
	rh := &handlers.ResumeHandler{Store: s, Courses: testCourses}
	ch := &handlers.CourseHandler{Store: s, Courses: testCourses}

	// Save slide 4.
	rr := postJSON(ph.SlideHandler, models.SlideRequest{
		UserID: "u1", CourseID: "genai-101", LessonNumber: 1, Slide: 4,
	})
	if rr.Code != http.StatusOK {
		t.Fatalf("save slide: expected 200, got %d", rr.Code)
	}

	// Replay the identical request — should be idempotent.
	rr = postJSON(ph.SlideHandler, models.SlideRequest{
		UserID: "u1", CourseID: "genai-101", LessonNumber: 1, Slide: 4,
	})
	if rr.Code != http.StatusOK {
		t.Fatalf("replay slide: expected 200, got %d", rr.Code)
	}

	// Resume must return 4.
	req := httptest.NewRequest(http.MethodGet, "/resume/u1/genai-101/1", nil)
	rr = httptest.NewRecorder()
	rh.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("resume: expected 200, got %d", rr.Code)
	}
	var resp models.SlideResponse
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.Slide != 4 {
		t.Fatalf("resume: expected slide=4, got %d", resp.Slide)
	}

	// Complete the lesson.
	rr = postJSON(ph.CompleteHandler, models.CompleteRequest{
		UserID: "u1", CourseID: "genai-101", LessonNumber: 1,
	})
	if rr.Code != http.StatusOK {
		t.Fatalf("complete: expected 200, got %d", rr.Code)
	}

	// Resume must now return 404.
	req = httptest.NewRequest(http.MethodGet, "/resume/u1/genai-101/1", nil)
	rr = httptest.NewRecorder()
	rh.ServeHTTP(rr, req)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("resume after complete: expected 404, got %d", rr.Code)
	}

	// Course progress must reflect 1/10 completed.
	req = httptest.NewRequest(http.MethodGet, "/course/u1/genai-101", nil)
	rr = httptest.NewRecorder()
	ch.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("course: expected 200, got %d", rr.Code)
	}
	var prog map[string]any
	json.NewDecoder(rr.Body).Decode(&prog)
	if prog["completed"].(float64) != 1 || prog["total"].(float64) != 10 {
		t.Fatalf("course progress: expected 1/10, got %v/%v", prog["completed"], prog["total"])
	}
}

// TestCertificateMonotonic completes all 10 lessons, verifies certificate,
// then replays old requests and checks certificate stays true.
func TestCertificateMonotonic(t *testing.T) {
	s := store.NewMemStore()
	ph := &handlers.ProgressHandler{Store: s, Courses: testCourses}
	ch := &handlers.CourseHandler{Store: s, Courses: testCourses}

	for i := 1; i <= 10; i++ {
		rr := postJSON(ph.CompleteHandler, models.CompleteRequest{
			UserID: "u1", CourseID: "genai-101", LessonNumber: i,
		})
		if rr.Code != http.StatusOK {
			t.Fatalf("complete lesson %d: got %d", i, rr.Code)
		}
	}

	checkCert := func(label string) {
		req := httptest.NewRequest(http.MethodGet, "/course/u1/genai-101", nil)
		rr := httptest.NewRecorder()
		ch.ServeHTTP(rr, req)
		var prog map[string]any
		json.NewDecoder(rr.Body).Decode(&prog)
		if prog["certificate"] != true {
			t.Fatalf("%s: certificate should be true, got %v", label, prog["certificate"])
		}
	}

	checkCert("after completion")

	// Replay all completes.
	for i := 1; i <= 10; i++ {
		postJSON(ph.CompleteHandler, models.CompleteRequest{
			UserID: "u1", CourseID: "genai-101", LessonNumber: i,
		})
	}

	checkCert("after replay")
}
