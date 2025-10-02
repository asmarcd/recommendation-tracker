package main

import (
	"log"
	"net/http"
	"os"
	"recommendation-tracker/database"
	"recommendation-tracker/handlers"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	db := database.Connect()
	defer db.Close()

	recommendationHandler := &handlers.RecommendationHandler{DB: db}

	router := mux.NewRouter()
	router.HandleFunc("/recommendations", recommendationHandler.GetAllRecommendations).Methods("GET")
	router.HandleFunc("/recommendations", recommendationHandler.CreateRecommendation).Methods("POST")
	router.HandleFunc("/recommendations/{id}", recommendationHandler.GetRecommendation).Methods("GET")

	port := os.Getenv("API_PORT")
	log.Printf("Server starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, router))
}
