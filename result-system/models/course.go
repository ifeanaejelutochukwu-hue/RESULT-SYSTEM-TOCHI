package models

// Course represents an academic course offered by the university.
type Course struct {
	ID         int    `json:"id"`
	CourseCode string `json:"course_code"`
	Title      string `json:"title"`
	UnitLoad   int    `json:"unit_load"`
	CreatedAt  string `json:"created_at"`
}
