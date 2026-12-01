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

type User struct {
	ID    string
	Email string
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

func (s *Store) UpsertUser(ctx context.Context, googleSub, email string) (User, error) {
	var u User
	err := s.db.QueryRowContext(ctx,
		`insert into users (google_sub, email) values ($1, $2)
		 on conflict (google_sub) do update set email = excluded.email
		 returning id, email`,
		googleSub, email,
	).Scan(&u.ID, &u.Email)
	return u, err
}

func (s *Store) CreateEmail(ctx context.Context, userID, tokenHash, recipient, subject string) (string, error) {
	var id string
	err := s.db.QueryRowContext(ctx,
		`insert into emails (user_id, token_hash, recipient, subject)
		 values ($1, $2, $3, $4) returning id`,
		userID, tokenHash, recipient, subject,
	).Scan(&id)
	return id, err
}
