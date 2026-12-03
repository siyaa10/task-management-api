package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"task-management-api/models"
	"testing"

	"github.com/gin-gonic/gin"
)

// Create a test router
func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)

	// Reset data before each test
	tasks = []models.Task{}
	nextID = 1

	r := gin.New()
	r.POST("/tasks", CreateTask)
	r.GET("/tasks", GetTasks)

	return r
}

// Test creating a valid task
func TestCreateTask(t *testing.T) {
	r := setupTestRouter()

	body := `{
		"title": "Learn Gin",
		"description": "Understand Gin framework",
		"completed": false
	}`

	req := httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", recorder.Code)
	}
}

// Test creating a task with an invalid title
func TestCreateTaskInvalidTitle(t *testing.T) {
	r := setupTestRouter()

	body := `{
		"title": "Hi",
		"description": "Testing validation",
		"completed": false
	}`

	req := httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", recorder.Code)
	}
}
