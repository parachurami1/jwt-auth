package db

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func Connect_db() {
	var err error
	conn_str := "host=localhost port=5432 user=postgres password=p4ssw0rd dbname=notesdb sslmode=disable"

	DB, err = sql.Open("postgres", conn_str)
	if err != nil {
		log.Fatal(err)
	}
	err = DB.Ping()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Connected to Database")
}
