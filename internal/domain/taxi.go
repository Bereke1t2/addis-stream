package domain

import (
	"errors"

)

type TaxiPing struct {
	ID        string  `json:"id"`
	Latitude  float64 `json:"lat"`
	Longitude float64 `json:"long"`
	Speed     float64 `json:"speed"`
	Timestamp string  `json:"timestamp"`
}

var (
	ErrInvalidTaxiPing       = errors.New("invalid taxi ping data")
	ErrFailedToStoreTaxiPing = errors.New("failed to store taxi ping data")
)
