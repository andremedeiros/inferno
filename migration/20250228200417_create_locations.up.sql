CREATE TABLE locations (
    id uuid PRIMARY KEY,
    parent_id uuid,
    binary_id uuid REFERENCES binaries (id),
    filename character varying(128),
    function character varying(128),
    line integer,
    "offset" integer
);

CREATE UNIQUE INDEX locations_binary_id_filename_function_line_offset_idx ON locations (
    binary_id uuid_ops,
    filename text_ops,
    function text_ops,
    line int4_ops,
    "offset" int4_ops
);
