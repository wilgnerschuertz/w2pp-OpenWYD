CREATE TABLE mob_binary_template (
    template_kind TEXT NOT NULL,
    template_key TEXT NOT NULL,
    body BYTEA NOT NULL CHECK (octet_length(body) = 816),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (template_kind, template_key)
);
