package db

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func ConnectDB() error {

	conn := "host=localhost port=5432 user=postgres password=Derin@2305 dbname=crm sslmode=disable"

	var err error

	DB, err = sql.Open("postgres", conn)
	if err != nil {
		return err
	}

	err = DB.Ping()
	if err != nil {
		return err
	}

	log.Println("Database Connected")
	return nil
}
