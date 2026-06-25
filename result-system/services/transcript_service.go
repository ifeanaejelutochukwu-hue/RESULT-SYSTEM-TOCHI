package services

import (
	"database/sql"
	"fmt"
	"math"
	"result-system/models"
)

// GetRanking fetches all students and sorts them by CGPA descending.
// It computes each student's CGPA from their results on the fly.
func GetRanking(db *sql.DB) ([]models.RankingEntry, error) {
	// Fetch all students
	rows, err := db.Query(
		"SELECT id, matric_no, full_name, department, level FROM students ORDER BY full_name",
	)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch students: %w", err)
	}
	defer rows.Close()

	var entries []models.RankingEntry

	for rows.Next() {
		var s models.Student
		if err := rows.Scan(&s.ID, &s.MatricNo, &s.FullName, &s.Department, &s.Level); err != nil {
			continue
		}

		// Compute CGPA for this student
		cgpa, totalUnits, err := computeStudentCGPA(db, s.ID)
		if err != nil || totalUnits == 0 {
			continue // skip students with no results yet
		}

		entries = append(entries, models.RankingEntry{
			StudentID:  s.ID,
			MatricNo:   s.MatricNo,
			FullName:   s.FullName,
			Department: s.Department,
			Level:      s.Level,
			CGPA:       cgpa,
			TotalUnits: totalUnits,
		})
	}

	// Sort by CGPA descending (bubble sort — simple for a student project)
	for i := 0; i < len(entries); i++ {
		for j := i + 1; j < len(entries); j++ {
			if entries[j].CGPA > entries[i].CGPA {
				entries[i], entries[j] = entries[j], entries[i]
			}
		}
	}

	// Assign rank positions
	for i := range entries {
		entries[i].Rank = i + 1
	}

	return entries, nil
}

// computeStudentCGPA calculates a student's CGPA from database results.
// Returns (cgpa, totalUnits, error).
func computeStudentCGPA(db *sql.DB, studentID int) (float64, int, error) {
	query := `
		SELECT r.grade_point, c.unit_load
		FROM results r
		JOIN courses c ON c.id = r.course_id
		WHERE r.student_id = ?
	`
	rows, err := db.Query(query, studentID)
	if err != nil {
		return 0, 0, err
	}
	defer rows.Close()

	totalQP := 0.0
	totalUnits := 0

	for rows.Next() {
		var gp float64
		var units int
		if err := rows.Scan(&gp, &units); err != nil {
			continue
		}
		totalQP += gp * float64(units)
		totalUnits += units
	}

	if totalUnits == 0 {
		return 0, 0, nil
	}

	cgpa := math.Round((totalQP/float64(totalUnits))*100) / 100
	return cgpa, totalUnits, nil
}

// GetDashboardStats returns summary counts for the dashboard.
func GetDashboardStats(db *sql.DB) (models.DashboardStats, error) {
	var stats models.DashboardStats

	db.QueryRow("SELECT COUNT(*) FROM students").Scan(&stats.TotalStudents)
	db.QueryRow("SELECT COUNT(*) FROM courses").Scan(&stats.TotalCourses)
	db.QueryRow("SELECT COUNT(*) FROM results").Scan(&stats.TotalResults)

	// Compute average CGPA across all students with results
	rows, err := db.Query("SELECT DISTINCT student_id FROM results")
	if err != nil {
		return stats, nil
	}
	defer rows.Close()

	totalCGPA := 0.0
	count := 0

	for rows.Next() {
		var sid int
		rows.Scan(&sid)
		cgpa, units, _ := computeStudentCGPA(db, sid)
		if units > 0 {
			totalCGPA += cgpa
			count++
		}
	}

	if count > 0 {
		avg := math.Round((totalCGPA/float64(count))*100) / 100
		stats.AverageGPA = avg
	}

	return stats, nil
}
