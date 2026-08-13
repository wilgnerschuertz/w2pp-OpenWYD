-- The original Global rows are restored by reimporting the canonical ItemList.
UPDATE npc_config_meta SET version = version + 1 WHERE id = TRUE;
