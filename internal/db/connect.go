package db

import (
	"database/sql"
	"log"
)

func Connect(dbURL string) (*sql.DB, error) {
	println("hlkfahdlfjahsdlfkjah",dbURL)
	conn, err:= sql.Open("postgres", dbURL)
		if err != nil {
		log.Printf("Error connecting to database: %v", err)
		return nil, err
	}
	

	// Test the connection
	err = conn.Ping()
	if err != nil {
		log.Printf("Error pinging database: %v", err)
		return nil, err
	}

	return conn, nil
}