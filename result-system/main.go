package main

import (
	"log"
	"net/http"

	"result-system/database"
	"result-system/handlers"
)

func main() {
	// Initialize the SQLite database and run migrations
	database.Init()

	// Set up the HTTP multiplexer (router)
	mux := http.NewServeMux()

	// Serve static files (CSS, JS) from the /static/ directory
	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// --- Page Routes (HTML rendering) ---
	mux.HandleFunc("/", handlers.Dashboard)
	mux.HandleFunc("/students", handlers.StudentsPage)
	mux.HandleFunc("/courses", handlers.CoursesPage)
	mux.HandleFunc("/results", handlers.ResultsPage)
	mux.HandleFunc("/transcript", handlers.TranscriptPage)
	mux.HandleFunc("/ranking",    handlers.RankingPage)
	mux.HandleFunc("/sessions",   handlers.SessionsPage)

	// --- API Routes for Students ---
	mux.HandleFunc("/api/students", handlers.HandleStudents)         // GET all, POST create
	mux.HandleFunc("/api/students/", handlers.HandleStudentByID)     // GET one, PUT update, DELETE

	// --- API Routes for Courses ---
	mux.HandleFunc("/api/courses", handlers.HandleCourses)           // GET all, POST create
	mux.HandleFunc("/api/courses/", handlers.HandleCourseByID)       // GET one, PUT update, DELETE

	// --- API Routes for Results ---
	mux.HandleFunc("/api/results", handlers.HandleResults)           // GET all, POST create
	mux.HandleFunc("/api/results/", handlers.HandleResultByID)       // GET one, PUT update, DELETE

	// --- API Routes for Semesters ---
	mux.HandleFunc("/api/semesters", handlers.HandleSemesters)           // GET all semesters
	mux.HandleFunc("/api/semesters/create", handlers.HandleCreateSemester) // POST create semester

	// --- API Routes for Academic Sessions ---
	mux.HandleFunc("/api/sessions", handlers.HandleSessions)             // GET all, POST create
	mux.HandleFunc("/api/sessions/", handlers.HandleSessionActions)      // PUT activate

	// --- API Routes for Transcript and GPA ---
	mux.HandleFunc("/api/transcript/", handlers.GetTranscript)       // GET transcript by student ID
	mux.HandleFunc("/api/ranking", handlers.GetRanking)              // GET all students ranked by CGPA
	mux.HandleFunc("/api/dashboard", handlers.GetDashboardStats)     // GET dashboard summary stats

	// Start the HTTP server
	log.Println("Result Management System running on http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
