-- +goose Up
-- +goose StatementBegin
-- Keys another app uses instead of a user's password (the OpenSubsonic apiKey parameter). Only a hash of the
-- key is kept; the scope says which endpoints it may call.
create table api_key (
    id varchar(255) not null primary key,
    user_id varchar(255) not null references user (id) on delete cascade,
    name varchar(255) not null,
    scope varchar(32) not null,
    key_hash varchar(64) not null unique,
    created_at datetime not null,
    unique (user_id, name)
);

-- What the user was doing, as reported by other apps: a context turning on or off at a time. Kept as sent and
-- folded in time order when read, so a late or backdated report still applies to the listens it covers.
create table context_event (
    id varchar(255) not null primary key,
    user_id varchar(255) not null references user (id) on delete cascade,
    context varchar(32) not null,
    active boolean not null,
    at datetime not null,
    detail varchar(255) not null default '',
    source varchar(255) not null default '',
    received_at datetime not null,
    unique (user_id, context, active, at)
);
create index context_event_user_at on context_event (user_id, at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table context_event;
drop table api_key;
-- +goose StatementEnd
