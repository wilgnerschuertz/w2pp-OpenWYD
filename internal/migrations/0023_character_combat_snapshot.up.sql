-- CurrentScore combat fields are persisted alongside the character so the
-- relational record remains an immediately useful projection after gear changes.
ALTER TABLE character ADD COLUMN IF NOT EXISTS ac INTEGER NOT NULL DEFAULT 0;
ALTER TABLE character ADD COLUMN IF NOT EXISTS damage INTEGER NOT NULL DEFAULT 0;
