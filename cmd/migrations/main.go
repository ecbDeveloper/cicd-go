package main

import (
	"database/sql"
	"log"
	"os"
	"strconv"

	"github.com/lib/pq"
)

func main() {
	portInt, _ := strconv.Atoi(os.Getenv("DB_PORT"))

	connCfg := pq.Config{
		Host:     os.Getenv("DB_HOST"),
		Port:     uint16(portInt),
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASS"),
		Database: os.Getenv("DB_NAME"),
	}

	c, err := pq.NewConnectorConfig(connCfg)
	if err != nil {
		log.Fatalf("failed to open db connection: %v", err)
	}

	dbConn := sql.OpenDB(c)

	err = dbConn.Ping()
	if err != nil {
		log.Fatalf("failed to ping db: %v", err)
	}

	_, err = dbConn.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			email VARCHAR(320) NOT NULL UNIQUE
		)
	`)
	if err != nil {
		log.Fatalf("failed to seed db: %v", err)
	}
}
