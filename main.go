package main

import (
	"jobboard/database"
	"jobboard/handlers"
	"jobboard/middleware"
	"log"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/go-resty/resty/v2"
)

func main() {
	database.Connect()

	r := gin.Default()

	// CORS — разрешаем запросы с любого источника
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
	}))

	// Публичные роуты
	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)
	r.GET("/jobs", handlers.GetJobs)
	r.GET("/jobs/:id", handlers.GetJobByID)
	r.GET("/companies", handlers.GetCompanies)
	r.GET("/companies/:id", handlers.GetCompanyByID)
	r.GET("/categories", handlers.GetCategories)

	// Защищённые роуты
	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.POST("/jobs", handlers.CreateJob)
		protected.PUT("/jobs/:id", handlers.UpdateJob)
		protected.DELETE("/jobs/:id", handlers.DeleteJob)
		protected.POST("/companies", handlers.CreateCompany)
		protected.POST("/categories", handlers.CreateCategory)
		protected.GET("/notify/health", checkNotifyService)
	}

	r.Run(":8080")
}

func checkNotifyService(c *gin.Context) {
	client := resty.New()
	client.OnBeforeRequest(func(rc *resty.Client, req *resty.Request) error {
		log.Println("[Resty] Checking notify-service health...")
		return nil
	})
	resp, err := client.R().
		SetHeader("Accept", "application/json").
		Get("http://notify:8082/health")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "notify-service unavailable"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"notify-service": resp.String()})
}
