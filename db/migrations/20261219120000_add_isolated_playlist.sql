-- +goose Up
-- +goose StatementBegin
-- A playlist whose listens and likes are its own (a season's music): played from it, a song moves none of the
-- user's play counts, outcome counts or likes elsewhere. A table of its own rather than a playlist column, since
-- several paths rewrite whole playlist rows (an m3u import, the web UI) and would reset one.
create table isolated_playlist (
    playlist_id varchar(255) not null primary key references playlist (id) on delete cascade
);
-- A song the user liked within an isolated playlist: a like that counts there only, without the star.
create table playlist_like (
    user_id varchar(255) not null references user (id) on delete cascade,
    playlist_id varchar(255) not null references playlist (id) on delete cascade,
    media_file_id varchar(255) not null,
    created_at datetime not null,
    primary key (user_id, playlist_id, media_file_id)
);
-- The isolated playlist a listen was played from; empty for every other listen. No foreign key: a listen from
-- a playlist deleted since stays out of the user's overall history.
alter table listen add column playlist_id varchar(255) not null default '';
create index listen_user_playlist on listen (user_id, playlist_id, media_file_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop index listen_user_playlist;
alter table listen drop column playlist_id;
drop table playlist_like;
drop table isolated_playlist;
-- +goose StatementEnd
