package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type APIResponse struct {
	Message string `json:"message"`
	Status  string `json:"status"`
}

func main() {
	router := gin.Default()

	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, APIResponse{
			Message: "Welcome to GitOps and Argo CD Kubernetes deployment",
			Status:  "success",
		})
	})

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, APIResponse{
			Message: "API is healthy",
			Status:  "success",
		})
	})

	router.GET("/api/v1", func(c *gin.Context) {
		c.JSON(http.StatusOK, APIResponse{
			Message: "Welcome to Go Gin API v1",
			Status:  "success",
		})
	})

	router.GET("/api/v1/hello", func(c *gin.Context) {
		c.JSON(http.StatusOK, APIResponse{
			Message: "Hello from Go Gin API v1",
			Status:  "success",
		})
	})

	log.Println("Server starting on port 8080")

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
