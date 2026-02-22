package persistence

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bereke1t2/addis-stream/internal/domain"
	_ "github.com/lib/pq"
)

type PostgresTaxiRepository struct {
	db *sql.DB
}

func NewPostgresTaxiRepository(db *sql.DB) *PostgresTaxiRepository {
	return &PostgresTaxiRepository{db: db}
}

func (r *PostgresTaxiRepository) Store(ctx context.Context, ping *domain.TaxiPing) error {
	query := `INSERT INTO taxi_pings (taxi_id, latitude, longitude, speed, created_at) VALUES ($1, $2, $3, $4, $5)`

	_, err := r.db.ExecContext(ctx, query, ping.ID, ping.Latitude, ping.Longitude, ping.Speed, ping.Timestamp)
	if err != nil {
		return fmt.Errorf("failed to store taxi ping: %w", err)
	}
	fmt.Printf("Stored Taxi Ping: ID=%s, Latitude=%.6f, Longitude=%.6f, Speed=%.2f, Timestamp=%s\n",
		ping.ID, ping.Latitude, ping.Longitude, ping.Speed, ping.Timestamp)
	return nil
}

