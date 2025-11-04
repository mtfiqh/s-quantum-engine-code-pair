-- +goose Up
-- +goose StatementBegin
create table if not exists otps
(
    id         uuid
        constraint otps_pk
            primary key,
    code       varchar,
    user_id    uuid
        constraint otps_users_id_fk
            references users,
    created_at timestamptz not null,
    expired_at timestamptz not null,
    is_active  bool
);

create index if not exists otps_code_expired_at_is_active_user_id_index
    on otps (code, expired_at, is_active, user_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table if exists otps;
-- +goose StatementEnd
