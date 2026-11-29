create table users (
    id uuid primary key default gen_random_uuid(),
    google_sub text not null unique,
    email text not null,
    created_at timestamptz not null default now()
);

create table emails (
    id uuid primary key default gen_random_uuid(),
    user_id uuid not null references users (id) on delete cascade,
    token_hash text not null unique,
    recipient text not null,
    subject text not null default '',
    tracking_enabled boolean not null default true,
    sent_at timestamptz not null default now(),
    created_at timestamptz not null default now()
);

create index emails_user_id_sent_at_idx on emails (user_id, sent_at desc);

create table opens (
    id bigserial primary key,
    email_id uuid not null references emails (id) on delete cascade,
    opened_at timestamptz not null default now(),
    ip_hash text not null,
    user_agent text not null default '',
    seconds_since_send integer not null default 0,
    classification text not null default 'unknown',
    confidence smallint
);

create index opens_email_id_opened_at_idx on opens (email_id, opened_at desc);
