CREATE TABLE samples (
    id uuid PRIMARY KEY,
    profile_id uuid REFERENCES profiles (id) ON DELETE CASCADE,
    executable_id uuid REFERENCES executables (id) ON DELETE CASCADE,
    location_id uuid REFERENCES locations (id) ON DELETE CASCADE,
    container_id character varying(128),
    thread_name character varying(64),
    pid integer,
    hits integer
);
