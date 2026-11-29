package store

import (
	"context"
	"database/sql"
	"errors"
)

var ErrNotFound = errors.New("not found")

type Store struct {
	db *sql.DB
}

func New(db *sql.DB) *Store {
	return &Store{db: db}
}

type Email struct {
	ID              string
	TrackingEnabled bool
}

type Open struct {
	EmailID   string
	IPHash    string
	UserAgent string
}

func (s *Store) EmailByTokenHash(ctx context.Context, hash string) (Email, error) {
	var e Email
	err := s.db.QueryRowContext(ctx,
		`select id, tracking_enabled from emails where token_hash = $1`, hash,
	).Scan(&e.ID, &e.TrackingEnabled)
	if errors.Is(err, sql.ErrNoRows) {
		return Email{}, ErrNotFound
	}
	return e, err
}

func (s *Store) RecordOpen(ctx context.Context, o Open) error {
	_, err := s.db.ExecContext(ctx,
		`insert into opens (email_id, ip_hash, user_agent, seconds_since_send)
		 select id, $2, $3, greatest(0, extract(epoch from (now() - sent_at))::int)
		 from emails where id = $1`,
		o.EmailID, o.IPHash, o.UserAgent,
	)
	return err
}
