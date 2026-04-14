package db

import (
	"database/sql"
	"fmt"
	"os"
	"strconv"

	"github.com/lib/pq"
)

func Init() (*sql.DB, error) {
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
		return nil, fmt.Errorf("failed to opne db connection: %w", err)
	}

	dbConn := sql.OpenDB(c)

	err = dbConn.Ping()
	if err != nil {
		return nil, fmt.Errorf("failed to ping db: %w", err)
	}

	return dbConn, nil
}
