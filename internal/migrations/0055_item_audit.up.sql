-- Item lifecycle audit. The item table is the canonical persisted ownership
-- record, so auditing it at the database boundary covers every server path and
-- cannot be bypassed by a forged client packet.
CREATE TABLE item_audit (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    txid BIGINT NOT NULL DEFAULT txid_current(),
    action TEXT NOT NULL CHECK (action IN ('insert', 'update', 'delete')),
    item_id BIGINT,
    old_item JSONB,
    new_item JSONB,
    CHECK (old_item IS NOT NULL OR new_item IS NOT NULL)
);

CREATE INDEX item_audit_occurred_at_idx ON item_audit (occurred_at DESC);
CREATE INDEX item_audit_item_id_idx ON item_audit (item_id);
CREATE INDEX item_audit_txid_idx ON item_audit (txid);

CREATE OR REPLACE FUNCTION audit_item_change() RETURNS trigger AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        INSERT INTO item_audit(action, item_id, new_item)
        VALUES ('insert', NEW.id, to_jsonb(NEW));
        RETURN NEW;
    ELSIF TG_OP = 'UPDATE' THEN
        INSERT INTO item_audit(action, item_id, old_item, new_item)
        VALUES ('update', NEW.id, to_jsonb(OLD), to_jsonb(NEW));
        RETURN NEW;
    END IF;
    INSERT INTO item_audit(action, item_id, old_item)
    VALUES ('delete', OLD.id, to_jsonb(OLD));
    RETURN OLD;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER item_audit_trigger
AFTER INSERT OR UPDATE OR DELETE ON item
FOR EACH ROW EXECUTE FUNCTION audit_item_change();
