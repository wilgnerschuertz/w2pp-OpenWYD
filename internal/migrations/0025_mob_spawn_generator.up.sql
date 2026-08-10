-- PostgreSQL representation of Prime's mob_generator_list and
-- mob_generator_actions. The original runtime still reads NPCGener.txt until
-- the TM DB-backed loader is enabled in a later step.
CREATE TABLE mob_spawn_generator (
    generator_id    INTEGER PRIMARY KEY,
    leader_template TEXT NOT NULL,
    follower_template TEXT NOT NULL DEFAULT '',
    minute_generate INTEGER NOT NULL DEFAULT 0,
    max_num_mob     INTEGER NOT NULL DEFAULT 0,
    min_group       INTEGER NOT NULL DEFAULT 0,
    max_group       INTEGER NOT NULL DEFAULT 0,
    formation       INTEGER NOT NULL DEFAULT 0,
    route_type      SMALLINT NOT NULL DEFAULT 0,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE mob_spawn_waypoint (
    generator_id INTEGER NOT NULL REFERENCES mob_spawn_generator(generator_id) ON DELETE CASCADE,
    waypoint     SMALLINT NOT NULL CHECK (waypoint BETWEEN 0 AND 4),
    x            SMALLINT NOT NULL DEFAULT 0,
    y            SMALLINT NOT NULL DEFAULT 0,
    range        SMALLINT NOT NULL DEFAULT 0,
    wait          SMALLINT NOT NULL DEFAULT 0,
    PRIMARY KEY (generator_id, waypoint)
);

CREATE TABLE mob_spawn_action (
    generator_id INTEGER NOT NULL REFERENCES mob_spawn_generator(generator_id) ON DELETE CASCADE,
    phase        TEXT NOT NULL CHECK (phase IN ('fight', 'die')),
    action_slot  SMALLINT NOT NULL CHECK (action_slot BETWEEN 0 AND 3),
    action       TEXT NOT NULL,
    PRIMARY KEY (generator_id, phase, action_slot)
);
