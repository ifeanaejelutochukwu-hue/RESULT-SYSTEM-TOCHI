// Package services contains the core business logic of the application.
// It is independent of HTTP — these functions can be tested and reused easily.
package services

// GradeResult holds the letter grade and numeric grade point for a score.
type GradeResult struct {
	Grade      string
	GradePoint float64
}

// CalculateGrade applies the university grading scale to a raw score (0–100).
// This is the standard Nigerian university 5-point grading system.
//
// Grading Scale:
//   A  = 70–100 → 5.0
//   B  = 60–69  → 4.0
//   C  = 50–59  → 3.0
//   D  = 45–49  → 2.0
//   E  = 40–44  → 1.0
//   F  = 0–39   → 0.0
func CalculateGrade(score float64) GradeResult {
	switch {
	case score >= 70:
		return GradeResult{Grade: "A", GradePoint: 5.0}
	case score >= 60:
		return GradeResult{Grade: "B", GradePoint: 4.0}
	case score >= 50:
		return GradeResult{Grade: "C", GradePoint: 3.0}
	case score >= 45:
		return GradeResult{Grade: "D", GradePoint: 2.0}
	case score >= 40:
		return GradeResult{Grade: "E", GradePoint: 1.0}
	default:
		return GradeResult{Grade: "F", GradePoint: 0.0}
	}
}

// ClassificationFromCGPA returns the degree class based on CGPA (5-point scale).
func ClassificationFromCGPA(cgpa float64) string {
	switch {
	case cgpa >= 4.50:
		return "First Class Honours"
	case cgpa >= 3.50:
		return "Second Class Upper"
	case cgpa >= 2.40:
		return "Second Class Lower"
	case cgpa >= 1.50:
		return "Third Class"
	default:
		return "Pass"
	}
}
