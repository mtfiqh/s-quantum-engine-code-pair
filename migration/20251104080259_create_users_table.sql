-- +goose Up
-- +goose StatementBegin
create table if not exists users
(
    id         uuid        not null
        constraint users_pk
            primary key,
    username   varchar     not null,
    created_at timestamptz not null,
    updated_at timestamptz not null,
    deleted_at timestamptz
);

create unique index if not exists users_username_uindex
    on users (username);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table if exists users;
-- +goose StatementEnd
