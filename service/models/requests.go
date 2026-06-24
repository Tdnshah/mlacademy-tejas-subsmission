package models

type SlideRequest struct {
	UserID       string `json:"userId"`
	CourseID     string `json:"courseId"`
	LessonNumber int    `json:"lessonNumber"`
	Slide        int    `json:"slide"`
}

type CompleteRequest struct {
	UserID       string `json:"userId"`
	CourseID     string `json:"courseId"`
	LessonNumber int    `json:"lessonNumber"`
}

type SlideResponse struct {
	Slide int `json:"slide"`
}

type CourseProgressResponse struct {
	Completed   int     `json:"completed"`
	Total       int     `json:"total"`
	Percent     float64 `json:"percent"`
	Certificate bool    `json:"certificate"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
