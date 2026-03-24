package main

import (
	"flag"
	"log/slog"
	"os"
)

func main() {

	dsn := flag.String("dsn", "postgres://university:password@localhost/university", "PostgreSQL DSN")

	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	db, err := openDB(*dsn)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	defer db.Close()

	app := &application{
		db: db}

	logger.Info("database connection pool established")

	err = app.createStudent("Amber", "amber@email.com")
	if err != nil {
		logger.Error(err.Error())
	}

	students, _ := app.getStudents()
	for _, s := range students {
		logger.Info("student", "id", s.ID, "name", s.Name)
	}
}
