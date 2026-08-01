package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/swarnim98p-afk/school-admission-api/models"
	"github.com/swarnim98p-afk/school-admission-api/service"
)

func CreateStudent(c *gin.Context) {

	var student models.Student

	// Read JSON request body
	if err := c.ShouldBindJSON(&student); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
		})
		return
	}

	// Call service layer
	createdStudent, err := service.AddStudent(student)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Return created student
	c.JSON(http.StatusCreated, createdStudent)
}

func GetStudents(c *gin.Context) {

	// Call service layer
	students, err := service.GetStudents()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Return all students
	c.JSON(http.StatusOK, students)
}