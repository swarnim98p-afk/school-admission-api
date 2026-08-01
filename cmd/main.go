package main

import (
	"context"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	ginadapter "github.com/awslabs/aws-lambda-go-api-proxy/gin"
	"github.com/gin-gonic/gin"

	"github.com/swarnim98p-afk/school-admission-api/handlers"
	"github.com/swarnim98p-afk/school-admission-api/database"
)

func main() {

	database.InitDynamoDB()

	router := gin.Default()

	router.POST("/students", handlers.CreateStudent)
	router.GET("/students", handlers.GetStudents)

	// IMPORTANT: Use the V2 adapter
	ginLambda := ginadapter.NewV2(router)

	lambda.Start(func(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
		return ginLambda.ProxyWithContext(ctx, req)
	})
}