# Project Defence Q&A Guide
## Result Processing and Transcript Management System

This document prepares you to confidently explain and defend every part of this project to lecturers, examiners, and employers.

---

## PART 1 — Purpose of Every Folder

### `main.go`
The entry point of the application. It does three things:
1. Calls `database.Init()` to connect to SQLite and create tables
2. Registers all URL routes with the HTTP multiplexer
3. Starts the web server on port 8080

**Why it matters:** In Go, every executable program has exactly one `main()` function. This is where the program "starts running."

---

### `database/`
Contains `db.go` — responsible for the SQLite database connection and table migration.

- `Init()` opens the database file at `data/school.db`
- `migrate()` creates tables using `CREATE TABLE IF NOT EXISTS` — meaning it's safe to run on every startup; it won't destroy existing data
- `seedDefaults()` inserts a starter academic session (2023/2024) automatically

**Why separate this?** Database setup code does not belong in business logic or HTTP handlers. Keeping it here makes the code maintainable and testable.

---

### `models/`
Contains Go `struct` definitions that mirror the database tables.

| File | What it defines |
|---|---|
| `student.go` | `Student`, `AcademicSession`, `Semester` |
| `course.go`  | `Course` |
| `result.go`  | `Result`, `TranscriptEntry`, `SemesterSummary`, `Transcript`, `RankingEntry`, `DashboardStats` |

**Why structs?** A struct in Go is like a blueprint for a data object. It tells the compiler exactly what fields a "Student" or "Course" has. Using structs instead of raw maps prevents bugs and makes the code self-documenting.

---

### `handlers/`
Contains HTTP handler functions — the "controllers" of the application. Each handler:
1. Reads the incoming HTTP request (method, URL, body)
2. Validates input
3. Calls the database or a service
4. Writes a JSON or HTML response

| File | Responsibility |
|---|---|
| `page_handler.go` | Renders HTML pages using Go templates |
| `student_handler.go` | CRUD operations for students via REST API |
| `course_handler.go` | CRUD operations for courses via REST API |
| `result_handler.go` | Result entry, update, delete via REST API |
| `semester_handler.go` | Read semesters (with session name) |
| `session_handler.go` | Manage academic sessions, activate a session |
| `transcript_handler.go` | Transcript, ranking, dashboard stats |

---

### `services/`
Contains pure business logic — no HTTP code, no database queries (except `gpa_service.go` and `transcript_service.go` which orchestrate DB calls).

| File | Responsibility |
|---|---|
| `grade_service.go` | `CalculateGrade(score)` → letter grade + grade point |
| `gpa_service.go` | `GPAService` interface + GPA/CGPA calculation logic |
| `transcript_service.go` | `GetStudentTranscript()`, `GetRanking()`, `GetDashboardStats()` |

**Why separate services?** The Single Responsibility Principle (SRP). Handlers should not contain math. Services should not know about HTTP. Separation makes code reusable and easier to test.

---

### `templates/`
Contains `.html` files rendered on the server. Go's `html/template` package is used.

| File | Page |
|---|---|
| `layout.html` | Base HTML with sidebar, header — wraps all pages |
| `dashboard.html` | Home page with stat cards |
| `students.html` | Student list, add/edit/delete with modals |
| `courses.html` | Course management |
| `results.html` | Result entry, grade preview, table |
| `transcript.html` | Full student transcript with print support |
| `ranking.html` | Class ranking table |
| `sessions.html` | Academic session & semester management |

---

### `static/`
Static files served directly to the browser.

- `css/style.css` — All visual styling. Uses CSS variables for the blue/white/gray theme.
- `js/app.js` — Shared JavaScript utilities: modal open/close, toast notifications, HTML escaping, the `api()` fetch wrapper.

---

### `data/`
Where SQLite creates and stores `school.db`. This folder is auto-created by the application.

---

## PART 2 — Database Relationships Explained

```
academic_sessions ──< semesters ──< results >── courses
                                        │
                                     students
```

- One **academic_session** has many **semesters** (one-to-many)
- One **semester** has many **results** (one-to-many)
- One **student** has many **results** (one-to-many)
- One **course** has many **results** (one-to-many)
- A **result** is the intersection of student + course + semester (many-to-many join table)

**Foreign keys** enforce referential integrity:
- If you delete a student, all their results are deleted automatically (`ON DELETE CASCADE`)
- You cannot enter a result for a student ID that doesn't exist

**UNIQUE constraint on results:**
```sql
UNIQUE(student_id, course_id, semester_id)
```
This prevents a student from having two scores in the same course in the same semester.

---

## PART 3 — GPA Calculation (Detailed)

**Step 1: Assign a Grade Point to each score**

