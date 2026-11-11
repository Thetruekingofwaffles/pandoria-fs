package engine

// activate when you have a database

/* 
import (
	"database/sql"
	"github.com/mattn/go-sqlite3"
	"errors"
)

// Will be shared between seperate go routines to represent the filesystem
// Also will be used to for finding files and stuff, very important
type DBEngine struct {
	db *sql.DB
}

// High Level API
// Use it to start the database or create one
func Open_DB() (DBEngine, error) {
	db, err := sql.Open("sqlite3", "pandoriaDB")

	if err != nil {
		
	}
	
}
*/