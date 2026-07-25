package main

import (
	"fmt"
	"net/http"

	"github.com/swarnim98p-afk/school-admission-api/handlers"
)

func main() {

	http.HandleFunc("/students", handlers.CreateStudent)

	fmt.Println("Server started on :8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		panic(err)
	}
}