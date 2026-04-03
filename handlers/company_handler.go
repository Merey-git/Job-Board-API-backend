package handlers

import (
	"github.com/gin-gonic/gin"
	"jobboard/database"
	"jobboard/models"
	"net/http"
)

func GetCompanies(c *gin.Context) {
	var companies []models.Company
	database.DB.Find(&companies)
	c.JSON(http.StatusOK, companies)
}

func CreateCompany(c *gin.Context) {
	var company models.Company
	if err := c.ShouldBindJSON(&company); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	if company.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Name is required"})
		return
	}
	database.DB.Create(&company)
	c.JSON(http.StatusCreated, company)
}

func GetCompanyByID(c *gin.Context) {
	var company models.Company
	if err := database.DB.First(&company, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Company not found"})
		return
	}
	c.JSON(http.StatusOK, company)
}
