-- Standard open-world monsters respawn after five seconds. Quest and event
-- mobs keep their own configured delay through respawn_delay_ms.
UPDATE mob_template_stat
SET respawn_delay_ms = 5000,
    updated_at = now();
