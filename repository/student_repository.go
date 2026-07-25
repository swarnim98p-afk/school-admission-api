package repository

import "github.com/swarnim98p-afk/school-admission-api/models"

// In-memory database
var Students []models.Student

// Save a student
func SaveStudent(student models.Student) {
	Students = append(Students, student)
}

// Get all students
func GetAllStudents() []models.Student {
	return Students
}