package main

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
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

	dbpool, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to create connection pool: %v\n", err)
		os.Exit(1)
	}
	defer dbpool.Close()

	var greeting string
	err = dbpool.QueryRow(context.Background(), "select 'Hello, world!'").Scan(&greeting)
	if err != nil {
		fmt.Fprintf(os.Stderr, "QueryRow failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(greeting)
	// mux := http.NewServeMux()

	// mux.HandleFunc("GET /api/books", getBooks)
	// mux.HandleFunc("POST /api/books", addBooks)

	// log.Fatal(http.ListenAndServe(":8080", nil))
}

// func getBooks(w http.ResponseWriter, r *http.Request) {

// }

// func addBooks(w http.ResponseWriter, r *http.Request) {

// }
