truncate users, location, event restart identity cascade;
insert into users (name, age, login, password, created_at, city)
select 'Participant ' || n, 25, 'visitor' || n,
       '$2b$10$eVqVjo3DO8T0mDjkEygyWeegEd3oRmhQ4inwPAR5aNCsUbeZn7dAO',
       '2026-01-01', 'Moscow'
from generate_series(1, :accounts) n;

insert into location (name, longitude, latitude, address)
values ('Park', 37.62, 55.75, 'Park entrance');

insert into event (name, description, telegram_chat_url, created_at, updated_at, event_date, city, creator_id, location_id)
select 'Meetup ' || n, '', '', '2026-01-01', '2026-01-01', '2099-01-01',
       'Moscow', 1, 1
from generate_series(1, 40) n;
analyze;
