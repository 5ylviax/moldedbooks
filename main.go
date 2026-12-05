package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/5ylviax/moldedbooks/internal/database"
)

type Book struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Author   string `json:"author"`
	ISBN     string `json:"isbn"`
	BookType string `json:"bookType"`
	IsRead   bool   `json:"isRead"`
}

func main() {

	// Establishing a using a connection pool
	ctx := context.Background()

	db, err := database.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	if err := database.Migrate(ctx, db); err != nil {
		log.Fatal(err)
	}

	log.Println("Database initialized successfully")
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/books", getBooks)
	mux.HandleFunc("POST /api/books", addBooks)

	log.Fatal(http.ListenAndServe(":8080", mux))
}

func getBooks(w http.ResponseWriter, r *http.Request) {

}

func addBooks(w http.ResponseWriter, r *http.Request) {

}
