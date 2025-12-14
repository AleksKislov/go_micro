package main

import (
	"log"
	"net/http"

	"go-microservice/handlers"
	"go-microservice/metrics"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	router := mux.NewRouter()

	// Применяем middleware
	router.Use(handlers.RateLimitMiddleware)
	router.Use(metrics.MetricsMiddleware)

	// API endpoints - Users
	router.HandleFunc("/api/users", handlers.GetUsersHandler).Methods("GET")
	router.HandleFunc("/api/users/{id}", handlers.GetUserHandler).Methods("GET")
	router.HandleFunc("/api/users", handlers.CreateUserHandler).Methods("POST")
	router.HandleFunc("/api/users/{id}", handlers.UpdateUserHandler).Methods("PUT")
	router.HandleFunc("/api/users/{id}", handlers.DeleteUserHandler).Methods("DELETE")

	// API endpoints - Integration (MinIO)
	router.HandleFunc("/api/files", handlers.UploadFileHandler).Methods("POST")
	router.HandleFunc("/api/files", handlers.ListFilesHandler).Methods("GET")
	router.HandleFunc("/api/files/{filename}", handlers.DownloadFileHandler).Methods("GET")
	router.HandleFunc("/api/files/{filename}", handlers.DeleteFileHandler).Methods("DELETE")

	// Health check
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}).Methods("GET")

	// Prometheus metrics endpoint
	router.Handle("/metrics", promhttp.Handler())

	log.Println("Server starting on :8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatal(err)
	}
}
