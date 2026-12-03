package client

import (
	"context"
	"database/sql"
	"log"
	database "m-faheem-khan/oauth2/pkg/db"
)

type Client struct {
	Name         string `json:"name"`
	Website      string `json:"website"`
	CallbackUrl  string `json:"callback_url"`
	ClientId     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	IsActive     int    `json:"is_active"`
}

type Store struct {
	db *database.DB
}

func NewStore(db *database.DB) *Store {
	return &Store{db: db}
}

func (s *Store) SetupClientTable() {
	log.Println("Creating Client Table")
	query := `CREATE TABLE IF NOT EXISTS clients (
    client_id     TEXT PRIMARY KEY,
    name          TEXT NOT NULL,
    website       TEXT NOT NULL DEFAULT '',
    callback_url  TEXT NOT NULL DEFAULT '',
    client_secret TEXT NOT NULL,
    is_active     INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0, 1))
)`
	_, err := s.db.Write.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
	return
}

// Get/Register/Disable
func RegisterClient(ctx context.Context, db *sql.DB, c Client) error {
	query := `
		INSERT INTO clients (client_id, name, website, callback_url, client_secret, is_active)
		VALUES (?, ?, ?, ?, ?, ?)`

	_, err := db.ExecContext(ctx, query,
		c.ClientId,
		c.Name,
		c.Website,
		c.CallbackUrl,
		c.ClientSecret,
		c.IsActive,
	)
	return err
}

func DeleteClient(ctx context.Context, db *sql.DB, client_id string) error {
	query := `DELETE FROM clients WHERE client_id = ?`
	_, err := db.ExecContext(ctx, query, client_id)
	return err
}

func GetClient(ctx context.Context, db *sql.DB, id string) (Client, error) {
	query := `
		SELECT client_id, name, website, callback_url, client_secret, is_active
		FROM clients
		WHERE client_id = ?`

	var c Client
	err := db.QueryRowContext(ctx, query, id).Scan(
		&c.ClientId,
		&c.Name,
		&c.Website,
		&c.CallbackUrl,
		&c.ClientSecret,
		&c.IsActive,
	)
	return c, err
}
