package database

import (
	"database/sql"
	"log"
	_ "github.com/lib/pq"
)

var DB *sql.DB

func Init() error {
	var err error 
	connStr := "user=postgres password=****** dbname=social_platform sslmode=disable"

	DB, err = sql.Open("postgres", connStr)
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

func Close() {
	DB.Close()
	log.Println("Database Connection Closed")
}
