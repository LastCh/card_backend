package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"

	"lab2/internal/auth"
	"lab2/internal/config"
)

func Open(cfg config.Config) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(cfg.SQLitePath), 0o755); err != nil {
		return nil, fmt.Errorf("create db dir: %w", err)
	}

	db, err := sql.Open("sqlite", cfg.SQLitePath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)
	db.SetConnMaxIdleTime(0)

	if err := configureSQLite(db); err != nil {
		_ = db.Close()
		return nil, err
	}

	if err := goose.SetDialect("sqlite3"); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("set goose dialect: %w", err)
	}

	if err := goose.Up(db, "migrations"); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	if err := ensureDefaultUsers(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ensure default users: %w", err)
	}

	return db, nil
}

func configureSQLite(db *sql.DB) error {
	pragmas := []string{
		"PRAGMA foreign_keys = ON;",
		"PRAGMA journal_mode = WAL;",
		"PRAGMA busy_timeout = 5000;",
	}

	for _, pragma := range pragmas {
		if _, err := db.Exec(pragma); err != nil {
			return fmt.Errorf("apply %s: %w", pragma, err)
		}
	}

	if err := db.Ping(); err != nil {
		return fmt.Errorf("ping sqlite: %w", err)
	}

	return nil
}

func ensureDefaultUsers(db *sql.DB) error {
	if err := ensureUser(db, "admin", "Default Administrator", "admin123", true); err != nil {
		return err
	}

	if err := ensureUser(db, "user", "Default User", "user123", false); err != nil {
		return err
	}

	return nil
}

func ensureUser(db *sql.DB, username, fullName, password string, isAdmin bool) error {
	var exists int
	if err := db.QueryRow("SELECT COUNT(1) FROM users WHERE username = ?", username).Scan(&exists); err != nil {
		return err
	}

	if exists > 0 {
		return nil
	}

	now := time.Now().UTC()
	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}

	_, err = db.Exec(`
        INSERT INTO users (username, full_name, password_hash, is_admin, created_at, updated_at)
        VALUES (?, ?, ?, ?, ?, ?)
    `, username, fullName, passwordHash, isAdmin, now, now)

	return err
}
