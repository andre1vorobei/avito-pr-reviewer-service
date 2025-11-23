package main

import (
	"log"
	"net/http"
	"os"
	"prr/internal/database"
	"prr/internal/handlers"
	"prr/internal/repository"
	"prr/internal/service"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	db, err := database.Connect()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	repo := repository.NewRepository(db)

	reviewService := service.NewReviewService(repo)

	handler := handlers.NewHandlers(reviewService)

	router := mux.NewRouter()
	handler.SetupRoutes(router)

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, router))
}
