package main

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
)

var DB = connectToDatabase(os.Getenv("DATABASE_URL"))

func connectToDatabase(s string) *pgx.Conn {
	c, err := pgx.Connect(context.Background(), s)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
	}

	return c
}

func generateRouter() *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Welcome to Spoonbill - the ticketing system that gets things right"))
	})

	r.Get("/tickets", getAllTickets)

	return r
}

func main() {
	defer DB.Close(context.Background())
	http.ListenAndServe(":8000", generateRouter())
}