| Score | Grade | Grade Point |
|---|---|---|
| 70 – 100 | A | 5.0 |
| 60 – 69  | B | 4.0 |
| 50 – 59  | C | 3.0 |
| 45 – 49  | D | 2.0 |
| 40 – 44  | E | 1.0 |
| 0 – 39   | F | 0.0 |

**Step 2: Calculate Quality Point (QP) for each course**
```
Quality Point = Unit Load × Grade Point
```

**Step 3: Calculate GPA for the semester**
```
GPA = Sum of Quality Points ÷ Sum of Unit Loads
```

**Worked Example:**

| Course | Units | Score | Grade | GP | QP |
|---|---|---|---|---|---|
| CSC301 | 3 | 78 | A | 5.0 | 15.0 |
| MTH201 | 2 | 65 | B | 4.0 | 8.0  |
| CSC302 | 3 | 52 | C | 3.0 | 9.0  |
| **Total** | **8** | | | | **32.0** |

```
GPA = 32.0 ÷ 8 = 4.00
```

**In the code:**
- `services/grade_service.go` → `CalculateGrade(score)` maps score to grade and grade point
- `services/gpa_service.go` → `CalculateGPA(results)` sums QPs and units, then divides
- `handlers/result_handler.go` → When saving a result, calls `CalculateGrade()` automatically — the admin only enters the score

---

## PART 4 — CGPA Calculation (Detailed)

**CGPA (Cumulative Grade Point Average)** measures overall academic performance across ALL semesters, not just one.

**Formula:**
```
CGPA = Total Quality Points Across All Semesters
       ────────────────────────────────────────────
       Total Unit Loads Across All Semesters
```

**Common Mistake:** Many students think CGPA = average of all semester GPAs. This is WRONG.

**Why it's wrong:** If Semester 1 has 8 units and Semester 2 has 20 units, a simple average treats both equally. But the semester with more units represents more academic work and should carry more weight.

**Correct Worked Example:**

| Semester | Units | Total QP | GPA |
|---|---|---|---|
| First Semester  | 8  | 32.0 | 4.00 |
| Second Semester | 12 | 51.0 | 4.25 |
| **Cumulative**  | **20** | **83.0** | — |

```
CGPA = 83.0 ÷ 20 = 4.15
```

Wrong calculation: (4.00 + 4.25) ÷ 2 = **4.125** ← not the same

**In the code:**
- `services/gpa_service.go` → `CalculateCGPA(semesters)` loops through all semesters, sums all QPs and all units, then divides once

---

## PART 5 — Degree Classification

| CGPA | Class |
|---|---|
| 4.50 – 5.00 | First Class Honours |
| 3.50 – 4.49 | Second Class Upper |
| 2.40 – 3.49 | Second Class Lower |
| 1.50 – 2.39 | Third Class |
| 1.00 – 1.49 | Pass |

This is implemented in `services/grade_service.go` → `ClassificationFromCGPA(cgpa)`.

---

## PART 6 — Likely Defence Questions and Model Answers

---

**Q1: Why did you choose Go (Golang) for this project?**

> Go is a compiled, statically-typed language designed at Google for building fast, reliable servers. It compiles to a single binary, so deployment is simple — no runtime environment needed. Its standard library includes a production-ready HTTP server, making external frameworks unnecessary. Go's strict type system also catches errors at compile time rather than runtime.

---

**Q2: Why did you use SQLite instead of MySQL or PostgreSQL?**

> SQLite is a serverless, file-based database — ideal for a student project because it requires zero installation and configuration. The entire database is stored in a single file (`school.db`). For a university project that doesn't need concurrent write access from hundreds of users simultaneously, SQLite is the right choice. In a production deployment, changing to PostgreSQL would only require updating the driver and connection string.

---

**Q3: What is the difference between GPA and CGPA?**

> GPA (Grade Point Average) measures performance in a single semester. CGPA (Cumulative GPA) measures overall performance across all semesters. CGPA is a weighted average — it gives more weight to semesters where the student took more credit units.

---

**Q4: Why did you put business logic in a `services/` folder instead of directly in handlers?**

> This follows the Separation of Concerns principle, one of the most important software engineering practices. Handlers know about HTTP requests and responses. Services know about business rules — grading, GPA calculation, transcript building. If I need to add a mobile API or a CLI tool later, the services can be reused without changing any logic. It also makes testing easier — I can test `CalculateGrade()` without starting an HTTP server.

---

**Q5: What is a Go interface and where did you use it?**

> An interface in Go defines a set of method signatures without implementation. Any type that has those methods automatically "implements" the interface. I used it for `GPAService` in `services/gpa_service.go`:
> ```go
> type GPAService interface {
>     CalculateGPA(results []models.TranscriptEntry) (float64, int, float64)
>     CalculateCGPA(semesters []models.SemesterSummary) float64
> }
> ```
> The benefit is testability — in tests, I can create a mock `GPAService` that returns fixed values instead of doing real calculations. This is called dependency injection.

