package models

import "time"

type Recommendation struct {
	ID               int       `json:"id"`
	Name             string    `json:"name"`
	CreatedAt        time.Time `json:"created_at"`
	RecommendedTimes int       `json:"recommended_times"`
	Been             bool      `json:"been"`
	Rating           int       `json:"rating"`
	Notes            string    `json:"notes"`
	Tags             []string  `json:"tags"`
}
