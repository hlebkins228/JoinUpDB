CREATE TABLE measurements (
    scenario text,
    mode text,
    component text,
    requests integer,
    cpu double precision,
    avg_mib double precision,
    peak_mib double precision,
    PRIMARY KEY (scenario, mode, component)
);

CREATE ROLE metrics_reader LOGIN PASSWORD 'reader';
GRANT SELECT ON measurements TO metrics_reader;