---

**Q6: How do you prevent a student from getting two results for the same course?**

> A `UNIQUE` constraint on the `results` table:
> ```sql
> UNIQUE(student_id, course_id, semester_id)
> ```
> The database itself enforces this. If the application tries to insert a duplicate, SQLite returns an error. The handler checks for `UNIQUE constraint` in the error message and returns HTTP 409 Conflict to the client.

---

**Q7: What is a foreign key and why is it important?**

> A foreign key is a column in one table that references the primary key of another table. It enforces referential integrity — meaning you cannot have a result that references a student_id that doesn't exist. In this project, `ON DELETE CASCADE` means if a student is deleted, all their results are automatically deleted too, preventing orphaned records.

---

**Q8: How does the grading happen automatically — the admin only enters a score?**

> When the admin enters a score via the UI, the browser sends a JSON body like `{"student_id":1, "course_id":2, "semester_id":1, "score":75}`. The handler in `result_handler.go` calls `services.CalculateGrade(75)` which returns `{Grade: "A", GradePoint: 5.0}`. This is then stored in the database. The browser also has a JavaScript mirror of the same logic for a live preview as the admin types.

---

**Q9: What is REST and is this project RESTful?**

> REST (Representational State Transfer) is an architectural style for web APIs that uses standard HTTP methods to represent actions on resources:
> - `GET /api/students` — retrieve all students
> - `POST /api/students` — create a new student
> - `PUT /api/students/5` — update student with ID 5
> - `DELETE /api/students/5` — delete student with ID 5
>
> Yes, this project is RESTful. Each resource (students, courses, results) has its own URL pattern, and HTTP methods represent the action to perform.

---

**Q10: How does the transcript work — walk me through it?**

> 1. The user selects a student on the Transcript page
> 2. JavaScript fetches `/api/transcript/{student_id}`
> 3. The handler calls `services.GetStudentTranscript(db, studentID)` in `gpa_service.go`
> 4. That function:
>    - Fetches the student's details
>    - Runs a SQL JOIN across `results`, `courses`, and `semesters`
>    - Groups the results by semester name
>    - Calls `CalculateGPA()` on each semester's courses
>    - Calls `CalculateCGPA()` on all semesters
> 5. Returns a `Transcript` struct as JSON
> 6. JavaScript renders it as HTML tables, one per semester
> 7. A print button triggers `window.print()` — CSS `@media print` hides the sidebar and navigation so only the transcript content prints

---

**Q11: How do you prevent XSS (Cross-Site Scripting) attacks?**

> In the JavaScript code (`app.js`), all user-supplied data inserted into `innerHTML` is passed through the `escHtml()` function, which replaces `<`, `>`, `&`, `"`, and `'` with their HTML entity equivalents. This prevents a malicious student name like `<script>alert('hacked')</script>` from executing as code. On the server side, Go's `html/template` package automatically escapes any data inserted into HTML templates.

---

**Q12: Why did you not use React or another frontend framework?**

> The project requirements specified vanilla JavaScript only. Additionally, for a data-focused admin portal, vanilla JS is entirely sufficient — each page is server-rendered HTML and the dynamic parts (tables, modals, forms) are handled by focused, readable JavaScript functions. Avoiding a framework reduces complexity, eliminates a build step, and makes the code easier to understand for beginners.

---

**Q13: How would you scale this for a real university with 10,000 students?**

> Several changes would be needed:
> 1. **Database:** Switch from SQLite to PostgreSQL, which handles concurrent writes from many users
> 2. **Authentication:** Add JWT-based login with roles (admin, student, lecturer)
> 3. **Pagination:** The current API returns all records at once — add `LIMIT/OFFSET` for large datasets
> 4. **Caching:** Cache frequently-read data like the ranking table in Redis
> 5. **Deployment:** Containerize with Docker, deploy behind a reverse proxy (Nginx), run multiple Go instances behind a load balancer

---

**Q14: What would you add if you had more time?**

> 1. Authentication and role-based access (admin vs. student view)
> 2. PDF export for transcripts using a PDF library
> 3. Bulk result upload via CSV file
> 4. Student self-service portal (students log in and view their own results)
> 5. Email notifications when results are published
> 6. Unit tests for all service functions

---

**Q15: Explain the `Go module` system (`go.mod`)**

> `go.mod` defines the module name and lists external dependencies. Our module is named `result-system` and uses one external dependency: `modernc.org/sqlite`, a pure-Go SQLite driver. Running `go mod tidy` automatically downloads all dependencies and pins their exact versions in `go.sum`. This ensures the project builds identically on any machine.

---

*This document was generated as part of the UniResult project to support academic project defence.*
