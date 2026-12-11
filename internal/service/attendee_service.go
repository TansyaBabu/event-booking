package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"event-booking/internal/apperr"
	"event-booking/internal/model"
	"event-booking/internal/repository"
)

var (
	emailPattern = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	phonePattern = regexp.MustCompile(`^\+?[0-9]{10,15}$`)
)

type AttendeeService interface {
	Register(ctx context.Context, in model.AttendeeInput) (*model.Attendee, error)
	Get(ctx context.Context, id int) (*model.Attendee, error)
	List(ctx context.Context, f model.AttendeeFilter) (model.Page[model.Attendee], error)
	Update(ctx context.Context, id int, in model.AttendeeInput) (*model.Attendee, error)
}

type attendeeService struct {
	store repository.Store
}

func NewAttendeeService(store repository.Store) AttendeeService {
	return &attendeeService{store: store}
}

func (s *attendeeService) validate(in *model.AttendeeInput) error {
	in.Name = strings.TrimSpace(in.Name)
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.PhoneNumber = strings.ReplaceAll(strings.TrimSpace(in.PhoneNumber), " ", "")

	f := fieldErrors{}
	requireString(f, "name", in.Name, 100)
	switch {
	case in.Email == "":
		f.add("email", "email is required")
	case len(in.Email) > 255 || !emailPattern.MatchString(in.Email):
		f.add("email", "email must be a valid email address")
	}
	switch {
	case in.PhoneNumber == "":
		f.add("phone_number", "phone_number is required")
	case !phonePattern.MatchString(in.PhoneNumber):
		f.add("phone_number", "phone_number must contain 10 to 15 digits, optionally starting with +")
	}
	return f.err()
}

func duplicateEmail(email string) error {
	return apperr.Conflict("DUPLICATE_EMAIL", fmt.Sprintf("an attendee with email %s is already registered", email))
}

func (s *attendeeService) Register(ctx context.Context, in model.AttendeeInput) (*model.Attendee, error) {
	if err := s.validate(&in); err != nil {
		return nil, err
	}
	exists, err := s.store.Attendees().EmailExists(ctx, in.Email, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, duplicateEmail(in.Email)
	}
	a, err := s.store.Attendees().Create(ctx, in)
	if apperr.Code(err) == "DUPLICATE" { // lost a race with a parallel request: UNIQUE caught it
		return nil, duplicateEmail(in.Email)
	}
	return a, err
}

func (s *attendeeService) Get(ctx context.Context, id int) (*model.Attendee, error) {
	return s.store.Attendees().GetByID(ctx, id)
}

func (s *attendeeService) List(ctx context.Context, f model.AttendeeFilter) (model.Page[model.Attendee], error) {
	f.Pagination = f.Pagination.Normalize()
	f.Search = strings.TrimSpace(f.Search)
	items, total, err := s.store.Attendees().List(ctx, f)
	if err != nil {
		return model.Page[model.Attendee]{}, err
	}
	return model.NewPage(items, total, f.Pagination), nil
}

func (s *attendeeService) Update(ctx context.Context, id int, in model.AttendeeInput) (*model.Attendee, error) {
	if err := s.validate(&in); err != nil {
		return nil, err
	}
	if _, err := s.store.Attendees().GetByID(ctx, id); err != nil {
		return nil, err
	}
	exists, err := s.store.Attendees().EmailExists(ctx, in.Email, id)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, duplicateEmail(in.Email)
	}
	a, err := s.store.Attendees().Update(ctx, id, in)
	if apperr.Code(err) == "DUPLICATE" {
		return nil, duplicateEmail(in.Email)
	}
	return a, err
}
