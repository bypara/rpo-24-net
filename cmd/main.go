package main

import (
	"database/sql"
	"fmt"
	"log"

	"awesomeProject3/internal/handlers"
	"awesomeProject3/internal/repositorys"
	"awesomeProject3/internal/usecase"

	"github.com/gofiber/fiber/v3"
	_ "modernc.org/sqlite"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	db, err := sql.Open("sqlite", "users.db")
	if err != nil {
		return fmt.Errorf("open SQLite: %w", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	repo, err := repositorys.New(db)
	if err != nil {
		return err
	}

	app := fiber.New()
	handlers.Register(app, usecase.New(repo))
	return app.Listen(":3000")
}
