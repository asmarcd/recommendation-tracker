package main

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

func main() {

	db, err := sql.Open("postgres", "user=postgres password=chris717 dbname=recommendationdb sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	log.Println("Connected to the database successfully")

	rows, err := db.Query("SELECT * FROM recommendations")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

}
