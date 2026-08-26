package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrProjectNotFound = errors.New("project not found")

type DB struct {
	pool *pgxpool.Pool
}

func Connect(ctx context.Context, dsn string) (*DB, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, err
	}
	return &DB{pool: pool}, nil
}

func (db *DB) Close() {
	db.pool.Close()
}

// ProjectIDByAPIKey resolves an API key to a project id. Used to authenticate
// incoming events without requiring the client SDK to send anything beyond
// the key itself.
func (db *DB) ProjectIDByAPIKey(ctx context.Context, apiKey string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	var projectID string
	err := db.pool.QueryRow(ctx, `SELECT id FROM projects WHERE api_key = $1`, apiKey).Scan(&projectID)
	if err != nil {
		return "", ErrProjectNotFound
	}
	return projectID, nil
}
