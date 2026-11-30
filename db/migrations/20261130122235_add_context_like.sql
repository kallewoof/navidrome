-- +goose Up
-- +goose StatementBegin
-- A song the user liked in a context (working out, at home): a like that counts there, on top of the star.
create table context_like (
    user_id varchar(255) not null references user (id) on delete cascade,
    media_file_id varchar(255) not null,
    context varchar(32) not null,
    created_at datetime not null,
    primary key (user_id, media_file_id, context)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table context_like;
-- +goose StatementEnd
