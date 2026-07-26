package main

import (
	"database/sql"
	"errors"
	"fmt"

	_ "modernc.org/sqlite" // Import the SQLite driver implicitly
)

// Global database pointer used by all functions in this file
var db *sql.DB

// InitDB opens the database and automatically creates the schema
func InitDB(path string) error {
	var err error
	// 1. Open (or create) the SQLite database file
	db, err = sql.Open("sqlite", path)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	// 2. Ping to verify the connection works
	if err = db.Ping(); err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	// 3. Automatically execute the schema statement
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL
	);`

	_, err = db.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to create table: %w", err)
	}

	return nil
}

// CreateUser inserts a pre-hashed password into the database
func CreateUserDB(username, password string) error {
	query := `INSERT INTO users (username, password) VALUES (?, ?);`
	_, err := db.Exec(query, username, password)
	if err != nil {
		return fmt.Errorf("failed to insert user: %w", err)
	}
	return nil
}

// GetAllUsers returns a slice of all usernames
func GetAllUsers() ([]string, error) {
	query := `SELECT username FROM users;`
	rows, err := db.Query(query) //cursor and error
	if err != nil {
		return nil, fmt.Errorf("failed to query users: %w", err)
	}
	defer rows.Close()

	var usernames []string
	for rows.Next() {
		var username string
		if err := rows.Scan(&username); err != nil {
			return nil, fmt.Errorf("failed to scan username: %w", err)
		}
		usernames = append(usernames, username)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return usernames, nil
}

// UpdateUser updates the password hash for a specific user
func UpdateUserDB(username, newPassword string) error {
	query := `UPDATE users SET password = ? WHERE username = ?;`
	result, err := db.Exec(query, newPassword, username)
	if err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return errors.New("user not found to update")
	}
	return nil
}

// UserExists checks if a username is already taken
func UserExists(username string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE username = ?);`
	var exists bool
	err := db.QueryRow(query, username).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check user existence: %w", err)
	}
	return exists, nil
}

// DeleteUser removes a user by their username
func DeleteUserDB(username string) error {
	query := `DELETE FROM users WHERE username = ?;`
	result, err := db.Exec(query, username)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return errors.New("user not found to delete")
	}
	return nil
}

// GetUserCount returns total row count
func GetUserCount() (int, error) {
	query := `SELECT COUNT(*) FROM users;`
	var count int
	err := db.QueryRow(query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count users: %w", err)
	}
	return count, nil
}
