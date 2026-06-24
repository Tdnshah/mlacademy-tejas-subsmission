package courses

import (
	"encoding/json"
	"fmt"
	"os"
)

type Course struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	LessonCount int    `json:"lessonCount"`
}

type coursesFile struct {
	Courses []Course `json:"courses"`
}

func Load(path string) (map[string]Course, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading courses file: %w", err)
	}

	var cf coursesFile
	if err := json.Unmarshal(data, &cf); err != nil {
		return nil, fmt.Errorf("parsing courses file: %w", err)
	}

	index := make(map[string]Course, len(cf.Courses))
	for _, c := range cf.Courses {
		index[c.ID] = c
	}
	return index, nil
}
