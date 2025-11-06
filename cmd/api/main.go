// Package main provides the API server for the Go Learning Project
// @title Go Learning Project API
// @version 1.0
// @description Task Management REST API with JWT authentication
// @contact.name API Support
// @contact.email support@example.com
// @license.name MIT
// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
package main

import (
	"log"
	"net/http"

	"go-learning-project/internal/config"
	"go-learning-project/internal/database"
	"go-learning-project/internal/handlers"
	"go-learning-project/internal/middleware"
	"go-learning-project/internal/repository"

	_ "go-learning-project/docs"

	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
)

func main() {
	cfg := config.Load()

	db, err := database.New(&cfg.DB)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	userRepo := repository.NewUserRepository(db.Pool)
	taskRepo := repository.NewTaskRepository(db.Pool)

	authHandler := handlers.NewAuthHandler(userRepo, &cfg.JWT)
	taskHandler := handlers.NewTaskHandler(taskRepo)

	r := mux.NewRouter()
	r.Use(middleware.Logger)

	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"message": "Welcome to Go Learning Project API",
			"version": "1.0",
			"swagger": "http://localhost:8080/swagger/index.html",
			"endpoints": {
				"health": "GET /health",
				"swagger": "GET /swagger/index.html",
				"register": "POST /auth/register",
				"login": "POST /auth/login",
				"tasks": "GET /tasks (requires auth)",
				"create_task": "POST /tasks (requires auth)",
				"get_task": "GET /tasks/{id} (requires auth)",
				"update_task": "PUT /tasks/{id} (requires auth)",
				"delete_task": "DELETE /tasks/{id} (requires auth)"
			},
			"documentation": "See README.md for details"
		}`))
	}).Methods("GET")

	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"healthy","service":"go-learning-api"}`))
	}).Methods("GET")

	r.PathPrefix("/swagger/").Handler(httpSwagger.Handler(
		httpSwagger.URL("http://localhost:8080/swagger/doc.json"),
	))

	r.HandleFunc("/auth/register", authHandler.Register).Methods("POST")
	r.HandleFunc("/auth/login", authHandler.Login).Methods("POST")

	api := r.PathPrefix("/tasks").Subrouter()
	api.Use(middleware.AuthMiddleware(&cfg.JWT))
	api.HandleFunc("", taskHandler.GetAll).Methods("GET")
	api.HandleFunc("", taskHandler.Create).Methods("POST")
	api.HandleFunc("/{id}", taskHandler.GetByID).Methods("GET")
	api.HandleFunc("/{id}", taskHandler.Update).Methods("PUT")
	api.HandleFunc("/{id}", taskHandler.Delete).Methods("DELETE")

	log.Printf("Server starting on port %s", cfg.Server.Port)
	if err := http.ListenAndServe(":"+cfg.Server.Port, r); err != nil {
		log.Fatal("Server failed:", err)
	}
}
