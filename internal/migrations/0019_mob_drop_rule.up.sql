CREATE TABLE mob_drop_rule (
    template_name TEXT NOT NULL,
    slot SMALLINT NOT NULL CHECK (slot BETWEEN 0 AND 63),
    item_index INTEGER NOT NULL CHECK (item_index > 0),
    eff1 SMALLINT NOT NULL DEFAULT 0, effv1 SMALLINT NOT NULL DEFAULT 0,
    eff2 SMALLINT NOT NULL DEFAULT 0, effv2 SMALLINT NOT NULL DEFAULT 0,
    eff3 SMALLINT NOT NULL DEFAULT 0, effv3 SMALLINT NOT NULL DEFAULT 0,
    rate_divisor INTEGER NOT NULL CHECK (rate_divisor > 0),
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (template_name, slot)
);
CREATE INDEX mob_drop_rule_template_idx ON mob_drop_rule(template_name) WHERE enabled;
