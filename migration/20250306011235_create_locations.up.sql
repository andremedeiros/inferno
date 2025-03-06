CREATE TABLE locations (
    id uuid PRIMARY KEY,
    parent_id uuid,
    executable_id uuid REFERENCES executables (id) ON DELETE CASCADE,
    htlhash character varying(32),
    address numeric,
    folded boolean,
    frame_type character varying(16),
    filename character varying(64),
    line integer,
    function character varying(512),
    memory_start numeric,
    memory_limit numeric,
    file_offset numeric
);
