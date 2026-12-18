create table if not exists run (
    id text primary key,
    suite text not null,
    profile text not null,
    mode text not null,
    started timestamptz not null,
    duration_s integer not null,
    planned_errors integer not null,
    cpu_layout text not null,
    app_image text not null
);
create table if not exists phase (
    run_id text references run, name text, start_s integer, end_s integer, users integer,
    primary key (run_id, start_s)
);
create table if not exists request (
    run_id text references run, at timestamptz, operation text, ms double precision,
    status integer, injected boolean, outcome text
);
create index if not exists request_time on request (run_id, at);
create table if not exists resource (
    run_id text references run, at timestamptz, component text, cpu double precision,
    ram bigint, read_bps double precision, write_bps double precision
);
create index if not exists resource_time on resource (run_id, at);

create or replace view measured_resource as
select q.* from resource q join run r on r.id = q.run_id
where q.at >= r.started and q.at < r.started + r.duration_s * interval '1 second';

create or replace view measured_request as
select q.* from request q join run r on r.id = q.run_id
where q.at >= r.started and q.at < r.started + r.duration_s * interval '1 second';

create or replace view phase_result as
select p.*, count(q.at) as requests,
       percentile_cont(0.95) within group (order by q.ms) as p95,
       count(*) filter (where q.outcome = 'failure')::float / nullif(count(q.at), 0) as failure_rate,
       count(q.at)::float / (p.end_s - p.start_s) as rps
from phase p join run r on r.id = p.run_id
left join request q on q.run_id = r.id
    and q.at >= r.started + p.start_s * interval '1 second'
    and q.at < r.started + p.end_s * interval '1 second'
group by p.run_id, p.start_s;

create or replace view rps_second as
select r.id as run_id, s as sec, r.started + s * interval '1 second' as at,
       count(q.at) as rps, count(q.at) filter (where q.outcome = 'failure') as failures,
       count(q.at) filter (where q.outcome = 'expected') as expected
from run r cross join lateral generate_series(0, r.duration_s - 1) s
left join request q on q.run_id = r.id
    and q.at >= r.started + s * interval '1 second'
    and q.at < r.started + (s + 1) * interval '1 second'
group by r.id, s;

create or replace view recovery as
with windows as (
    select p.run_id, s, count(q.at) > 0
        and percentile_cont(0.95) within group (order by q.ms) <= 500
        and count(*) filter (where q.outcome = 'failure') < 0.01 * count(q.at) as healthy
    from phase p join run r on r.id = p.run_id
    cross join lateral generate_series(0, p.end_s - p.start_s - 10, 10) s
    left join request q on q.run_id = r.id
        and q.at >= r.started + (p.start_s + s) * interval '1 second'
        and q.at < r.started + (p.start_s + s + 10) * interval '1 second'
    where p.name = 'recovery'
    group by p.run_id, s
), pairs as (
    select *, lag(healthy) over (partition by run_id order by s) as previous from windows
)
select b.run_id, case
    when b.requests = 0 or b.p95 > 500 or b.failure_rate >= 0.01 then 'Базовая фаза нестабильна'
    when h.requests = 0 then 'Недостаточно данных на пике'
    when h.p95 <= 500 and h.failure_rate < 0.01 then 'На пике порог не нарушен'
    when min(s) filter (where healthy and previous) is null then 'Восстановление не подтверждено'
    else 'Восстановление подтверждено' end as result,
    case when b.p95 <= 500 and b.failure_rate < 0.01 and (h.p95 > 500 or h.failure_rate >= 0.01)
         then min(s + 10) filter (where healthy and previous) end as confirmed_s
from phase_result b join phase_result h on h.run_id = b.run_id and h.name = 'peak'
left join pairs on pairs.run_id = b.run_id
where b.name = 'baseline'
group by b.run_id, b.requests, b.p95, b.failure_rate, h.requests, h.p95, h.failure_rate;

do $$
begin
    if not exists (select from pg_roles where rolname = 'metrics_reader') then
        create role metrics_reader login password 'reader';
    end if;
end $$;
grant usage on schema public to metrics_reader;
grant select on all tables in schema public to metrics_reader;
