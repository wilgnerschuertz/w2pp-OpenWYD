-- Data-only correction; 0075 is the preceding storefront definition.
UPDATE npc_config_meta SET version=version+1 WHERE id=TRUE;
