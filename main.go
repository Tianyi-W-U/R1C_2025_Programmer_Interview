// main.go
package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"github.com/joho/godotenv" // to load .env
)

type Course struct {
	ID         int    `json:"id" db:"id"`
	CourseCode string `json:"course_code" db:"course_code"`
	CourseName string `json:"course_name" db:"course_name"`
}

type Student struct {
	ID    int    `json:"id" db:"id"`
	Name  string `json:"name" db:"name"`
	Email string `json:"email" db:"email"`
}

type Enrollment struct {
	ID        int `json:"id" db:"id"`
	StudentID int `json:"student_id" db:"student_id"`
	CourseID  int `json:"course_id" db:"course_id"`
}

var db *sql.DB

func main() {
	// Load .env file
    err := godotenv.Load()
    if err != nil {
        log.Fatal("Error loading .env file:", err)
    }

	// Initialize database connection
	dbURL := os.Getenv("DATABASE_URL")

	db, err = sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Test database connection
	if err = db.Ping(); err != nil {
		log.Fatal("Failed to ping database:", err)
	}

	// Initialize Gin router
	router := gin.Default()

	// CORS middleware
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"http://localhost:3000", "http://127.0.0.1:3000"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	router.Use(cors.New(config))

	// API routes
	api := router.Group("/api")
	{
		api.GET("/courses", getCourses)
		api.GET("/courses/:id", getCourseByID)
		api.POST("/courses", createCourse)
		api.PUT("/courses/:id", updateCourse)
		api.DELETE("/courses/:id", deleteCourse)
		
		api.GET("/students", getStudents)
		api.GET("/students/:id", getStudentByID)
		api.POST("/students", createStudent)
		
		api.GET("/enrollments", getEnrollments)
		api.POST("/enrollments", createEnrollment)
		api.DELETE("/enrollments/:student_id/:course_id", deleteEnrollment)
		api.GET("/students/:id/courses", getStudentCourses)
	}

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	log.Println("Server starting on port 8080...")
	log.Fatal(router.Run(":8080"))
}

// Course handlers
func getCourses(c *gin.Context) {
	rows, err := db.Query("SELECT id, course_code, course_name FROM Courses ORDER BY course_code")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var courses []Course
	for rows.Next() {
		var course Course
		err := rows.Scan(&course.ID, &course.CourseCode, &course.CourseName)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		courses = append(courses, course)
	}

	c.JSON(http.StatusOK, courses)
}

func getCourseByID(c *gin.Context) {
	id := c.Param("id")
	var course Course
	
	err := db.QueryRow("SELECT id, course_code, course_name FROM Courses WHERE id = $1", id).
		Scan(&course.ID, &course.CourseCode, &course.CourseName)
	
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Course not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, course)
}

func createCourse(c *gin.Context) {
	var course Course
	if err := c.ShouldBindJSON(&course); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := db.QueryRow(
		"INSERT INTO Courses (course_code, course_name) VALUES ($1, $2) RETURNING id",
		course.CourseCode, course.CourseName).Scan(&course.ID)
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, course)
}

func updateCourse(c *gin.Context) {
	id := c.Param("id")
	var course Course
	if err := c.ShouldBindJSON(&course); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, err := db.Exec(
		"UPDATE Courses SET course_code = $1, course_name = $2 WHERE id = $3",
		course.CourseCode, course.CourseName, id)
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Course updated successfully"})
}

func deleteCourse(c *gin.Context) {
	id := c.Param("id")
	
	_, err := db.Exec("DELETE FROM Courses WHERE id = $1", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Course deleted successfully"})
}

// Student handlers
func getStudents(c *gin.Context) {
	rows, err := db.Query("SELECT id, name, email FROM Students ORDER BY name")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var students []Student
	for rows.Next() {
		var student Student
		err := rows.Scan(&student.ID, &student.Name, &student.Email)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		students = append(students, student)
	}

	c.JSON(http.StatusOK, students)
}

func getStudentByID(c *gin.Context) {
	id := c.Param("id")
	var student Student
	
	err := db.QueryRow("SELECT id, name, email FROM Students WHERE id = $1", id).
		Scan(&student.ID, &student.Name, &student.Email)
	
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Student not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, student)
}

func createStudent(c *gin.Context) {
	var student Student
	if err := c.ShouldBindJSON(&student); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := db.QueryRow(
		"INSERT INTO Students (name, email) VALUES ($1, $2) RETURNING id",
		student.Name, student.Email).Scan(&student.ID)
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, student)
}

// Enrollment handlers
func getEnrollments(c *gin.Context) {
	rows, err := db.Query("SELECT id, student_id, course_id FROM Enrollments")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var enrollments []Enrollment
	for rows.Next() {
		var enrollment Enrollment
		err := rows.Scan(&enrollment.ID, &enrollment.StudentID, &enrollment.CourseID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		enrollments = append(enrollments, enrollment)
	}

	c.JSON(http.StatusOK, enrollments)
}

func createEnrollment(c *gin.Context) {
	var enrollment Enrollment
	if err := c.ShouldBindJSON(&enrollment); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := db.QueryRow(
		"INSERT INTO Enrollments (student_id, course_id) VALUES ($1, $2) RETURNING id",
		enrollment.StudentID, enrollment.CourseID).Scan(&enrollment.ID)
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, enrollment)
}

func deleteEnrollment(c *gin.Context) {
	studentID := c.Param("student_id")
	courseID := c.Param("course_id")
	
	_, err := db.Exec("DELETE FROM Enrollments WHERE student_id = $1 AND course_id = $2", studentID, courseID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Enrollment deleted successfully"})
}

func getStudentCourses(c *gin.Context) {
	studentID := c.Param("id")
	
	rows, err := db.Query(`
		SELECT c.id, c.course_code, c.course_name 
		FROM Courses c 
		JOIN Enrollments e ON c.id = e.course_id 
		WHERE e.student_id = $1 
		ORDER BY c.course_code`, studentID)
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var courses []Course
	for rows.Next() {
		var course Course
		err := rows.Scan(&course.ID, &course.CourseCode, &course.CourseName)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		courses = append(courses, course)
	}

	c.JSON(http.StatusOK, courses)
}