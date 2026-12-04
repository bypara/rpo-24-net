package repositorys

import (
	"database/sql"
	"fmt"

	"awesomeProject3/internal/models"
)

type Repo struct {
	db *sql.DB
}

func New(db *sql.DB) (Repo, error) {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		age INTEGER NOT NULL
	)`)
	if err != nil {
		return Repo{}, fmt.Errorf("create users table: %w", err)
	}
	if err := createAuthTables(db); err != nil {
		return Repo{}, fmt.Errorf("create auth tables: %w", err)
	}
	return Repo{db: db}, nil
}

func (r Repo) Get() ([]models.User, error) {
	rows, err := r.db.Query("SELECT id, name, age FROM users ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]models.User, 0)
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Name, &user.Age); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

func (r Repo) Create(user models.ReqUser) error {
	_, err := r.db.Exec("INSERT INTO users (name, age) VALUES (?, ?)", user.Name, user.Age)
	return err
}

func (r Repo) Update(id int, user models.ReqUser) error {
	result, err := r.db.Exec("UPDATE users SET name = ?, age = ? WHERE id = ?", user.Name, user.Age, id)
	return checkRowsAffected(result, err, models.ErrUserNotFound)
}

func (r Repo) Delete(id int) error {
	result, err := r.db.Exec("DELETE FROM users WHERE id = ?", id)
	return checkRowsAffected(result, err, models.ErrUserNotFound)
}

func checkRowsAffected(result sql.Result, err, missing error) error {
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return missing
	}
	return nil
}
