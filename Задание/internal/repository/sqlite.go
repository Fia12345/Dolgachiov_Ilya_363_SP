package repository

import (
 "database/sql"
 _ "modernc.org/sqlite"
)

type Repo struct {
 DB *sql.DB
}

func New(db *sql.DB) *Repo {
 return &Repo{DB: db}
}

func (r *Repo) AddBook(title, author, isbn string, year int) error {
 query := `INSERT INTO books (id, title, author, isbn, year, status) VALUES (?, ?, ?, ?, ?, ?)`
 id := "some-unique-id" 
 _, err := r.DB.Exec(query, id, title, author, isbn, year, "Available")
 return err
}