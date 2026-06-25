package services

import (
	"database/sql"
	"fmt"
	"math"
	"result-system/models"
)

// GPAService provides GPA and CGPA calculation capabilities.
// Using an interface here makes it easy to swap implementations or mock in tests.
type GPAService interface {
	CalculateGPA(results []models.TranscriptEntry) (gpa float64, totalUnits int, totalQP float64)
	CalculateCGPA(semesters []models.SemesterSummary) float64
}

// DefaultGPAService is the concrete implementation used in production.
type DefaultGPAService struct{}

// NewGPAService returns a new GPAService instance.
func NewGPAService() GPAService {
	return &DefaultGPAService{}
}

// CalculateGPA computes the GPA for a single semester.
//
// Formula:
//   Quality Point (QP) for each course = UnitLoad × GradePoint
//   GPA = Sum of all QPs / Sum of all UnitLoads
//
// Example:
//   MTH101 (3 units, A=5) → QP = 15
//   ENG101 (2 units, B=4) → QP =  8
//   Total Units = 5, Total QP = 23
//   GPA = 23 / 5 = 4.60
func (s *DefaultGPAService) CalculateGPA(results []models.TranscriptEntry) (float64, int, float64) {
	totalUnits := 0
	totalQP := 0.0

	for _, r := range results {
		qp := float64(r.UnitLoad) * r.GradePoint
		totalQP += qp
		totalUnits += r.UnitLoad
	}

	if totalUnits == 0 {
		return 0.0, 0, 0.0
	}

	gpa := totalQP / float64(totalUnits)
	// Round to 2 decimal places
	gpa = math.Round(gpa*100) / 100
	return gpa, totalUnits, totalQP
}

// CalculateCGPA computes the Cumulative GPA across all semesters.
//
// Formula:
//   CGPA = Sum of all Quality Points across all semesters
//          / Sum of all Unit Loads across all semesters
//
// This is NOT a simple average of semester GPAs — it is a weighted average
// that gives proper weight to semesters with more credit hours.
func (s *DefaultGPAService) CalculateCGPA(semesters []models.SemesterSummary) float64 {
	totalUnits := 0
	totalQP := 0.0

	for _, sem := range semesters {
		totalUnits += sem.TotalUnits
		totalQP += sem.TotalQP
	}

	if totalUnits == 0 {
		return 0.0
	}

	cgpa := totalQP / float64(totalUnits)
	return math.Round(cgpa*100) / 100
}

// GetStudentTranscript fetches all results for a student, groups them by semester,
// and computes GPA per semester and overall CGPA.
func GetStudentTranscript(db *sql.DB, studentID int) (*models.Transcript, error) {
	// 1. Fetch student info
	var student models.Student
	row := db.QueryRow(
		"SELECT id, matric_no, full_name, department, level FROM students WHERE id = ?",
		studentID,
	)
	if err := row.Scan(&student.ID, &student.MatricNo, &student.FullName,
		&student.Department, &student.Level); err != nil {
		return nil, fmt.Errorf("student not found: %w", err)
	}

	// 2. Fetch all results with course and semester info via JOIN
	query := `
		SELECT
			s.name        AS semester_name,
			c.course_code,
			c.title       AS course_title,
			c.unit_load,
			r.score,
			r.grade,
			r.grade_point
		FROM results r
		JOIN courses   c ON c.id = r.course_id
		JOIN semesters s ON s.id = r.semester_id
		WHERE r.student_id = ?
		ORDER BY s.id, c.course_code
	`
	rows, err := db.Query(query, studentID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch results: %w", err)
	}
	defer rows.Close()

	// 3. Group results by semester
	semesterMap := map[string]*models.SemesterSummary{}
	semesterOrder := []string{} // preserve insertion order

	for rows.Next() {
		var entry models.TranscriptEntry
		if err := rows.Scan(
			&entry.SemesterName,
			&entry.CourseCode,
			&entry.CourseTitle,
			&entry.UnitLoad,
			&entry.Score,
			&entry.Grade,
			&entry.GradePoint,
		); err != nil {
			return nil, err
		}
		entry.QualityPoint = float64(entry.UnitLoad) * entry.GradePoint

		if _, exists := semesterMap[entry.SemesterName]; !exists {
			semesterMap[entry.SemesterName] = &models.SemesterSummary{
				SemesterName: entry.SemesterName,
			}
			semesterOrder = append(semesterOrder, entry.SemesterName)
		}
		semesterMap[entry.SemesterName].Courses = append(
			semesterMap[entry.SemesterName].Courses, entry,
		)
	}

	// 4. Compute GPA for each semester
	svc := NewGPAService()
	var semesters []models.SemesterSummary
	totalUnitsEarned := 0

	for _, name := range semesterOrder {
		sem := semesterMap[name]
		gpa, units, qp := svc.CalculateGPA(sem.Courses)
		sem.GPA = gpa
		sem.TotalUnits = units
		sem.TotalQP = qp
		totalUnitsEarned += units
		semesters = append(semesters, *sem)
	}

	// 5. Compute CGPA
	cgpa := svc.CalculateCGPA(semesters)

	return &models.Transcript{
		Student:          student,
		Semesters:        semesters,
		CGPA:             cgpa,
		TotalUnitsEarned: totalUnitsEarned,
	}, nil
}
