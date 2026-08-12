-- Timed quest admission is independent from permanent Character.QuestInfo.
-- One row per character keeps the hot lookup/update path bounded even during
-- busy quest windows; the quest key is validated by tmServer content rules.
CREATE TABLE character_quest_runtime (
    character_id        BIGINT PRIMARY KEY REFERENCES character(id) ON DELETE CASCADE,
    quest_key           TEXT NOT NULL,
    entered_at          TIMESTAMPTZ NOT NULL,
    expires_at          TIMESTAMPTZ NOT NULL,
    return_city         SMALLINT NOT NULL CHECK (return_city BETWEEN 0 AND 255),
    cooldown_until      TIMESTAMPTZ,
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (expires_at >= entered_at)
);

CREATE INDEX character_quest_runtime_expiry_idx
    ON character_quest_runtime (expires_at);
