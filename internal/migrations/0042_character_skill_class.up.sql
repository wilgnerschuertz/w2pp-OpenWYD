-- class remains the body/visual class carried by STRUCT_MOB and the client.
-- skill_class owns the learnable skill tree and class-specific combat rules.
-- Existing characters preserve their behaviour by starting with the same value.
ALTER TABLE character
    ADD COLUMN skill_class SMALLINT;

UPDATE character
SET skill_class = class
WHERE skill_class IS NULL;

ALTER TABLE character
    ALTER COLUMN skill_class SET NOT NULL,
    ALTER COLUMN skill_class SET DEFAULT 0,
    ADD CONSTRAINT character_skill_class_range CHECK (skill_class BETWEEN 0 AND 3);
