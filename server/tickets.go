package main

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
)

func getAllTickets(w http.ResponseWriter, r *http.Request) {
	res, _ := DB.Query(context.Background(), "SELECT * FROM tickets")
	data, err := pgx.CollectRows(res, pgx.RowToMap)
	if err != nil {
		c := http.StatusInternalServerError
		e := fmt.Sprintf("Error %d: %s - %s", c, http.StatusText(c), err.Error())
		http.Error(w, e, c)
	}

	bytes, err := json.Marshal(data)
	if err != nil {
		c := http.StatusInternalServerError
		e := fmt.Sprintf("Error %d: %s - %s", c, http.StatusText(c), err.Error())
		http.Error(w, e, c)
	}

	w.Write(bytes)
}
