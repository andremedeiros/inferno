CREATE TABLE profiles (
    id uuid PRIMARY KEY,
    host_id uuid REFERENCES hosts (id) ON DELETE CASCADE,
    created_at timestamp without time zone,
    period_nanos integer
);
