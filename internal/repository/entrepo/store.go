// Package entrepo implements the repository interfaces with Ent on PostgreSQL.
// All database access in the application happens in this package.
package entrepo

import (
	"context"
	"fmt"

	"event-booking/ent"
	"event-booking/internal/apperr"
	"event-booking/internal/repository"
)

// Store is the Ent-backed implementation of repository.Store.
type Store struct {
	client *ent.Client
	inTx   bool
}

var _ repository.Store = (*Store)(nil)

func NewStore(client *ent.Client) *Store {
	return &Store{client: client}
}

func (s *Store) Venues() repository.VenueRepository       { return &venueRepo{c: s.client} }
func (s *Store) Events() repository.EventRepository       { return &eventRepo{c: s.client} }
func (s *Store) Attendees() repository.AttendeeRepository { return &attendeeRepo{c: s.client} }
func (s *Store) Bookings() repository.BookingRepository   { return &bookingRepo{c: s.client} }
func (s *Store) Reports() repository.ReportRepository     { return &reportRepo{c: s.client} }

// WithTx opens an Ent transaction (client.Tx), gives fn a Store bound to it
// and commits or rolls back. tx.Client() returns an *ent.Client whose every
// query runs inside the transaction, so the same repositories are reused.
func (s *Store) WithTx(ctx context.Context, fn func(tx repository.Store) error) (err error) {
	if s.inTx { // already inside a transaction: join it
		return fn(s)
	}
	tx, err := s.client.Tx(ctx)
	if err != nil {
		return apperr.Internal(fmt.Errorf("begin transaction: %w", err))
	}
	defer func() {
		if v := recover(); v != nil {
			_ = tx.Rollback()
			panic(v)
		}
	}()
	if err := fn(&Store{client: tx.Client(), inTx: true}); err != nil {
		if rerr := tx.Rollback(); rerr != nil {
			return apperr.Internal(fmt.Errorf("rollback failed: %v (original error: %w)", rerr, err))
		}
		return err
	}
	if err := tx.Commit(); err != nil {
		return apperr.Internal(fmt.Errorf("commit transaction: %w", err))
	}
	return nil
}
