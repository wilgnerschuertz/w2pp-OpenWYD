DROP TRIGGER IF EXISTS item_audit_trigger ON item;
DROP FUNCTION IF EXISTS audit_item_change();
DROP TABLE IF EXISTS item_audit;
