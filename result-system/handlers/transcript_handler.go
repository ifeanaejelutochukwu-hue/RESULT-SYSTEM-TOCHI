package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"result-system/database"
	"result-system/services"
)

// GetTranscript handles GET /api/transcript/{student_id}
// It returns the full academic transcript for a student as JSON.
func GetTranscript(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract student ID from URL path
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/transcript/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		jsonError(w, "Student ID required", http.StatusBadRequest)
		return
	}
	studentID, err := strconv.Atoi(parts[0])
	if err != nil {
		jsonError(w, "Invalid student ID", http.StatusBadRequest)
		return
	}

	transcript, err := services.GetStudentTranscript(database.DB, studentID)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}

	jsonResponse(w, transcript, http.StatusOK)
}

// GetRanking handles GET /api/ranking
// Returns all students ranked by CGPA in descending order.
func GetRanking(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ranking, err := services.GetRanking(database.DB)
	if err != nil {
		jsonError(w, "Failed to compute ranking", http.StatusInternalServerError)
		return
	}

	jsonResponse(w, ranking, http.StatusOK)
}

// GetDashboardStats handles GET /api/dashboard
// Returns aggregate statistics for the home dashboard.
func GetDashboardStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	stats, err := services.GetDashboardStats(database.DB)
	if err != nil {
		jsonError(w, "Failed to load dashboard stats", http.StatusInternalServerError)
		return
	}

	jsonResponse(w, stats, http.StatusOK)
}
