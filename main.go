package main

import (
	"jobboard/database"
	"jobboard/handlers"
	"jobboard/middleware"
	"jobboard/models"

	"github.com/gin-gonic/gin"
)

func main() {
	database.Connect()

	database.DB.AutoMigrate(
		&models.User{},
		&models.Company{},
		&models.Category{},
		&models.Job{},
	)

	r := gin.Default()

	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)

	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/jobs", handlers.GetJobs)
		protected.POST("/jobs", handlers.CreateJob)
		protected.GET("/jobs/:id", handlers.GetJobByID)
		protected.PUT("/jobs/:id", handlers.UpdateJob)
		protected.DELETE("/jobs/:id", handlers.DeleteJob)

		protected.GET("/companies", handlers.GetCompanies)
		protected.POST("/companies", handlers.CreateCompany)
		protected.GET("/companies/:id", handlers.GetCompanyByID)

		protected.GET("/categories", handlers.GetCategories)
		protected.POST("/categories", handlers.CreateCategory)
	}

	r.Run(":8080")
}
