package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"jobboard/database"
	"jobboard/models"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) {
	dsn := "host=localhost user=postgres password=username dbname=job_board_test port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Skip("Skipping test: no database connection")
		return
	}
	db.AutoMigrate(&models.User{}, &models.Job{}, &models.Company{}, &models.Category{})
	// Clean up before each test
	db.Exec("DELETE FROM jobs")
	db.Exec("DELETE FROM companies")
	db.Exec("DELETE FROM categories")
	db.Exec("DELETE FROM users")
	database.DB = db
}

func setupRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	return r
}

func TestRegister_Success(t *testing.T) {
	setupTestDB(t)
	r := setupRouter()
	r.POST("/register", Register)

	body := `{"username": "testuser1", "password": "12345"}`
	req, _ := http.NewRequest("POST", "/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestRegister_EmptyFields(t *testing.T) {
	setupTestDB(t)
	r := setupRouter()
	r.POST("/register", Register)

	body := `{"username": "", "password": ""}`
	req, _ := http.NewRequest("POST", "/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestRegister_DuplicateUsername(t *testing.T) {
	setupTestDB(t)
	r := setupRouter()
	r.POST("/register", Register)

	body := `{"username": "duplicate", "password": "12345"}`
	req1, _ := http.NewRequest("POST", "/register", bytes.NewBufferString(body))
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	req2, _ := http.NewRequest("POST", "/register", bytes.NewBufferString(body))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusBadRequest, w2.Code)
}

func TestLogin_WrongPassword(t *testing.T) {
	setupTestDB(t)
	r := setupRouter()
	r.POST("/register", Register)
	r.POST("/login", Login)

	reg := `{"username": "logintest", "password": "correct"}`
	req1, _ := http.NewRequest("POST", "/register", bytes.NewBufferString(reg))
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	login := `{"username": "logintest", "password": "wrong"}`
	req2, _ := http.NewRequest("POST", "/login", bytes.NewBufferString(login))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusUnauthorized, w2.Code)
}

func TestLogin_Success(t *testing.T) {
	setupTestDB(t)
	r := setupRouter()
	r.POST("/register", Register)
	r.POST("/login", Login)

	reg := `{"username": "loginok", "password": "12345"}`
	req1, _ := http.NewRequest("POST", "/register", bytes.NewBufferString(reg))
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	login := `{"username": "loginok", "password": "12345"}`
	req2, _ := http.NewRequest("POST", "/login", bytes.NewBufferString(login))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusOK, w2.Code)
	var resp map[string]string
	json.Unmarshal(w2.Body.Bytes(), &resp)
	assert.NotEmpty(t, resp["token"])
}

func TestCreateJob_Success(t *testing.T) {
	setupTestDB(t)
	r := setupRouter()
	r.POST("/jobs", CreateJob)

	body := `{"title": "Go Developer", "salary": 300000, "company_id": 1, "category_id": 1}`
	req, _ := http.NewRequest("POST", "/jobs", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	var job models.Job
	json.Unmarshal(w.Body.Bytes(), &job)
	assert.Equal(t, "Go Developer", job.Title)
}

func TestCreateJob_EmptyTitle(t *testing.T) {
	setupTestDB(t)
	r := setupRouter()
	r.POST("/jobs", CreateJob)

	body := `{"title": "", "salary": 300000}`
	req, _ := http.NewRequest("POST", "/jobs", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateJob_InvalidSalary(t *testing.T) {
	setupTestDB(t)
	r := setupRouter()
	r.POST("/jobs", CreateJob)

	body := `{"title": "Developer", "salary": -100}`
	req, _ := http.NewRequest("POST", "/jobs", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateCompany_Success(t *testing.T) {
	setupTestDB(t)
	r := setupRouter()
	r.POST("/companies", CreateCompany)

	body := `{"name": "Google", "country": "USA"}`
	req, _ := http.NewRequest("POST", "/companies", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	var company models.Company
	json.Unmarshal(w.Body.Bytes(), &company)
	assert.Equal(t, "Google", company.Name)
}

func TestDeleteJob_NotFound(t *testing.T) {
	setupTestDB(t)
	r := setupRouter()
	r.DELETE("/jobs/:id", DeleteJob)

	req, _ := http.NewRequest("DELETE", "/jobs/99999", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}
