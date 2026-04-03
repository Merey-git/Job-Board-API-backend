package handlers

import (
	"github.com/gin-gonic/gin"
	"jobboard/database"
	"jobboard/models"
	"net/http"
)

func GetJobs(c *gin.Context) {
	var jobs []models.Job
	database.DB.Preload("Company").Preload("Category").Find(&jobs)
	c.JSON(http.StatusOK, jobs)
}

func CreateJob(c *gin.Context) {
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
	c.JSON(http.StatusCreated, job)
}

func GetJobByID(c *gin.Context) {
	var job models.Job
	if err := database.DB.Preload("Company").Preload("Category").First(&job, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Job not found"})
		return
	}
	c.JSON(http.StatusOK, job)
}

func UpdateJob(c *gin.Context) {
	var job models.Job
	if err := database.DB.First(&job, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Job not found"})
		return
	}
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
	database.DB.Save(&job)
	c.JSON(http.StatusOK, job)
}

func DeleteJob(c *gin.Context) {
	var job models.Job
	if err := database.DB.First(&job, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Job not found"})
		return
	}
	database.DB.Delete(&job)
	c.JSON(http.StatusOK, gin.H{"message": "Job deleted"})
}
