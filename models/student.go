package models

type Student struct {
	ID        string `json:"id" dynamodbav:"id"`
	FirstName string `json:"firstName" dynamodbav:"firstName"`
	LastName  string `json:"lastName" dynamodbav:"lastName"`
	Age       int    `json:"age" dynamodbav:"age"`
	Class     string `json:"class" dynamodbav:"class"`
	Email     string `json:"email" dynamodbav:"email"`
	Phone     string `json:"phone" dynamodbav:"phone"`
	Status    string `json:"status" dynamodbav:"status"`
}