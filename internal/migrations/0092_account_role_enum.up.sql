-- Account roles are a closed authorization boundary. An ENUM prevents typos
-- from silently creating an unprivileged or incorrectly privileged account.
DO $$
BEGIN
    CREATE TYPE account_role AS ENUM ('player', 'mod', 'developer', 'admin');
EXCEPTION
    WHEN duplicate_object THEN NULL;
END $$;

ALTER TABLE account ALTER COLUMN role DROP DEFAULT;
UPDATE account SET role = 'mod' WHERE lower(role) = 'moderator';
UPDATE account SET role = lower(role);
UPDATE account SET role = 'player' WHERE role NOT IN ('player', 'mod', 'developer', 'admin');
ALTER TABLE account
    ALTER COLUMN role TYPE account_role
    USING role::account_role;
ALTER TABLE account ALTER COLUMN role SET DEFAULT 'player'::account_role;
