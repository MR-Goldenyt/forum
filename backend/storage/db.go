package storage

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

func InitDB() *sql.DB {
	db, err := sql.Open("sqlite3", "./backend/storage/forum.db")
	if err != nil {
		log.Fatal(err)
	}

	// Adjust path to internal folder
	schema, err := os.ReadFile("./backend/models/db.sql")
	if err != nil {
		log.Fatal(err)
	}

	_, err = db.Exec(string(schema))
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("✅ Database initialized successfully")
	return db
}
