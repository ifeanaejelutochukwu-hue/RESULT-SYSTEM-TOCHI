# UniResult — Result Processing & Transcript Management System

A full-featured academic result management system built with **Go (Golang)**, **SQLite**, **HTML templates**, and **vanilla JavaScript**. Designed as a real-world structured student project for universities and polytechnics.

---

## Features

| Feature | Description |
|---|---|
| Dashboard | Summary cards: total students, courses, results, average CGPA |
| Student Management | Add, edit, delete, and search students |
| Course Management | Add, edit, delete, and search courses |
| Result Processing | Enter scores — grade and grade point auto-calculated |
| GPA Calculation | Automatic per-semester GPA computation |
| CGPA Calculation | Cumulative GPA across all semesters |
| Transcript | Full printable academic transcript per student |
| Class Ranking | All students ranked by CGPA with degree class |
| Search | Client-side and server-side search across all tables |
| Responsive UI | Works on desktop, tablet, and mobile |

---

## How to Run

### Prerequisites
- Go 1.21+ installed
- **No CGO or GCC required** — the project uses `modernc.org/sqlite`, a pure-Go SQLite driver

### Steps

```bash
# 1. Clone or unzip the project
cd result-system

# 2. Download dependencies
go mod tidy

# 3. Run the server
go run main.go

# 4. Open your browser
# http://localhost:8080
```

The SQLite database is auto-created at `data/school.db` on first run. No manual setup needed.

---

## Folder Structure

```
result-system/
├── main.go                    ← Entry point: starts the server, registers routes
├── go.mod                     ← Go module dependencies
├── database/
│   └── db.go                  ← DB connection, table creation (migration), seed data
├── models/
│   ├── student.go             ← Student, AcademicSession, Semester structs
│   ├── course.go              ← Course struct
│   └── result.go              ← Result, Transcript, RankingEntry, DashboardStats structs
├── handlers/
│   ├── page_handler.go        ← Renders HTML pages, shared JSON helpers
│   ├── student_handler.go     ← REST API for /api/students
│   ├── course_handler.go      ← REST API for /api/courses
│   ├── result_handler.go      ← REST API for /api/results
│   ├── semester_handler.go    ← REST API for /api/semesters
│   └── transcript_handler.go ← REST API for /api/transcript, /api/ranking, /api/dashboard
├── services/
│   ├── grade_service.go       ← CalculateGrade(), ClassificationFromCGPA()
│   ├── gpa_service.go         ← GPAService interface + GPA/CGPA calculation logic
│   └── transcript_service.go ← GetStudentTranscript(), GetRanking(), GetDashboardStats()
├── templates/
│   ├── layout.html            ← Base HTML layout with sidebar navigation
│   ├── dashboard.html         ← Dashboard page content
│   ├── students.html          ← Students management page
│   ├── courses.html           ← Courses management page
│   ├── results.html           ← Result entry page
│   ├── transcript.html        ← Transcript viewer + print page
│   └── ranking.html           ← Class ranking table
├── static/
│   ├── css/style.css          ← All styles (blue/white/gray academic theme)
│   └── js/app.js              ← Shared JS utilities (modals, toasts, escaping)
└── data/
    └── school.db              ← SQLite database (auto-created)
```

---

## Database Schema

### `academic_sessions`
| Column | Type | Description |
|---|---|---|
| id | INTEGER PK | Auto ID |
| name | TEXT UNIQUE | e.g., "2023/2024" |
| is_active | INTEGER | 1 = current session |

### `semesters`
| Column | Type | Description |
|---|---|---|
| id | INTEGER PK | Auto ID |
| academic_session_id | INTEGER FK | Links to academic_sessions |
| name | TEXT | e.g., "First Semester" |
| is_active | INTEGER | 1 = current semester |

### `students`
| Column | Type | Description |
|---|---|---|
| id | INTEGER PK | Auto ID |
| matric_no | TEXT UNIQUE | e.g., "FP/CSC/2021/001" |
| full_name | TEXT | Student's full name |
| department | TEXT | e.g., "Computer Science" |
| level | TEXT | e.g., "200" |
| created_at | DATETIME | Timestamp |

