-- Complete the durable projection of the 7.69 STRUCT_MOBExtra. This migration
-- is additive: it preserves migrated characters and introduces explicit names
-- for every gameplay field that must survive reconnects.
ALTER TABLE account
  ADD COLUMN revision BIGINT NOT NULL DEFAULT 1,
  ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT now();

ALTER TABLE character
  ADD COLUMN mortal_face SMALLINT NOT NULL DEFAULT 0,
  ADD COLUMN mortal_newbie_quest SMALLINT NOT NULL DEFAULT 0,
  ADD COLUMN mortal_molar_gargula SMALLINT NOT NULL DEFAULT 0,
  ADD COLUMN mortal_pilula_orc SMALLINT NOT NULL DEFAULT 0,
  ADD COLUMN mortal_training SMALLINT NOT NULL DEFAULT 0,
  ADD COLUMN arch_mortal_slot SMALLINT NOT NULL DEFAULT -1,
  ADD COLUMN arch_mortal_level SMALLINT NOT NULL DEFAULT 0,
  ADD COLUMN arch_level_355 BOOLEAN NOT NULL DEFAULT FALSE,
  ADD COLUMN arch_level_370 BOOLEAN NOT NULL DEFAULT FALSE,
  ADD COLUMN arch_cristal_quest SMALLINT NOT NULL DEFAULT 0,
  ADD COLUMN celestial_arch_level SMALLINT NOT NULL DEFAULT 0,
  ADD COLUMN celestial_original_level SMALLINT NOT NULL DEFAULT 0,
  ADD COLUMN subcelestial_original_level SMALLINT NOT NULL DEFAULT 0,
  ADD COLUMN subcelestial_bonus_120 BOOLEAN NOT NULL DEFAULT FALSE,
  ADD COLUMN subcelestial_bonus_150 BOOLEAN NOT NULL DEFAULT FALSE,
  ADD COLUMN subcelestial_bonus_180 BOOLEAN NOT NULL DEFAULT FALSE,
  ADD COLUMN subcelestial_bonus_200 BOOLEAN NOT NULL DEFAULT FALSE,
  ADD COLUMN celestial_arcana SMALLINT NOT NULL DEFAULT 0,
  ADD COLUMN celestial_reset_count SMALLINT NOT NULL DEFAULT 0,
  ADD COLUMN nightmare_tickets INTEGER NOT NULL DEFAULT 0 CHECK (nightmare_tickets >= 0),
  ADD COLUMN nightmare_ticket_issued_at TIMESTAMPTZ,
  ADD COLUMN kefra_tickets INTEGER NOT NULL DEFAULT 0 CHECK (kefra_tickets >= 0),
  ADD COLUMN last_guild_penalty_at TIMESTAMPTZ,
  ADD COLUMN kersef_bonus_seconds INTEGER NOT NULL DEFAULT 0 CHECK (kersef_bonus_seconds >= 0),
  ADD COLUMN held_exp BIGINT NOT NULL DEFAULT 0 CHECK (held_exp >= 0),
  ADD COLUMN daily_exp BIGINT NOT NULL DEFAULT 0 CHECK (daily_exp >= 0),
  ADD COLUMN daily_exp_day SMALLINT NOT NULL DEFAULT 0,
  ADD COLUMN donate_last_at TIMESTAMPTZ,
  ADD COLUMN donate_count INTEGER NOT NULL DEFAULT 0 CHECK (donate_count >= 0),
  ADD COLUMN revision BIGINT NOT NULL DEFAULT 1,
  ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT now();

-- SaveCelestial[2] stores whole alternate-form snapshots. It is deliberately
-- normalized instead of becoming opaque bytes or dozens of nullable columns.
CREATE TABLE character_transformation_snapshot (
  character_id BIGINT NOT NULL REFERENCES character(id) ON DELETE CASCADE,
  form_slot SMALLINT NOT NULL CHECK (form_slot BETWEEN 0 AND 1),
  class SMALLINT NOT NULL DEFAULT 0,
  exp BIGINT NOT NULL DEFAULT 0,
  save_x SMALLINT NOT NULL DEFAULT 0,
  save_y SMALLINT NOT NULL DEFAULT 0,
  base_score JSONB NOT NULL DEFAULT '{}'::jsonb,
  learned_skill INTEGER NOT NULL DEFAULT 0,
  sec_learned_skill INTEGER NOT NULL DEFAULT 0,
  score_bonus INTEGER NOT NULL DEFAULT 0,
  special_bonus INTEGER NOT NULL DEFAULT 0,
  skill_bonus INTEGER NOT NULL DEFAULT 0,
  skill_bar SMALLINT[] NOT NULL DEFAULT '{}',
  short_skill SMALLINT[] NOT NULL DEFAULT '{}',
  soul SMALLINT NOT NULL DEFAULT 0,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (character_id, form_slot)
);

CREATE OR REPLACE FUNCTION touch_account_revision() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  NEW.revision := OLD.revision + 1;
  NEW.updated_at := now();
  RETURN NEW;
END $$;
CREATE TRIGGER account_touch_revision BEFORE UPDATE ON account FOR EACH ROW EXECUTE FUNCTION touch_account_revision();

CREATE OR REPLACE FUNCTION touch_character_revision() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  NEW.revision := OLD.revision + 1;
  NEW.updated_at := now();
  RETURN NEW;
END $$;
CREATE TRIGGER character_touch_revision BEFORE UPDATE ON character FOR EACH ROW EXECUTE FUNCTION touch_character_revision();

CREATE OR REPLACE FUNCTION touch_character_from_child() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE character_key BIGINT;
BEGIN
  IF TG_OP = 'DELETE' THEN
    character_key := OLD.character_id;
  ELSE
    character_key := NEW.character_id;
  END IF;
  IF character_key IS NOT NULL THEN
    UPDATE character SET updated_at = now() WHERE id = character_key;
  END IF;
  IF TG_OP = 'DELETE' THEN
    RETURN OLD;
  END IF;
  RETURN NEW;
END $$;
CREATE TRIGGER item_touch_character_revision AFTER INSERT OR UPDATE OR DELETE ON item FOR EACH ROW EXECUTE FUNCTION touch_character_from_child();
CREATE TRIGGER affect_touch_character_revision AFTER INSERT OR UPDATE OR DELETE ON affect FOR EACH ROW EXECUTE FUNCTION touch_character_from_child();
CREATE TRIGGER character_aux_touch_character_revision AFTER INSERT OR UPDATE OR DELETE ON character_aux_state FOR EACH ROW EXECUTE FUNCTION touch_character_from_child();
CREATE TRIGGER character_quest_runtime_touch_character_revision AFTER INSERT OR UPDATE OR DELETE ON character_quest_runtime FOR EACH ROW EXECUTE FUNCTION touch_character_from_child();
