package service

import (
	"github.com/google/uuid"

	"github.com/swarnim98p-afk/school-admission-api/models"
	"github.com/swarnim98p-afk/school-admission-api/repository"
)

func AddStudent(student models.Student) models.Student {

	// Generate a unique ID
	student.ID = uuid.New().String()

	// Default admission status
	student.Status = "Pending"

	// Save in memory
	repository.Students = append(repository.Students, student)

	return student
}