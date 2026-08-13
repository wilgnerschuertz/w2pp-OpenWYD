DROP TRIGGER IF EXISTS character_quest_runtime_touch_character_revision ON character_quest_runtime;
DROP TRIGGER IF EXISTS character_aux_touch_character_revision ON character_aux_state;
DROP TRIGGER IF EXISTS affect_touch_character_revision ON affect;
DROP TRIGGER IF EXISTS item_touch_character_revision ON item;
DROP FUNCTION IF EXISTS touch_character_from_child();
DROP TRIGGER IF EXISTS character_touch_revision ON character;
DROP FUNCTION IF EXISTS touch_character_revision();
DROP TRIGGER IF EXISTS account_touch_revision ON account;
DROP FUNCTION IF EXISTS touch_account_revision();
DROP TABLE IF EXISTS character_transformation_snapshot;
ALTER TABLE character
  DROP COLUMN IF EXISTS updated_at, DROP COLUMN IF EXISTS revision,
  DROP COLUMN IF EXISTS donate_count, DROP COLUMN IF EXISTS donate_last_at,
  DROP COLUMN IF EXISTS daily_exp_day, DROP COLUMN IF EXISTS daily_exp,
  DROP COLUMN IF EXISTS held_exp, DROP COLUMN IF EXISTS kersef_bonus_seconds,
  DROP COLUMN IF EXISTS last_guild_penalty_at, DROP COLUMN IF EXISTS kefra_tickets,
  DROP COLUMN IF EXISTS nightmare_ticket_issued_at, DROP COLUMN IF EXISTS nightmare_tickets,
  DROP COLUMN IF EXISTS celestial_reset_count, DROP COLUMN IF EXISTS celestial_arcana,
  DROP COLUMN IF EXISTS subcelestial_bonus_200, DROP COLUMN IF EXISTS subcelestial_bonus_180,
  DROP COLUMN IF EXISTS subcelestial_bonus_150, DROP COLUMN IF EXISTS subcelestial_bonus_120,
  DROP COLUMN IF EXISTS subcelestial_original_level, DROP COLUMN IF EXISTS celestial_original_level,
  DROP COLUMN IF EXISTS celestial_arch_level, DROP COLUMN IF EXISTS arch_cristal_quest,
  DROP COLUMN IF EXISTS arch_level_370, DROP COLUMN IF EXISTS arch_level_355,
  DROP COLUMN IF EXISTS arch_mortal_level, DROP COLUMN IF EXISTS arch_mortal_slot,
  DROP COLUMN IF EXISTS mortal_training, DROP COLUMN IF EXISTS mortal_pilula_orc,
  DROP COLUMN IF EXISTS mortal_molar_gargula, DROP COLUMN IF EXISTS mortal_newbie_quest,
  DROP COLUMN IF EXISTS mortal_face;
ALTER TABLE account DROP COLUMN IF EXISTS updated_at, DROP COLUMN IF EXISTS revision;
