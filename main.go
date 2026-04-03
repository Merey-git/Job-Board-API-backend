package main

import (
	"jobboard/database"
	"jobboard/handlers"
	"jobboard/models"

	"github.com/gin-gonic/gin"
)

func main() {
	database.Connect()

	database.DB.AutoMigrate(
		&models.Company{},
		&models.Category{},
		&models.Job{},
	)

	r := gin.Default()

	r.GET("/jobs", handlers.GetJobs)
	r.POST("/jobs", handlers.CreateJob)
	r.GET("/jobs/:id", handlers.GetJobByID)
	r.PUT("/jobs/:id", handlers.UpdateJob)
	r.DELETE("/jobs/:id", handlers.DeleteJob)

	r.GET("/companies", handlers.GetCompanies)
	r.POST("/companies", handlers.CreateCompany)
	r.GET("/companies/:id", handlers.GetCompanyByID)

	r.GET("/categories", handlers.GetCategories)
	r.POST("/categories", handlers.CreateCategory)

	r.Run(":8080")
}
