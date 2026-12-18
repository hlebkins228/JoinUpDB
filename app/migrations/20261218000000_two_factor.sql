-- +goose Up
alter table users add column two_factor_email text not null default '';

-- +goose Down
alter table users drop column two_factor_email;
