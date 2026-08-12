-- VIP is an account-scoped entitlement.  The maintained WYD.exe already
-- consumes it from MSG_UpdateEtc to enable remote teleport/cargo UI.
-- This first migration grants the existing accounts the agreed long-lived
-- entitlement. Migration 0054 later establishes the 30-day default for newly
-- created accounts and the explicit is_vip state.
ALTER TABLE account
    ADD COLUMN IF NOT EXISTS vip_until TIMESTAMPTZ NOT NULL DEFAULT TIMESTAMPTZ '2300-01-01 00:00:00+00';

UPDATE account
   SET vip_until = TIMESTAMPTZ '2300-01-01 00:00:00+00'
 WHERE vip_until < TIMESTAMPTZ '2300-01-01 00:00:00+00';
