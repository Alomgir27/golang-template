package handlers_test

import (
	"bytes"
	"encoding/json"
	"go-learning-project/internal/models"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequestValidation(t *testing.T) {
	t.Run("ValidJSON_RegisterRequest", func(t *testing.T) {
		body := models.RegisterRequest{
			Email:    "test@example.com",
			Password: "password123",
		}
		jsonBody, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("Failed to marshal JSON: %v", err)
		}

		var decoded models.RegisterRequest
		err = json.Unmarshal(jsonBody, &decoded)
		if err != nil {
			t.Fatalf("Failed to unmarshal JSON: %v", err)
		}

		if decoded.Email != body.Email {
			t.Errorf("Expected email %s, got %s", body.Email, decoded.Email)
		}
		if decoded.Password != body.Password {
			t.Errorf("Expected password %s, got %s", body.Password, decoded.Password)
		}
	})

	t.Run("InvalidJSON_HandledGracefully", func(t *testing.T) {
		invalidJSON := "invalid json"
		var req models.RegisterRequest
		err := json.Unmarshal([]byte(invalidJSON), &req)
		if err == nil {
			t.Error("Expected error for invalid JSON, got nil")
		}
	})

	t.Run("CreateTaskRequest_Valid", func(t *testing.T) {
		body := models.CreateTaskRequest{
			Title:       "Test Task",
			Description: "Test Description",
		}
		jsonBody, _ := json.Marshal(body)

		var decoded models.CreateTaskRequest
		err := json.Unmarshal(jsonBody, &decoded)
		if err != nil {
			t.Fatalf("Failed to unmarshal: %v", err)
		}

		if decoded.Title != body.Title {
			t.Errorf("Expected title %s, got %s", body.Title, decoded.Title)
		}
	})
}

func TestModelsStructure(t *testing.T) {
	t.Run("User_Model", func(t *testing.T) {
		user := models.User{
			ID:    1,
			Email: "test@example.com",
		}
		if user.ID != 1 {
			t.Errorf("Expected ID 1, got %d", user.ID)
		}
		if user.Email != "test@example.com" {
			t.Errorf("Expected email test@example.com, got %s", user.Email)
		}
	})

	t.Run("Task_Model", func(t *testing.T) {
		task := models.Task{
			ID:          1,
			UserID:      1,
			Title:       "Test",
			Description: "Description",
			Status:      "pending",
		}
		if task.Status != "pending" {
			t.Errorf("Expected status pending, got %s", task.Status)
		}
	})
}

func TestHTTPHandlers_WithoutDB(t *testing.T) {
	t.Run("InvalidJSON_Returns400", func(t *testing.T) {
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req models.RegisterRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "invalid request", http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusOK)
		})

		req := httptest.NewRequest("POST", "/test", bytes.NewBufferString("invalid"))
		w := httptest.NewRecorder()

		handler.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400, got %d", w.Code)
		}
	})

	t.Run("ValidJSON_ProcessedCorrectly", func(t *testing.T) {
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req models.RegisterRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "invalid request", http.StatusBadRequest)
				return
			}
			if req.Email == "" || req.Password == "" {
				http.Error(w, "missing fields", http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusOK)
		})

		body := models.RegisterRequest{
			Email:    "test@example.com",
			Password: "password123",
		}
		jsonBody, _ := json.Marshal(body)
		req := httptest.NewRequest("POST", "/test", bytes.NewBuffer(jsonBody))
		w := httptest.NewRecorder()

		handler.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}
	})
}
