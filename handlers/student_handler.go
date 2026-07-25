package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/swarnim98p-afk/school-admission-api/models"
	"github.com/swarnim98p-afk/school-admission-api/service"
)

func CreateStudent(w http.ResponseWriter, r *http.Request) {

	// Allow only POST requests
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST method is allowed", http.StatusMethodNotAllowed)
		return
	}

	var student models.Student

	// Read JSON request body
	err := json.NewDecoder(r.Body).Decode(&student)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	createdStudent := service.AddStudent(student)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(createdStudent)
}