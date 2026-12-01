package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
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
	SentAt          time.Time
}

type EmailSummary struct {
	ID              string
	Recipient       string
	Subject         string
	TrackingEnabled bool
	SentAt          time.Time
	OpenCount       int
	HumanOpens      int
	AutomaticOpens  int
	LastHumanOpenAt *time.Time
}

type OpenRecord struct {
	OpenedAt         time.Time
	Classification   string
	Confidence       int
	SecondsSinceSend int
}

type Open struct {
	EmailID          string
	IPHash           string
	UserAgent        string
	SecondsSinceSend int
	Classification   string
	Confidence       int
}

func (s *Store) EmailByTokenHash(ctx context.Context, hash string) (Email, error) {
	var e Email
	err := s.db.QueryRowContext(ctx,
		`select id, tracking_enabled, sent_at from emails where token_hash = $1`, hash,
	).Scan(&e.ID, &e.TrackingEnabled, &e.SentAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Email{}, ErrNotFound
	}
	return e, err
}

func (s *Store) RecordOpen(ctx context.Context, o Open) error {
	_, err := s.db.ExecContext(ctx,
		`insert into opens (email_id, ip_hash, user_agent, seconds_since_send, classification, confidence)
		 values ($1, $2, $3, $4, $5, $6)`,
		o.EmailID, o.IPHash, o.UserAgent, o.SecondsSinceSend, o.Classification, o.Confidence,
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

func (s *Store) ListEmails(ctx context.Context, userID string, limit int) ([]EmailSummary, error) {
	rows, err := s.db.QueryContext(ctx,
		`select e.id, e.recipient, e.subject, e.tracking_enabled, e.sent_at, count(o.id),
		        count(o.id) filter (where o.classification = 'human'),
		        count(o.id) filter (where o.classification = 'automatic'),
		        max(o.opened_at) filter (where o.classification = 'human')
		 from emails e
		 left join opens o on o.email_id = e.id
		 where e.user_id = $1
		 group by e.id
		 order by e.sent_at desc
		 limit $2`,
		userID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	emails := []EmailSummary{}
	for rows.Next() {
		var e EmailSummary
		var last sql.NullTime
		if err := rows.Scan(&e.ID, &e.Recipient, &e.Subject, &e.TrackingEnabled, &e.SentAt, &e.OpenCount, &e.HumanOpens, &e.AutomaticOpens, &last); err != nil {
			return nil, err
		}
		if last.Valid {
			t := last.Time
			e.LastHumanOpenAt = &t
		}
		emails = append(emails, e)
	}
	return emails, rows.Err()
}

func (s *Store) ListOpens(ctx context.Context, userID, emailID string, limit int) ([]OpenRecord, error) {
	var owned bool
	err := s.db.QueryRowContext(ctx,
		`select exists (select 1 from emails where id = $1 and user_id = $2)`,
		emailID, userID,
	).Scan(&owned)
	if err != nil {
		return nil, err
	}
	if !owned {
		return nil, ErrNotFound
	}

	rows, err := s.db.QueryContext(ctx,
		`select opened_at, classification, coalesce(confidence, 0), seconds_since_send
		 from opens
		 where email_id = $1
		 order by opened_at desc
		 limit $2`,
		emailID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	opens := []OpenRecord{}
	for rows.Next() {
		var o OpenRecord
		if err := rows.Scan(&o.OpenedAt, &o.Classification, &o.Confidence, &o.SecondsSinceSend); err != nil {
			return nil, err
		}
		opens = append(opens, o)
	}
	return opens, rows.Err()
}

func (s *Store) PurgeBefore(ctx context.Context, cutoff time.Time) (int64, int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback()

	oldOpens, err := tx.ExecContext(ctx, `delete from opens where opened_at < $1`, cutoff)
	if err != nil {
		return 0, 0, err
	}
	oldEmails, err := tx.ExecContext(ctx, `delete from emails where sent_at < $1`, cutoff)
	if err != nil {
		return 0, 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, 0, err
	}
	opens, _ := oldOpens.RowsAffected()
	emails, _ := oldEmails.RowsAffected()
	return opens, emails, nil
}
