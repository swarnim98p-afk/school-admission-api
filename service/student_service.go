package service

import (
	"github.com/google/uuid"

	"github.com/swarnim98p-afk/school-admission-api/models"
	"github.com/swarnim98p-afk/school-admission-api/repository"
)

func AddStudent(student models.Student) (models.Student, error) {

	student.ID = uuid.New().String()
	student.Status = "Pending"

	err := repository.SaveStudent(student)
	if err != nil {
		return models.Student{}, err
	}

	return student, nil
}

func GetStudents() ([]models.Student, error) {
	return repository.GetAllStudents()
}