-- Auxiliary character progression kept by Prime 7.69 in TMSrv/run/SaveBuff.
-- It is deliberately separate from the STRUCT_MOB projection: the legacy JSON
-- fields have independent gameplay semantics and must not be overwritten by a
-- normal character autosave.
CREATE TABLE character_aux_state (
    character_id BIGINT PRIMARY KEY REFERENCES character(id) ON DELETE CASCADE,
    box_exp      INTEGER NOT NULL DEFAULT 0,
    pvm          INTEGER NOT NULL DEFAULT 0,
    health       INTEGER NOT NULL DEFAULT 0,
    sephira      INTEGER NOT NULL DEFAULT 0,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
