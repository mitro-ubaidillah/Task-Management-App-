package main

import (
	"backend/internal/database"
	"log"
	"net/http"
)

func connectDB() {
	// Database connection logic would go here
	db, err := database.NewPostgres()

	if err != nil {
		log.Fatal()
	}

	defer db.Close()
}

func main() {
	connectDB()

	http.HandleFunc("/health", healthHandler)
	log.Println("Server Running on: 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
