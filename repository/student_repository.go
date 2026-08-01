package repository

import (
	"context"
	"log"
	"os"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"

	"github.com/swarnim98p-afk/school-admission-api/database"
	"github.com/swarnim98p-afk/school-admission-api/models"
)

func SaveStudent(student models.Student) error {

	tableName := os.Getenv("TABLE_NAME")

	item, err := attributevalue.MarshalMap(student)
	if err != nil {
		return err
	}

	log.Printf("Saving student %s into table %s", student.ID, tableName)

	_, err = database.DB.PutItem(context.Background(), &dynamodb.PutItemInput{
		TableName: &tableName,
		Item:      item,
	})

	return err
}

func GetAllStudents() ([]models.Student, error) {

	tableName := os.Getenv("TABLE_NAME")

	log.Printf("Scanning DynamoDB table %s", tableName)

	result, err := database.DB.Scan(context.Background(), &dynamodb.ScanInput{
		TableName: &tableName,
	})
	if err != nil {
		return nil, err
	}

	var students []models.Student

	err = attributevalue.UnmarshalListOfMaps(result.Items, &students)
	if err != nil {
		return nil, err
	}

	return students, nil
}