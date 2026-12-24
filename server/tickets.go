package main

import (
	"encoding/json/v2"
	"net/http"

	"github.com/jackc/pgx/v5"
)

func (db *DBHandler) getAllTickets(w http.ResponseWriter, r *http.Request) {
	res, err := db.conn.Query(r.Context(), "SELECT * FROM tickets")
	if err != nil {
		panic("Unable to complete database query.")
	}

	data, err := pgx.CollectRows(res, pgx.RowToMap)
	if err != nil {
		panic("Unable to collect rows from database response.")
	}

	bytes, err := json.Marshal(data)
	if err != nil {
		panic("Unable to convert database rows to JSON.")
	}

	_, err = w.Write(bytes)
	if err != nil {
		panic("Unable to write response.")
	}
}
