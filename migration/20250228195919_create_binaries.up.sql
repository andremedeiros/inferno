CREATE TABLE binaries (
    id uuid PRIMARY KEY,
    path character varying(128),
    hash character varying(32)
);
