package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/tdnshah/mlacademy/service/courses"
	"github.com/tdnshah/mlacademy/service/handlers"
	"github.com/tdnshah/mlacademy/service/store"
)

func main() {
	coursesPath := os.Getenv("COURSES_FILE")
	if coursesPath == "" {
		// Default: look for courses.json one directory up (repo root) when
		// running with `go run ./...` from the service/ directory.
		coursesPath = filepath.Join("..", "assignment-files", "courses.json")
	}

	courseMap, err := courses.Load(coursesPath)
	if err != nil {
		log.Fatalf("loading courses: %v", err)
	}
	log.Printf("loaded %d course(s)", len(courseMap))

	s := store.NewMemStore()

	progressH := &handlers.ProgressHandler{Store: s, Courses: courseMap}
	resumeH := &handlers.ResumeHandler{Store: s, Courses: courseMap}
	courseH := &handlers.CourseHandler{Store: s, Courses: courseMap}

	mux := http.NewServeMux()
	mux.HandleFunc("/progress/slide", progressH.SlideHandler)
	mux.HandleFunc("/progress/complete", progressH.CompleteHandler)
	mux.Handle("/resume/", resumeH)
	mux.Handle("/course/", courseH)

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	log.Printf("listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
