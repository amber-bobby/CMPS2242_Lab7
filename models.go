package main

import "database/sql"

type application struct {
	db *sql.DB
}

type Student struct {
	ID    int
	Name  string
	Email string
}

type Course struct {
	ID    int
	Title string
	Code  string
}
