package handlers

import (
	"encoding/json"
	"html/template"
	"net/http"
	"path/filepath"
)

// templateDir is the base directory where all HTML templates are stored.
const templateDir = "./templates"

// renderTemplate parses and executes an HTML template with the given data.
// layout.html is always included as the base template.
func renderTemplate(w http.ResponseWriter, name string, data interface{}) {
	tmpl, err := template.ParseFiles(
		filepath.Join(templateDir, "layout.html"),
		filepath.Join(templateDir, name),
	)
	if err != nil {
		http.Error(w, "Template error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		http.Error(w, "Render error: "+err.Error(), http.StatusInternalServerError)
	}
}

// --- Page Handlers ---

// Dashboard renders the main dashboard page.
func Dashboard(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	renderTemplate(w, "dashboard.html", map[string]string{"Title": "Dashboard"})
}

// StudentsPage renders the student management page.
func StudentsPage(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "students.html", map[string]string{"Title": "Students"})
}

// CoursesPage renders the course management page.
func CoursesPage(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "courses.html", map[string]string{"Title": "Courses"})
}

// ResultsPage renders the result entry and listing page.
func ResultsPage(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "results.html", map[string]string{"Title": "Results"})
}

// TranscriptPage renders the transcript viewer page.
func TranscriptPage(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "transcript.html", map[string]string{"Title": "Transcript"})
}

// RankingPage renders the class ranking page.
func RankingPage(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "ranking.html", map[string]string{"Title": "Class Ranking"})
}

// SessionsPage renders the academic sessions management page.
func SessionsPage(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "sessions.html", map[string]string{"Title": "Academic Sessions"})
}

// --- JSON Helpers ---

// jsonResponse writes a JSON-encoded response with the given status code.
func jsonResponse(w http.ResponseWriter, data interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// jsonError writes a JSON error message.
func jsonError(w http.ResponseWriter, message string, status int) {
	jsonResponse(w, map[string]string{"error": message}, status)
}
