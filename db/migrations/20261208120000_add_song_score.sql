-- +goose Up
-- +goose StatementBegin
-- How a song sounds, as measured by an analysis run outside navidrome: the scores a client filters by for a
-- context (no extreme metal or sudden loud bursts while driving) or a mix (upbeat songs for the kids).
create table song_score (
    media_file_id varchar(255) not null primary key references media_file (id) on delete cascade,
    extreme_metal real not null,
    burst real not null,
    happy real not null,
    valence real not null,
    analyzed_at datetime not null
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table song_score;
-- +goose StatementEnd
