CREATE TABLE samples (
    id uuid PRIMARY KEY,
    profile_id uuid REFERENCES profiles (id),
    binary_id uuid REFERENCES binaries (id),
    location_id uuid REFERENCES locations (id),
    unix_nano bigint,
    process_id integer
);
