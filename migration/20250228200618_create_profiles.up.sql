CREATE TABLE profiles (
    id uuid PRIMARY KEY,
    start_unix_nano bigint,
    period integer,
    type character varying(32),
    unit character varying(32),
    hostname character varying(128),
    ip_addr character varying(64)
);
