package ent

// The sql/lock feature adds ForUpdate() to query builders so that rows can
// be locked (SELECT ... FOR UPDATE) inside a transaction while booking.
//go:generate go run -mod=mod entgo.io/ent/cmd/ent generate --feature sql/lock ./schema
