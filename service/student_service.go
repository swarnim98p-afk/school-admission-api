package service

import (
	"github.com/google/uuid"

	"github.com/swarnim98p-afk/school-admission-api/models"
	"github.com/swarnim98p-afk/school-admission-api/repository"
)

func AddStudent(student models.Student) models.Student {

	student.ID = uuid.New().String()
	student.Status = "Pending"

	repository.SaveStudent(student)

	return student
}

func GetStudents() []models.Student {
	return repository.GetAllStudents()
}