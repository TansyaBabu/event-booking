// Package model holds the data shapes shared by every layer
// (handler, service and repository). It has no dependency on Gin or Ent.
package model

import (
	"strings"
	"time"
)

const (
	DefaultPage  = 1
	DefaultLimit = 10
	MaxLimit     = 100
)

// Pagination is the page/limit pair taken from ?page=&limit=.
type Pagination struct {
	Page  int
	Limit int
}

// Normalize fills defaults and caps the page size.
func (p Pagination) Normalize() Pagination {
	if p.Page < 1 {
		p.Page = DefaultPage
	}
	if p.Limit < 1 {
		p.Limit = DefaultLimit
	}
	if p.Limit > MaxLimit {
		p.Limit = MaxLimit
	}
	return p
}

// Offset is the number of rows to skip for this page.
func (p Pagination) Offset() int {
	return (p.Page - 1) * p.Limit
}

// Page is a generic paginated result.
type Page[T any] struct {
	Items      []T            `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// PaginationMeta is returned with every list response.
type PaginationMeta struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

// NewPage builds a Page from items, the total row count and the request.
func NewPage[T any](items []T, total int, p Pagination) Page[T] {
	if items == nil {
		items = []T{}
	}
	pages := 0
	if p.Limit > 0 {
		pages = (total + p.Limit - 1) / p.Limit
	}
	return Page[T]{
		Items: items,
		Pagination: PaginationMeta{
			Page: p.Page, Limit: p.Limit, Total: total, TotalPages: pages,
		},
	}
}

// Date is a calendar date serialised as "YYYY-MM-DD".
type Date struct {
	time.Time
}

const DateLayout = "2006-01-02"

func (d Date) MarshalJSON() ([]byte, error) {
	return []byte(`"` + d.Format(DateLayout) + `"`), nil
}

func (d *Date) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	t, err := time.Parse(DateLayout, s)
	if err != nil {
		return err
	}
	d.Time = t
	return nil
}
