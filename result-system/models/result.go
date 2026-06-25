package models

// Result stores the outcome of a student in a particular course for a given semester.
type Result struct {
	ID         int     `json:"id"`
	StudentID  int     `json:"student_id"`
	CourseID   int     `json:"course_id"`
	SemesterID int     `json:"semester_id"`
	Score      float64 `json:"score"`
	Grade      string  `json:"grade"`
	GradePoint float64 `json:"grade_point"`
	CreatedAt  string  `json:"created_at"`

	// Joined fields (populated via SQL JOIN — not stored directly in results table)
	StudentName  string `json:"student_name,omitempty"`
	MatricNo     string `json:"matric_no,omitempty"`
	CourseCode   string `json:"course_code,omitempty"`
	CourseTitle  string `json:"course_title,omitempty"`
	UnitLoad     int    `json:"unit_load,omitempty"`
	SemesterName string `json:"semester_name,omitempty"`
}

// TranscriptEntry holds one course row in a student's transcript.
type TranscriptEntry struct {
	CourseCode   string  `json:"course_code"`
	CourseTitle  string  `json:"course_title"`
	UnitLoad     int     `json:"unit_load"`
	Score        float64 `json:"score"`
	Grade        string  `json:"grade"`
	GradePoint   float64 `json:"grade_point"`
	QualityPoint float64 `json:"quality_point"` // unit_load × grade_point
	SemesterName string  `json:"semester_name"`
}

// SemesterSummary holds aggregated GPA data for one semester.
type SemesterSummary struct {
	SemesterName string            `json:"semester_name"`
	Courses      []TranscriptEntry `json:"courses"`
	TotalUnits   int               `json:"total_units"`
	TotalQP      float64           `json:"total_quality_points"`
	GPA          float64           `json:"gpa"`
}

// Transcript is the full academic record returned for a student.
type Transcript struct {
	Student          Student          `json:"student"`
	Semesters        []SemesterSummary `json:"semesters"`
	CGPA             float64           `json:"cgpa"`
	TotalUnitsEarned int               `json:"total_units_earned"`
}

// RankingEntry represents a student's position in the class ranking.
type RankingEntry struct {
	Rank       int     `json:"rank"`
	StudentID  int     `json:"student_id"`
	MatricNo   string  `json:"matric_no"`
	FullName   string  `json:"full_name"`
	Department string  `json:"department"`
	Level      string  `json:"level"`
	CGPA       float64 `json:"cgpa"`
	TotalUnits int     `json:"total_units"`
}

// DashboardStats holds summary statistics shown on the dashboard home page.
type DashboardStats struct {
	TotalStudents int     `json:"total_students"`
	TotalCourses  int     `json:"total_courses"`
	TotalResults  int     `json:"total_results"`
	AverageGPA    float64 `json:"average_gpa"`
}
