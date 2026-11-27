-- +goose Up
-- +goose StatementBegin
-- Every listen a client reported the end of, one row each: how long it was heard and how it ended. The
-- annotation counts are totals; this keeps each listen, so a question asked later (taste by time of day, or
-- while working out) can still be answered. No foreign key to the media file, like annotation: the history
-- outlives a file that is moved or removed.
create table listen (
    id varchar(255) not null primary key,
    user_id varchar(255) not null references user (id) on delete cascade,
    media_file_id varchar(255) not null,
    player varchar(255) not null default '',
    ended_at datetime not null,
    heard_ms integer not null,
    outcome varchar(16)
);
create index listen_user_ended on listen (user_id, ended_at);
create index listen_user_media_file on listen (user_id, media_file_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table listen;
-- +goose StatementEnd
