package repositorys

import (
	"context"
	"database/sql"
	"errors"

	"awesomeProject3/internal/models"
)

func createAuthTables(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS credentials (
		user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
		login TEXT NOT NULL UNIQUE,
		password_hash BLOB NOT NULL,
		password_salt BLOB NOT NULL
	);
	CREATE TABLE IF NOT EXISTS sessions (
		user_id INTEGER NOT NULL REFERENCES credentials(user_id) ON DELETE CASCADE,
		access_hash BLOB PRIMARY KEY NOT NULL,
		refresh_hash BLOB NOT NULL UNIQUE,
		access_expires_at INTEGER NOT NULL,
		refresh_expires_at INTEGER NOT NULL
	);
	CREATE INDEX IF NOT EXISTS sessions_user_id ON sessions(user_id)`)
	return err
}

func (r Repo) RegisterUser(ctx context.Context, user models.ReqUser, login string, credentials models.Credentials) (int, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, "INSERT INTO users (name, age) VALUES (?, ?)", user.Name, user.Age)
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	result, err = tx.ExecContext(ctx, `
		INSERT INTO credentials (user_id, login, password_hash, password_salt)
		VALUES (?, ?, ?, ?) ON CONFLICT(login) DO NOTHING`,
		id, login, credentials.PasswordHash, credentials.PasswordSalt)
	if err := checkRowsAffected(result, err, models.ErrLoginTaken); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return int(id), nil
}

func (r Repo) GetCredentials(ctx context.Context, login string) (models.Credentials, error) {
	var credentials models.Credentials
	err := r.db.QueryRowContext(ctx, `
		SELECT user_id, password_hash, password_salt FROM credentials WHERE login = ?`, login).
		Scan(&credentials.UserID, &credentials.PasswordHash, &credentials.PasswordSalt)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Credentials{}, models.ErrUnauthorized
	}
	return credentials, err
}

func (r Repo) CreateSession(ctx context.Context, userID int, session models.Session) error {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO sessions (user_id, access_hash, refresh_hash, access_expires_at, refresh_expires_at)
		SELECT user_id, ?, ?, ?, ? FROM credentials WHERE user_id = ?`,
		session.AccessHash, session.RefreshHash, session.AccessExpiresAt, session.RefreshExpiresAt, userID)
	return checkRowsAffected(result, err, models.ErrUnauthorized)
}

func (r Repo) GetSessionUser(ctx context.Context, accessHash []byte, now int64) (int, error) {
	var userID int
	err := r.db.QueryRowContext(ctx, `
		SELECT user_id FROM sessions WHERE access_hash = ? AND access_expires_at > ?`, accessHash, now).
		Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, models.ErrUnauthorized
	}
	return userID, err
}

func (r Repo) RotateSession(ctx context.Context, refreshHash []byte, now int64, session models.Session) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE sessions SET access_hash = ?, refresh_hash = ?, access_expires_at = ?, refresh_expires_at = ?
		WHERE refresh_hash = ? AND refresh_expires_at > ?`,
		session.AccessHash, session.RefreshHash, session.AccessExpiresAt, session.RefreshExpiresAt, refreshHash, now)
	return checkRowsAffected(result, err, models.ErrUnauthorized)
}
