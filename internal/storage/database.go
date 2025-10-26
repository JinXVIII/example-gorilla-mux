package storage

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

// InitDB menginisialisasi koneksi ke database PostgreSQL
func InitDB() (*sql.DB, error) {
	// Konfigurasi koneksi database
	// Ganti dengan detail koneksi database Anda
	connStr := "user=root password=root dbname=belajar-gorilla-mux-db sslmode=disable"

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		return nil, err
	}

	fmt.Println("Successfully connected to database!")

	// Membuat tabel users jika belum ada
	err = createTable(db)
	if err != nil {
		return nil, err
	}

	return db, nil
}

// createTable membuat tabel users di database
func createTable(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		name VARCHAR(100) NOT NULL,
		email VARCHAR(100) UNIQUE NOT NULL,
		age INTEGER
	);`

	_, err := db.Exec(query)
	if err != nil {
		return err
	}

	fmt.Println("Table users created or already exists")
	return nil
}
