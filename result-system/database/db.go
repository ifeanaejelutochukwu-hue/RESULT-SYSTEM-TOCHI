// Package database handles all database initialization, connection, and migration logic.
// It uses SQLite via the go-sqlite3 driver and the standard database/sql package.
package database

import (
	"database/sql"
	"log"
	"os"

	_ "modernc.org/sqlite" // Pure-Go SQLite driver (no CGO required)
)

// DB is the global database connection pool used across the application.
var DB *sql.DB

// Init opens the SQLite database file and creates all required tables if they don't exist.
// It also enables foreign key support which SQLite disables by default.
func Init() {
	// Ensure the data directory exists
	if err := os.MkdirAll("./data", os.ModePerm); err != nil {
		log.Fatalf("Failed to create data directory: %v", err)
	}

	var err error
	DB, err = sql.Open("sqlite", "./data/school.db?_pragma=foreign_keys(1)")
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}

	// Verify the connection is alive
	if err = DB.Ping(); err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}

	log.Println("Database connected successfully.")
	migrate()
}

// migrate creates all required tables and seeds initial data if needed.
// Uses CREATE TABLE IF NOT EXISTS so it is safe to call on every startup.
func migrate() {
	queries := []string{
		// Academic Sessions (e.g., 2023/2024)
		`CREATE TABLE IF NOT EXISTS academic_sessions (
			id        INTEGER PRIMARY KEY AUTOINCREMENT,
			name      TEXT NOT NULL UNIQUE,
			is_active INTEGER NOT NULL DEFAULT 0
		);`,

		// Semesters belong to an academic session (e.g., First Semester 2023/2024)
		`CREATE TABLE IF NOT EXISTS semesters (
			id                  INTEGER PRIMARY KEY AUTOINCREMENT,
			academic_session_id INTEGER NOT NULL,
			name                TEXT NOT NULL,
			is_active           INTEGER NOT NULL DEFAULT 0,
			FOREIGN KEY (academic_session_id) REFERENCES academic_sessions(id) ON DELETE CASCADE
		);`,

		// Students table
		`CREATE TABLE IF NOT EXISTS students (
			id           INTEGER PRIMARY KEY AUTOINCREMENT,
			matric_no    TEXT NOT NULL UNIQUE,
			full_name    TEXT NOT NULL,
			department   TEXT NOT NULL,
			level        TEXT NOT NULL,
			created_at   DATETIME DEFAULT CURRENT_TIMESTAMP
		);`,

		// Courses table
		`CREATE TABLE IF NOT EXISTS courses (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			course_code TEXT NOT NULL UNIQUE,
			title       TEXT NOT NULL,
			unit_load   INTEGER NOT NULL,
			created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
		);`,

		// Results table — links a student to a course in a specific semester
		`CREATE TABLE IF NOT EXISTS results (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			student_id  INTEGER NOT NULL,
			course_id   INTEGER NOT NULL,
			semester_id INTEGER NOT NULL,
			score       REAL NOT NULL,
			grade       TEXT NOT NULL,
			grade_point REAL NOT NULL,
			created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (student_id)  REFERENCES students(id)  ON DELETE CASCADE,
			FOREIGN KEY (course_id)   REFERENCES courses(id)   ON DELETE CASCADE,
			FOREIGN KEY (semester_id) REFERENCES semesters(id) ON DELETE CASCADE,
			UNIQUE(student_id, course_id, semester_id)
		);`,
	}

	for _, q := range queries {
		if _, err := DB.Exec(q); err != nil {
			log.Fatalf("Migration failed:\n%s\nError: %v", q, err)
		}
	}

	// Seed a default academic session and semesters if none exist
	seedDefaults()
	log.Println("Database migration completed.")
}

// seedDefaults inserts a starter academic session so the app works out of the box.
func seedDefaults() {
	var count int
	DB.QueryRow("SELECT COUNT(*) FROM academic_sessions").Scan(&count)
	if count > 0 {
		return // already seeded
	}

	res, err := DB.Exec("INSERT INTO academic_sessions (name, is_active) VALUES (?, 1)", "2023/2024")
	if err != nil {
		log.Printf("Seed session error: %v", err)
		return
	}
	sessionID, _ := res.LastInsertId()

	semesters := []string{"First Semester", "Second Semester"}
	for i, name := range semesters {
		active := 0
		if i == 0 {
			active = 1
		}
		DB.Exec("INSERT INTO semesters (academic_session_id, name, is_active) VALUES (?, ?, ?)",
			sessionID, name, active)
	}
	log.Println("Default academic session and semesters seeded.")
}
