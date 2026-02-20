package domain

import "context"


type TaxiRepository interface {
	Store(ctx context.Context, ping *TaxiPing) error
}