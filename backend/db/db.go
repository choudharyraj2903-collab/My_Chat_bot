package db

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"

	"backend/config"
)

var DB *sql.DB

func ConnectDB() *sql.DB {
	connstr := config.GetEnv("DB_CONNECTION_STRING")

	db, err := sql.Open("postgres", connstr)
	if err != nil {
		log.Fatal("Error connecting to database: ", err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal("Error pinging database: ", err)
	}

	DB = db
	log.Println("Connected to database successfully")

	return db
}