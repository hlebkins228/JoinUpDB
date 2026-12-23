-- +goose Up
-- +goose StatementBegin
do $$
begin
    if not exists (select from pg_roles where rolname = 'joinup_reader') then
        create role joinup_reader login password 'reader';
    end if;
    execute format('grant connect on database %I to joinup_reader', current_database());
end;
$$;
-- +goose StatementEnd

grant usage on schema public to joinup_reader;
grant select on image, location, users, event, member, category, event_category, review to joinup_reader;

-- +goose Down
revoke select on image, location, users, event, member, category, event_category, review from joinup_reader;
revoke usage on schema public from joinup_reader;
-- +goose StatementBegin
do $$
begin
    execute format('revoke connect on database %I from joinup_reader', current_database());
end;
$$;
-- +goose StatementEnd
