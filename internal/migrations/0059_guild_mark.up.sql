-- Guild marks are legacy 16x12 24-bit BMP payloads. The public HTTP endpoint
-- emits these bytes directly; Base64 is used only at the authenticated API edge.
ALTER TABLE guild ADD COLUMN mark_bmp BYTEA;
ALTER TABLE guild ADD COLUMN mark_updated_at TIMESTAMPTZ;