### `courses`
| Column | Type | Description |
|---|---|---|
| id | INTEGER PK | Auto ID |
| course_code | TEXT UNIQUE | e.g., "CSC201" |
| title | TEXT | e.g., "Data Structures" |
| unit_load | INTEGER | Credit units (1–6) |
| created_at | DATETIME | Timestamp |

### `results`
| Column | Type | Description |
|---|---|---|
| id | INTEGER PK | Auto ID |
| student_id | INTEGER FK | Links to students |
| course_id | INTEGER FK | Links to courses |
| semester_id | INTEGER FK | Links to semesters |
| score | REAL | Raw score (0–100) |
| grade | TEXT | A, B, C, D, E, or F |
| grade_point | REAL | 5.0, 4.0, 3.0, 2.0, 1.0, or 0.0 |
| created_at | DATETIME | Timestamp |

**Relationships:**
- A **student** can have many **results**
- A **course** can appear in many **results**
- A **result** belongs to exactly one **student**, one **course**, and one **semester**
- A **semester** belongs to one **academic session**
- One student cannot have duplicate results for the same course in the same semester (UNIQUE constraint)

---

## GPA Calculation Logic

**Grading Scale (5-point system — Nigerian Polytechnic standard):**

| Score | Grade | Grade Point |
|---|---|---|
| 70–100 | A | 5.0 |
| 60–69  | B | 4.0 |
| 50–59  | C | 3.0 |
| 45–49  | D | 2.0 |
| 40–44  | E | 1.0 |
| 0–39   | F | 0.0 |

**Quality Point** for each course = `UnitLoad × GradePoint`

**GPA Formula:**
```
GPA = Sum of (UnitLoad × GradePoint) for all courses in a semester
      ────────────────────────────────────────────────────────────
      Sum of UnitLoads for all courses in that semester
```

**Example:**
| Course | Units | Grade | GP | QP |
|---|---|---|---|---|
| MTH101 | 3 | A | 5.0 | 15.0 |
| ENG101 | 2 | B | 4.0 | 8.0  |
| CSC101 | 3 | C | 3.0 | 9.0  |
| **Total** | **8** | | | **32.0** |

```
GPA = 32.0 / 8 = 4.00
```

---

## CGPA Calculation Logic

CGPA is **not** a simple average of semester GPAs. It is a **weighted average** across all semesters, giving proper weight to heavier semesters.

**Formula:**
```
CGPA = Sum of ALL Quality Points across ALL semesters
       ──────────────────────────────────────────────
       Sum of ALL Unit Loads across ALL semesters
```

**Why not average GPAs?** If Semester 1 had 8 units and Semester 2 had 20 units, averaging GPAs would unfairly treat them equally. The weighted formula gives more weight to the semester with more courses.

---

## Degree Classification

| CGPA Range | Class |
|---|---|
| 4.50 – 5.00 | First Class Honours |
| 3.50 – 4.49 | Second Class Upper |
| 2.40 – 3.49 | Second Class Lower |
| 1.50 – 2.39 | Third Class |
| 1.00 – 1.49 | Pass |

---

## API Endpoints

| Method | Endpoint | Description |
|---|---|---|
| GET | `/api/dashboard` | Dashboard statistics |
| GET | `/api/students` | List all students (supports `?q=search`) |
| POST | `/api/students` | Create a student |
| GET/PUT/DELETE | `/api/students/{id}` | Get, update, delete student |
| GET | `/api/courses` | List all courses |
| POST | `/api/courses` | Create a course |
| GET/PUT/DELETE | `/api/courses/{id}` | Get, update, delete course |
| GET | `/api/results` | List all results (supports `?student_id=`) |
| POST | `/api/results` | Enter a result (grade auto-calculated) |
| GET/PUT/DELETE | `/api/results/{id}` | Get, update, delete result |
| GET | `/api/semesters` | List all semesters |
| GET | `/api/transcript/{student_id}` | Full transcript with GPA/CGPA |
| GET | `/api/ranking` | All students ranked by CGPA |
