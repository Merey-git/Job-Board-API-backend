package main

import (
	"jobboard/database"
	"jobboard/handlers"
	"jobboard/middleware"
	"jobboard/models"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-resty/resty/v2"
)

func main() {
	database.Connect()

	r := gin.Default()

	r.Use(func(c *gin.Context) {
		log.Printf("[JobService] %s %s", c.Request.Method, c.Request.URL.Path)
		c.Next()
	})

	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)

	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/jobs", handlers.GetJobs)
		protected.POST("/jobs", createJobWithNotify)
		protected.GET("/jobs/:id", handlers.GetJobByID)
		protected.PUT("/jobs/:id", handlers.UpdateJob)
		protected.DELETE("/jobs/:id", handlers.DeleteJob)

		protected.GET("/companies", handlers.GetCompanies)
		protected.POST("/companies", handlers.CreateCompany)
		protected.GET("/companies/:id", handlers.GetCompanyByID)

		protected.GET("/categories", handlers.GetCategories)
		protected.POST("/categories", handlers.CreateCategory)

		protected.GET("/notify/health", checkNotifyService)
	}

	log.Println("JobService running on :8081")
	r.Run(":8081")
}

func createJobWithNotify(c *gin.Context) {
	var job models.Job
	if err := c.ShouldBindJSON(&job); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	if job.Title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Title is required"})
		return
	}
	if job.Salary <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Salary must be greater than 0"})
		return
	}

	database.DB.Create(&job)

	var company models.Company
	companyName := "Unknown"
	if err := database.DB.First(&company, job.CompanyID).Error; err == nil {
		companyName = company.Name
	}

	if err := NotifyNewJob(job.Title, job.Salary, companyName); err != nil {
		log.Printf("Failed to notify: %v", err)
	}

	c.JSON(http.StatusCreated, job)
}

func checkNotifyService(c *gin.Context) {
	client := resty.New()

	client.OnBeforeRequest(func(rc *resty.Client, req *resty.Request) error {
		log.Println("[Resty] Checking notify-service health...")
		return nil
	})

	resp, err := client.R().
		SetHeader("Accept", "application/json").
		Get("http://localhost:8082/health")

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "notify-service unavailable"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"notify-service": resp.String(),
	})
}
