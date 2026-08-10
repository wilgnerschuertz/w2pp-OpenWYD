CREATE TABLE skill_definition (
    skill_index INTEGER PRIMARY KEY CHECK (skill_index >= 0 AND skill_index < 248),
    skill_point INTEGER NOT NULL, target_type INTEGER NOT NULL, mana_spent INTEGER NOT NULL,
    delay INTEGER NOT NULL, range INTEGER NOT NULL, instance_type INTEGER NOT NULL,
    instance_value INTEGER NOT NULL, tick_type INTEGER NOT NULL, tick_value INTEGER NOT NULL,
    affect_type INTEGER NOT NULL, affect_value INTEGER NOT NULL, affect_time INTEGER NOT NULL,
    instance_attribute INTEGER NOT NULL, tick_attribute INTEGER NOT NULL, aggressive INTEGER NOT NULL,
    max_target INTEGER NOT NULL, party_wide INTEGER NOT NULL, affect_resist INTEGER NOT NULL,
    passive INTEGER NOT NULL, name TEXT NOT NULL
);
