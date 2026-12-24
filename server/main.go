package main

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DBHandler struct {
	conn *pgxpool.Pool
}

func connectToDatabase(ctx context.Context, url string) (conn *pgxpool.Pool) {
	conn, err := pgxpool.New(ctx, url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
	}

	return
}

func generateRouter(db *DBHandler) (rtr *chi.Mux) {
	rtr = chi.NewRouter()
	rtr.Use(middleware.Logger)
	rtr.Use(middleware.Recoverer)
	rtr.Use(middleware.CleanPath)

	rtr.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Welcome to Spoonbill - the ticketing system that gets things right"))
	})

	rtr.Get("/tickets", db.getAllTickets)

	return
}

func main() {
	ctx := context.Background()

	conn := connectToDatabase(ctx, os.Getenv("DATABASE_URL"))
	defer conn.Close()

	db := &DBHandler{conn: conn}
	http.ListenAndServe(":8000", generateRouter(db))
}
