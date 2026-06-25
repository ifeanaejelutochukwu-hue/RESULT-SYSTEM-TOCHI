// Package models defines the data structures (structs) that map to database tables.
package models

// Student represents a student record in the university system.
type Student struct {
	ID         int    `json:"id"`
	MatricNo   string `json:"matric_no"`
	FullName   string `json:"full_name"`
	Department string `json:"department"`
	Level      string `json:"level"`
	CreatedAt  string `json:"created_at"`
}

// AcademicSession represents a school year, e.g., "2023/2024".
type AcademicSession struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	IsActive bool   `json:"is_active"`
}

// Semester represents a period within an academic session, e.g., "First Semester".
type Semester struct {
	ID                  int    `json:"id"`
	AcademicSessionID   int    `json:"academic_session_id"`
	Name                string `json:"name"`
	SessionName         string `json:"session_name,omitempty"`
	IsActive            bool   `json:"is_active"`
}
