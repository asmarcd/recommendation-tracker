package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"recommendation-tracker/models"
	"strconv"

	"github.com/gorilla/mux"
)

type RecommendationHandler struct {
	DB *sql.DB
}

func (h *RecommendationHandler) GetAllRecommendations(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query("SELECT * FROM recommendations")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	recommendations := []models.Recommendation{}
	for rows.Next() {
		var recommendation models.Recommendation
		err := rows.Scan(&recommendation.ID, &recommendation.Name, &recommendation.CreatedAt, &recommendation.RecommendedTimes, &recommendation.Been, &recommendation.Rating, &recommendation.Notes)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		recommendations = append(recommendations, recommendation)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(recommendations)
}

func (h *RecommendationHandler) CreateRecommendation(w http.ResponseWriter, r *http.Request) {
	var recommendation models.Recommendation
	err := json.NewDecoder(r.Body).Decode(&recommendation)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = h.DB.QueryRow(
		"INSERT INTO recommendations (name, recommended_times, been, rating, notes) VALUES ($1, $2, $3, $4, $5) RETURNING id, created_at",
		recommendation.Name,
		recommendation.RecommendedTimes,
		recommendation.Been,
		recommendation.Rating,
		recommendation.Notes,
	).Scan(&recommendation.ID, &recommendation.CreatedAt)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(recommendation)
}

func (h *RecommendationHandler) GetRecommendation(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])
	if err != nil {
		http.Error(w, "Invalid recommendation ID", http.StatusBadRequest)
		return
	}
	var recommendation models.Recommendation
	err = h.DB.QueryRow("SELECT * FROM recommendations WHERE id = $1", id).Scan(&recommendation.ID, &recommendation.Name, &recommendation.CreatedAt, &recommendation.RecommendedTimes, &recommendation.Been, &recommendation.Rating, &recommendation.Notes)

	if err == sql.ErrNoRows {
		http.Error(w, "Recommendation not found", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(recommendation)
}
