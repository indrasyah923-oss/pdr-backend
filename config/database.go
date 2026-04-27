package config

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/go-sql-driver/mysql"
)

func ConnectDatabase() (*sql.DB, error) {
	// load .env
	err := godotenv.Load()
	if err != nil {
		return nil, err
	}

	// DSN
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASS"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	// buka koneksi
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	// cek koneksi
	if err := db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}