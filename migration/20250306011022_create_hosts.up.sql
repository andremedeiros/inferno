CREATE TABLE hosts (
    id uuid PRIMARY KEY,
    created_at timestamp without time zone,
    hostname character varying(64)
);
