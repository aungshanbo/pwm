package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

type Entry struct {
	ID       int
	Service  string
	Username string
	Password string
}

func InitDB(dbFile, masterPassword string) error {
	dir := filepath.Dir(dbFile)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create directory: %v", err)
	}
	database, err := sql.Open("sqlite", dbFile)
	if err != nil {
		return err
	}
	defer database.Close()

	createTable := `
	CREATE TABLE IF NOT EXISTS accounts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		service TEXT NOT NULL,
		username TEXT NOT NULL,
		password TEXT NOT NULL
	);
	`
	_, err = database.Exec(createTable)
	if err != nil {
		return err
	}

	createMasterTable := `
	CREATE TABLE IF NOT EXISTS master (
		id INTEGER PRIMARY KEY,
		password_hash TEXT NOT NULL
	);
	`

	_, err = database.Exec(createMasterTable)
	if err != nil {
		return err
	}

	var count int
	database.QueryRow("SELECT COUNT(*) FROM master").Scan(&count)
	if count == 0 {
		hash, err := bcrypt.GenerateFromPassword([]byte(masterPassword), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		_, err = database.Exec("INSERT INTO master (id, password_hash) VALUES (1, ?)", string(hash))
		if err != nil {
			return err
		}
	}
	return nil
}

func GetDB(dbFile, masterPassword string) (*sql.DB, error) {
	database, err := sql.Open("sqlite", dbFile)
	if err != nil {
		return nil, err
	}

	var stroredHash string
	err = database.QueryRow("SELECT password_hash FROM master WHERE id = 1").Scan(&stroredHash)
	if err != nil {
		database.Close()
		return nil, err
	}

	if bcrypt.CompareHashAndPassword([]byte(stroredHash), []byte(masterPassword)) != nil {
		database.Close()
		return nil, fmt.Errorf("Invalid master password")
	}

	return database, nil
}

func SavePassword(database *sql.DB, service, username, password, masterPassword string) error {
	encrypted, err := Encrypt(password, masterPassword)
	if err != nil {
		return err
	}

	_, err = database.Exec(
		"INSERT INTO accounts (service, username, password) VALUES (?, ?, ?)",
		service, username, encrypted,
	)
	return err
}

func ListServices(database *sql.DB) ([]string, error) {
	rows, err := database.Query("SELECT DISTINCT service FROM accounts ORDER BY service")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var services []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		services = append(services, s)
	}
	return services, nil
}

func GetPasswordsByService(database *sql.DB, service, masterPassword string) ([]Entry, error) {
	rows, err := database.Query("SELECT id, username, password FROM accounts WHERE service = ?", service)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Entry
	for rows.Next() {
		var id int
		var username, enc string
		if err := rows.Scan(&id, &username, &enc); err != nil {
			return nil, err
		}
		dec, err := Decrypt(enc, masterPassword)
		if err != nil {
			return nil, err
		}
		out = append(out, Entry{ID: id, Service: service, Username: username, Password: dec})
	}
	return out, nil
}
