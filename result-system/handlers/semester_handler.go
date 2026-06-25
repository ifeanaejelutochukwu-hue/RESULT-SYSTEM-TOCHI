package handlers

import (
	"net/http"
	"result-system/database"
	"result-system/models"
)

// HandleSemesters handles GET /api/semesters
// Returns all semesters with their academic session name included.
func HandleSemesters(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	rows, err := database.DB.Query(`
		SELECT s.id, s.academic_session_id, s.name, s.is_active,
		       a.name AS session_name
		FROM semesters s
		JOIN academic_sessions a ON a.id = s.academic_session_id
		ORDER BY a.id, s.id
	`)
	if err != nil {
		jsonError(w, "Failed to fetch semesters", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var semesters []models.Semester
	for rows.Next() {
		var sem models.Semester
		var isActive int
		if err := rows.Scan(&sem.ID, &sem.AcademicSessionID, &sem.Name, &isActive, &sem.SessionName); err != nil {
			continue
		}
		sem.IsActive = isActive == 1
		semesters = append(semesters, sem)
	}
	if semesters == nil {
		semesters = []models.Semester{}
	}
	jsonResponse(w, semesters, http.StatusOK)
}
