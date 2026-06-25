package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"result-system/database"
	"result-system/models"
)

// HandleSessions handles GET /api/sessions and POST /api/sessions
func HandleSessions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getSessions(w, r)
	case http.MethodPost:
		createSession(w, r)
	default:
		jsonError(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// HandleSessionActions handles PUT /api/sessions/{id}/activate
func HandleSessionActions(w http.ResponseWriter, r *http.Request) {
	// URL pattern: /api/sessions/{id}/activate
	path := strings.TrimPrefix(r.URL.Path, "/api/sessions/")
	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		jsonError(w, "Invalid path", http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(parts[0])
	if err != nil {
		jsonError(w, "Invalid session ID", http.StatusBadRequest)
		return
	}
	action := parts[1]

	if r.Method == http.MethodPut && action == "activate" {
		activateSession(w, r, id)
		return
	}
	jsonError(w, "Not found", http.StatusNotFound)
}

// HandleCreateSemester handles POST /api/semesters/create
func HandleCreateSemester(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var input struct {
		AcademicSessionID int    `json:"academic_session_id"`
		Name              string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		jsonError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if input.AcademicSessionID == 0 || input.Name == "" {
		jsonError(w, "academic_session_id and name are required", http.StatusBadRequest)
		return
	}

	res, err := database.DB.Exec(
		"INSERT INTO semesters (academic_session_id, name, is_active) VALUES (?, ?, 0)",
		input.AcademicSessionID, input.Name,
	)
	if err != nil {
		jsonError(w, "Failed to create semester", http.StatusInternalServerError)
		return
	}
	newID, _ := res.LastInsertId()
	jsonResponse(w, models.Semester{
		ID:                int(newID),
		AcademicSessionID: input.AcademicSessionID,
		Name:              input.Name,
	}, http.StatusCreated)
}

func getSessions(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query(
		"SELECT id, name, is_active FROM academic_sessions ORDER BY id DESC",
	)
	if err != nil {
		jsonError(w, "Failed to fetch sessions", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var sessions []models.AcademicSession
	for rows.Next() {
		var s models.AcademicSession
		var isActive int
		if err := rows.Scan(&s.ID, &s.Name, &isActive); err != nil {
			continue
		}
		s.IsActive = isActive == 1
		sessions = append(sessions, s)
	}
	if sessions == nil {
		sessions = []models.AcademicSession{}
	}
	jsonResponse(w, sessions, http.StatusOK)
}

func createSession(w http.ResponseWriter, r *http.Request) {
	var s models.AcademicSession
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		jsonError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if s.Name == "" {
		jsonError(w, "Session name is required", http.StatusBadRequest)
		return
	}

	res, err := database.DB.Exec(
		"INSERT INTO academic_sessions (name, is_active) VALUES (?, 0)", s.Name,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			jsonError(w, "Session already exists", http.StatusConflict)
			return
		}
		jsonError(w, "Failed to create session", http.StatusInternalServerError)
		return
	}
	newID, _ := res.LastInsertId()
	s.ID = int(newID)
	jsonResponse(w, s, http.StatusCreated)
}

func activateSession(w http.ResponseWriter, r *http.Request, id int) {
	// Deactivate all, then activate the chosen one
	database.DB.Exec("UPDATE academic_sessions SET is_active = 0")
	database.DB.Exec("UPDATE academic_sessions SET is_active = 1 WHERE id = ?", id)
	jsonResponse(w, map[string]string{"message": "Session activated"}, http.StatusOK)
}
