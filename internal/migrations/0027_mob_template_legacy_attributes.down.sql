ALTER TABLE mob_template_stat
    DROP COLUMN IF EXISTS guild_level, DROP COLUMN IF EXISTS save_mana,
    DROP COLUMN IF EXISTS critical, DROP COLUMN IF EXISTS skill_bonus,
    DROP COLUMN IF EXISTS special_bonus, DROP COLUMN IF EXISTS magic;
