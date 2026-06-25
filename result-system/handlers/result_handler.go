package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"result-system/database"
	"result-system/models"
	"result-system/services"
)

// HandleResults handles GET /api/results and POST /api/results
func HandleResults(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getResults(w, r)
	case http.MethodPost:
		createResult(w, r)
	default:
		jsonError(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// HandleResultByID handles GET, PUT, DELETE on /api/results/{id}
func HandleResultByID(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/results/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		jsonError(w, "Result ID required", http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(parts[0])
	if err != nil {
		jsonError(w, "Invalid result ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		getResultByID(w, r, id)
	case http.MethodPut:
		updateResult(w, r, id)
	case http.MethodDelete:
		deleteResult(w, r, id)
	default:
		jsonError(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func getResults(w http.ResponseWriter, r *http.Request) {
	// Support filtering by student_id via query param
	studentID := r.URL.Query().Get("student_id")

	query := `
		SELECT r.id, r.student_id, r.course_id, r.semester_id,
		       r.score, r.grade, r.grade_point, r.created_at,
		       st.full_name, st.matric_no,
		       c.course_code, c.title, c.unit_load,
		       s.name AS semester_name
		FROM results r
		JOIN students  st ON st.id = r.student_id
		JOIN courses   c  ON c.id  = r.course_id
		JOIN semesters s  ON s.id  = r.semester_id
	`
	args := []interface{}{}
	if studentID != "" {
		query += " WHERE r.student_id = ?"
		args = append(args, studentID)
	}
	query += " ORDER BY st.full_name, s.id, c.course_code"

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		jsonError(w, "Failed to fetch results", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var results []models.Result
	for rows.Next() {
		var res models.Result
		if err := rows.Scan(
			&res.ID, &res.StudentID, &res.CourseID, &res.SemesterID,
			&res.Score, &res.Grade, &res.GradePoint, &res.CreatedAt,
			&res.StudentName, &res.MatricNo,
			&res.CourseCode, &res.CourseTitle, &res.UnitLoad,
			&res.SemesterName,
		); err != nil {
			continue
		}
		results = append(results, res)
	}
	if results == nil {
		results = []models.Result{}
	}
	jsonResponse(w, results, http.StatusOK)
}

func getResultByID(w http.ResponseWriter, r *http.Request, id int) {
	query := `
		SELECT r.id, r.student_id, r.course_id, r.semester_id,
		       r.score, r.grade, r.grade_point, r.created_at,
		       st.full_name, st.matric_no,
		       c.course_code, c.title, c.unit_load,
		       s.name
		FROM results r
		JOIN students  st ON st.id = r.student_id
		JOIN courses   c  ON c.id  = r.course_id
		JOIN semesters s  ON s.id  = r.semester_id
		WHERE r.id = ?
	`
	var res models.Result
	err := database.DB.QueryRow(query, id).Scan(
		&res.ID, &res.StudentID, &res.CourseID, &res.SemesterID,
		&res.Score, &res.Grade, &res.GradePoint, &res.CreatedAt,
		&res.StudentName, &res.MatricNo,
		&res.CourseCode, &res.CourseTitle, &res.UnitLoad,
		&res.SemesterName,
	)
	if err == sql.ErrNoRows {
		jsonError(w, "Result not found", http.StatusNotFound)
		return
	}
	if err != nil {
		jsonError(w, "Database error", http.StatusInternalServerError)
		return
	}
	jsonResponse(w, res, http.StatusOK)
}

// createResult accepts JSON with student_id, course_id, semester_id, score.
// It automatically calculates grade and grade_point using the grade service.
func createResult(w http.ResponseWriter, r *http.Request) {
	var input struct {
		StudentID  int     `json:"student_id"`
		CourseID   int     `json:"course_id"`
		SemesterID int     `json:"semester_id"`
		Score      float64 `json:"score"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		jsonError(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if input.StudentID == 0 || input.CourseID == 0 || input.SemesterID == 0 {
		jsonError(w, "student_id, course_id, and semester_id are required", http.StatusBadRequest)
		return
	}
	if input.Score < 0 || input.Score > 100 {
		jsonError(w, "Score must be between 0 and 100", http.StatusBadRequest)
		return
	}

	// Automatically derive grade and grade_point from score
	gr := services.CalculateGrade(input.Score)

	dbRes, err := database.DB.Exec(
		`INSERT INTO results (student_id, course_id, semester_id, score, grade, grade_point)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		input.StudentID, input.CourseID, input.SemesterID, input.Score, gr.Grade, gr.GradePoint,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			jsonError(w, "Result for this student/course/semester already exists", http.StatusConflict)
			return
		}
		jsonError(w, "Failed to save result", http.StatusInternalServerError)
		return
	}

	newID, _ := dbRes.LastInsertId()
	result := models.Result{
		ID:         int(newID),
		StudentID:  input.StudentID,
		CourseID:   input.CourseID,
		SemesterID: input.SemesterID,
		Score:      input.Score,
		Grade:      gr.Grade,
		GradePoint: gr.GradePoint,
	}
	jsonResponse(w, result, http.StatusCreated)
}

func updateResult(w http.ResponseWriter, r *http.Request, id int) {
	var input struct {
		Score float64 `json:"score"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		jsonError(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}
	if input.Score < 0 || input.Score > 100 {
		jsonError(w, "Score must be between 0 and 100", http.StatusBadRequest)
		return
	}

	gr := services.CalculateGrade(input.Score)

	_, err := database.DB.Exec(
		"UPDATE results SET score = ?, grade = ?, grade_point = ? WHERE id = ?",
		input.Score, gr.Grade, gr.GradePoint, id,
	)
	if err != nil {
		jsonError(w, "Failed to update result", http.StatusInternalServerError)
		return
	}

	jsonResponse(w, map[string]interface{}{
		"id":          id,
		"score":       input.Score,
		"grade":       gr.Grade,
		"grade_point": gr.GradePoint,
	}, http.StatusOK)
}

func deleteResult(w http.ResponseWriter, r *http.Request, id int) {
	_, err := database.DB.Exec("DELETE FROM results WHERE id = ?", id)
	if err != nil {
		jsonError(w, "Failed to delete result", http.StatusInternalServerError)
		return
	}
	jsonResponse(w, map[string]string{"message": "Result deleted successfully"}, http.StatusOK)
}
