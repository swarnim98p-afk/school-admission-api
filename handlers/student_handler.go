package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/swarnim98p-afk/school-admission-api/models"
	"github.com/swarnim98p-afk/school-admission-api/service"
)

func CreateStudent(c *gin.Context) {

	var student models.Student

	// Read JSON body
	if err := c.ShouldBindJSON(&student); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid Request Body",
		})
		return
	}

	createdStudent := service.AddStudent(student)

	c.JSON(http.StatusCreated, createdStudent)
}
func GetStudents(c *gin.Context) {

	students := service.GetStudents()

	c.JSON(http.StatusOK, students)
}