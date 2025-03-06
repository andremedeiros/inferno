CREATE TABLE executables (
    id uuid PRIMARY KEY,
    host_id uuid REFERENCES hosts (id) ON DELETE CASCADE,
    path character varying(256)
);
