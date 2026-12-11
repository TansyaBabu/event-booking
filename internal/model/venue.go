package model

import "time"

type Venue struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Address     string    `json:"address"`
	MaxCapacity int       `json:"max_capacity"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// VenueInput is what the service accepts to create or update a venue.
type VenueInput struct {
	Name        string
	Address     string
	MaxCapacity int
}

type VenueFilter struct {
	Search string // matches name, case-insensitive
	Pagination
}
