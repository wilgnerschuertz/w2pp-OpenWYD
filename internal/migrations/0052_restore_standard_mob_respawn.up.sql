-- Restore the standard monster respawn cadence. Migration 0040 accidentally
-- published a 500ms delay, which is effectively immediate at the 1s AI timer.
UPDATE mob_template_stat
SET respawn_delay_ms = 15000,
    updated_at = now();
