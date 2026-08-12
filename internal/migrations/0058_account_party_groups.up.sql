-- Parties belong to accounts, never character slots. This preserves a group
-- through "Trocar Personagem" while live presentation remains character-owned.
CREATE TABLE party_group (
    id                BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    leader_account_id BIGINT NOT NULL REFERENCES account(id) ON DELETE CASCADE,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE party_group_member (
    party_id   BIGINT NOT NULL REFERENCES party_group(id) ON DELETE CASCADE,
    account_id BIGINT NOT NULL REFERENCES account(id) ON DELETE CASCADE,
    position   SMALLINT NOT NULL CHECK (position BETWEEN 0 AND 11),
    joined_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (party_id, account_id),
    UNIQUE (account_id),
    UNIQUE (party_id, position)
);

CREATE INDEX party_group_member_account_idx ON party_group_member (account_id);
