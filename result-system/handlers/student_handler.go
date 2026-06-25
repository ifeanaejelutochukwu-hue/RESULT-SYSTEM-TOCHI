// Package handlers contains HTTP handler functions that receive requests,
// call services, and return JSON or render HTML templates.
package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"result-system/database"
	"result-system/models"
)

// HandleStudents handles GET /api/students and POST /api/students
func HandleStudents(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getStudents(w, r)
	case http.MethodPost:
		createStudent(w, r)
	default:
		jsonError(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// HandleStudentByID handles GET, PUT, DELETE on /api/students/{id}
func HandleStudentByID(w http.ResponseWriter, r *http.Request) {
	// Extract the ID from the URL path, e.g., /api/students/5 → "5"
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/students/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		jsonError(w, "Student ID required", http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(parts[0])
	if err != nil {
		jsonError(w, "Invalid student ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		getStudentByID(w, r, id)
	case http.MethodPut:
		updateStudent(w, r, id)
	case http.MethodDelete:
		deleteStudent(w, r, id)
	default:
		jsonError(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func getStudents(w http.ResponseWriter, r *http.Request) {
	// Optional search filter via query param: /api/students?q=John
	search := r.URL.Query().Get("q")

	query := "SELECT id, matric_no, full_name, department, level, created_at FROM students"
	args := []interface{}{}

	if search != "" {
		query += " WHERE full_name LIKE ? OR matric_no LIKE ? OR department LIKE ?"
		like := "%" + search + "%"
		args = append(args, like, like, like)
	}
	query += " ORDER BY full_name"

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		jsonError(w, "Failed to fetch students", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var students []models.Student
	for rows.Next() {
		var s models.Student
		if err := rows.Scan(&s.ID, &s.MatricNo, &s.FullName, &s.Department, &s.Level, &s.CreatedAt); err != nil {
			continue
		}
		students = append(students, s)
	}
	if students == nil {
		students = []models.Student{}
	}
	jsonResponse(w, students, http.StatusOK)
}

func getStudentByID(w http.ResponseWriter, r *http.Request, id int) {
	var s models.Student
	err := database.DB.QueryRow(
		"SELECT id, matric_no, full_name, department, level, created_at FROM students WHERE id = ?", id,
	).Scan(&s.ID, &s.MatricNo, &s.FullName, &s.Department, &s.Level, &s.CreatedAt)

	if err == sql.ErrNoRows {
		jsonError(w, "Student not found", http.StatusNotFound)
		return
	}
	if err != nil {
		jsonError(w, "Database error", http.StatusInternalServerError)
		return
	}
	jsonResponse(w, s, http.StatusOK)
}

func createStudent(w http.ResponseWriter, r *http.Request) {
	var s models.Student
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		jsonError(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	// Basic validation
	if s.MatricNo == "" || s.FullName == "" || s.Department == "" || s.Level == "" {
		jsonError(w, "All fields (matric_no, full_name, department, level) are required", http.StatusBadRequest)
		return
	}

	res, err := database.DB.Exec(
		"INSERT INTO students (matric_no, full_name, department, level) VALUES (?, ?, ?, ?)",
		s.MatricNo, s.FullName, s.Department, s.Level,
	)
	if err != nil {
		// Check for unique constraint violation on matric_no
		if strings.Contains(err.Error(), "UNIQUE") {
			jsonError(w, "Matric number already exists", http.StatusConflict)
			return
		}
		jsonError(w, "Failed to create student", http.StatusInternalServerError)
		return
	}

	newID, _ := res.LastInsertId()
	s.ID = int(newID)
	jsonResponse(w, s, http.StatusCreated)
}

func updateStudent(w http.ResponseWriter, r *http.Request, id int) {
	var s models.Student
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		jsonError(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if s.FullName == "" || s.Department == "" || s.Level == "" {
		jsonError(w, "full_name, department, and level are required", http.StatusBadRequest)
		return
	}

	_, err := database.DB.Exec(
		"UPDATE students SET full_name = ?, department = ?, level = ? WHERE id = ?",
		s.FullName, s.Department, s.Level, id,
	)
	if err != nil {
		jsonError(w, "Failed to update student", http.StatusInternalServerError)
		return
	}
	s.ID = id
	jsonResponse(w, s, http.StatusOK)
}

func deleteStudent(w http.ResponseWriter, r *http.Request, id int) {
	_, err := database.DB.Exec("DELETE FROM students WHERE id = ?", id)
	if err != nil {
		jsonError(w, "Failed to delete student", http.StatusInternalServerError)
		return
	}
	jsonResponse(w, map[string]string{"message": "Student deleted successfully"}, http.StatusOK)
}
