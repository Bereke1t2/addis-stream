package persistence

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/bereke1t2/addis-stream/internal/domain"
)

type ConsoleTaxiRepository struct{}

func NewConsoleTaxiRepository() *ConsoleTaxiRepository {
	return &ConsoleTaxiRepository{}
}

func (r *ConsoleTaxiRepository) Store(ctx context.Context, ping *domain.TaxiPing) error {
	if ping == nil {
		return errors.New("ping is nil")
	}

	t, err := time.Parse(time.RFC3339, ping.Timestamp)
	if err != nil {
		log.Printf("Received Taxi Ping: ID=%s, Latitude=%.6f, Longitude=%.6f, Timestamp=invalid (%v)\n",
			ping.ID, ping.Latitude, ping.Longitude, err)
	} else {
		log.Printf("Received Taxi Ping: ID=%s, Latitude=%.6f, Longitude=%.6f, Timestamp=%s\n",
			ping.ID, ping.Latitude, ping.Longitude, t.Format(time.RFC3339))
	}
	return nil
}
