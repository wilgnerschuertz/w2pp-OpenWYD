-- System catalog imports have no human moderator. Preserve the audit entry but
-- represent that actor as NULL instead of fabricating an account reference.
ALTER TABLE npc_audit ALTER COLUMN account_id DROP NOT NULL;
