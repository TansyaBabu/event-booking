package service

import (
	"context"
	"fmt"
	"strings"

	"event-booking/internal/apperr"
	"event-booking/internal/model"
	"event-booking/internal/repository"
)

type VenueService interface {
	Create(ctx context.Context, in model.VenueInput) (*model.Venue, error)
	Get(ctx context.Context, id int) (*model.Venue, error)
	List(ctx context.Context, f model.VenueFilter) (model.Page[model.Venue], error)
	Update(ctx context.Context, id int, in model.VenueInput) (*model.Venue, error)
	Delete(ctx context.Context, id int) error
}

type venueService struct {
	store repository.Store
}

func NewVenueService(store repository.Store) VenueService {
	return &venueService{store: store}
}

func (s *venueService) validate(in *model.VenueInput) error {
	in.Name = strings.TrimSpace(in.Name)
	in.Address = strings.TrimSpace(in.Address)
	f := fieldErrors{}
	requireString(f, "name", in.Name, 150)
	requireString(f, "address", in.Address, 500)
	if in.MaxCapacity <= 0 {
		f.add("max_capacity", "max_capacity must be greater than 0")
	}
	return f.err()
}

func (s *venueService) Create(ctx context.Context, in model.VenueInput) (*model.Venue, error) {
	if err := s.validate(&in); err != nil {
		return nil, err
	}
	exists, err := s.store.Venues().NameExists(ctx, in.Name, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperr.Conflict("DUPLICATE_VENUE", fmt.Sprintf("a venue named %q already exists", in.Name))
	}
	return s.store.Venues().Create(ctx, in)
}

func (s *venueService) Get(ctx context.Context, id int) (*model.Venue, error) {
	return s.store.Venues().GetByID(ctx, id)
}

func (s *venueService) List(ctx context.Context, f model.VenueFilter) (model.Page[model.Venue], error) {
	f.Pagination = f.Pagination.Normalize()
	f.Search = strings.TrimSpace(f.Search)
	items, total, err := s.store.Venues().List(ctx, f)
	if err != nil {
		return model.Page[model.Venue]{}, err
	}
	return model.NewPage(items, total, f.Pagination), nil
}

func (s *venueService) Update(ctx context.Context, id int, in model.VenueInput) (*model.Venue, error) {
	if err := s.validate(&in); err != nil {
		return nil, err
	}
	var out *model.Venue
	err := s.store.WithTx(ctx, func(tx repository.Store) error {
		if _, err := tx.Venues().GetByID(ctx, id); err != nil {
			return err
		}
		exists, err := tx.Venues().NameExists(ctx, in.Name, id)
		if err != nil {
			return err
		}
		if exists {
			return apperr.Conflict("DUPLICATE_VENUE", fmt.Sprintf("a venue named %q already exists", in.Name))
		}
		// Rule: the venue must still fit every event already planned there.
		maxTickets, err := tx.Venues().MaxEventTickets(ctx, id)
		if err != nil {
			return err
		}
		if in.MaxCapacity < maxTickets {
			return apperr.BusinessRule("CAPACITY_BELOW_EVENT_TICKETS", fmt.Sprintf(
				"max_capacity %d is below the ticket capacity of an existing event (%d)", in.MaxCapacity, maxTickets))
		}
		out, err = tx.Venues().Update(ctx, id, in)
		return err
	})
	return out, err
}

func (s *venueService) Delete(ctx context.Context, id int) error {
	return s.store.WithTx(ctx, func(tx repository.Store) error {
		if _, err := tx.Venues().GetByID(ctx, id); err != nil {
			return err
		}
		n, err := tx.Venues().CountEvents(ctx, id)
		if err != nil {
			return err
		}
		if n > 0 {
			return apperr.Conflict("VENUE_HAS_EVENTS", fmt.Sprintf("venue %d has %d event(s); delete or move them first", id, n))
		}
		return tx.Venues().Delete(ctx, id)
	})
}
