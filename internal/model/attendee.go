package model

import "time"

type Attendee struct {
	ID           int       `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	PhoneNumber  string    `json:"phone_number"`
	RegisteredAt time.Time `json:"registered_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type AttendeeInput struct {
	Name        string
	Email       string
	PhoneNumber string
}

type AttendeeFilter struct {
	Search string // name or email contains
	Pagination
}
