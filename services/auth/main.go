package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"
)

func main() {
	// For testing with mock store if DB_URL is not provided
	var store Store
	dbURL := os.Getenv("DB_URL")
	if dbURL != "" {
		db, err := sql.Open("postgres", dbURL)
		if err != nil {
			log.Fatalf("Failed to connect to db: %v", err)
		}
		defer db.Close()
		store = NewPostgresStore(db)
	} else {
		log.Println("DB_URL not set, using MockStore for development/testing")
		store = NewMockStore()
	}

	api := &API{Store: store}

	mux := http.NewServeMux()
	mux.HandleFunc("/auth/register", api.HandleRegister)
	mux.HandleFunc("/auth/device/add", api.HandleAddDevice)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	log.Printf("Auth Service listening on port %s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
