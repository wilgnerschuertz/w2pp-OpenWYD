-- Global launch baseline: calmer movement and half-second monster respawns.
UPDATE mob_template_stat
SET move_interval_ms = 1000,
    respawn_delay_ms = 500,
    updated_at = now();
