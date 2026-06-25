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

// HandleCourses handles GET /api/courses and POST /api/courses
func HandleCourses(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getCourses(w, r)
	case http.MethodPost:
		createCourse(w, r)
	default:
		jsonError(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// HandleCourseByID handles GET, PUT, DELETE on /api/courses/{id}
func HandleCourseByID(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/courses/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		jsonError(w, "Course ID required", http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(parts[0])
	if err != nil {
		jsonError(w, "Invalid course ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		getCourseByID(w, r, id)
	case http.MethodPut:
		updateCourse(w, r, id)
	case http.MethodDelete:
		deleteCourse(w, r, id)
	default:
		jsonError(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func getCourses(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("q")

	query := "SELECT id, course_code, title, unit_load, created_at FROM courses"
	args := []interface{}{}

	if search != "" {
		query += " WHERE course_code LIKE ? OR title LIKE ?"
		like := "%" + search + "%"
		args = append(args, like, like)
	}
	query += " ORDER BY course_code"

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		jsonError(w, "Failed to fetch courses", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var courses []models.Course
	for rows.Next() {
		var c models.Course
		if err := rows.Scan(&c.ID, &c.CourseCode, &c.Title, &c.UnitLoad, &c.CreatedAt); err != nil {
			continue
		}
		courses = append(courses, c)
	}
	if courses == nil {
		courses = []models.Course{}
	}
	jsonResponse(w, courses, http.StatusOK)
}

func getCourseByID(w http.ResponseWriter, r *http.Request, id int) {
	var c models.Course
	err := database.DB.QueryRow(
		"SELECT id, course_code, title, unit_load, created_at FROM courses WHERE id = ?", id,
	).Scan(&c.ID, &c.CourseCode, &c.Title, &c.UnitLoad, &c.CreatedAt)

	if err == sql.ErrNoRows {
		jsonError(w, "Course not found", http.StatusNotFound)
		return
	}
	if err != nil {
		jsonError(w, "Database error", http.StatusInternalServerError)
		return
	}
	jsonResponse(w, c, http.StatusOK)
}

func createCourse(w http.ResponseWriter, r *http.Request) {
	var c models.Course
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		jsonError(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if c.CourseCode == "" || c.Title == "" || c.UnitLoad <= 0 {
		jsonError(w, "course_code, title, and unit_load (>0) are required", http.StatusBadRequest)
		return
	}

	res, err := database.DB.Exec(
		"INSERT INTO courses (course_code, title, unit_load) VALUES (?, ?, ?)",
		strings.ToUpper(c.CourseCode), c.Title, c.UnitLoad,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			jsonError(w, "Course code already exists", http.StatusConflict)
			return
		}
		jsonError(w, "Failed to create course", http.StatusInternalServerError)
		return
	}

	newID, _ := res.LastInsertId()
	c.ID = int(newID)
	c.CourseCode = strings.ToUpper(c.CourseCode)
	jsonResponse(w, c, http.StatusCreated)
}

func updateCourse(w http.ResponseWriter, r *http.Request, id int) {
	var c models.Course
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		jsonError(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if c.Title == "" || c.UnitLoad <= 0 {
		jsonError(w, "title and unit_load (>0) are required", http.StatusBadRequest)
		return
	}

	_, err := database.DB.Exec(
		"UPDATE courses SET title = ?, unit_load = ? WHERE id = ?",
		c.Title, c.UnitLoad, id,
	)
	if err != nil {
		jsonError(w, "Failed to update course", http.StatusInternalServerError)
		return
	}
	c.ID = id
	jsonResponse(w, c, http.StatusOK)
}

func deleteCourse(w http.ResponseWriter, r *http.Request, id int) {
	_, err := database.DB.Exec("DELETE FROM courses WHERE id = ?", id)
	if err != nil {
		jsonError(w, "Failed to delete course", http.StatusInternalServerError)
		return
	}
	jsonResponse(w, map[string]string{"message": "Course deleted successfully"}, http.StatusOK)
}
