-- 000014_phase3_auth_identity.down.sql
DROP TABLE IF EXISTS authentication_events;
DROP TABLE IF EXISTS oauth_states;
DROP TABLE IF EXISTS oauth_connections;
DROP TABLE IF EXISTS webauthn_challenges;
DROP TABLE IF EXISTS webauthn_credentials;
DROP TABLE IF EXISTS recovery_codes;
DROP TABLE IF EXISTS mfa_challenges;
DROP TABLE IF EXISTS mfa_factors;
DROP TABLE IF EXISTS authentication_sessions;
DROP TABLE IF EXISTS user_devices;
DROP TABLE IF EXISTS password_reset_challenges;
DROP TABLE IF EXISTS email_verifications;
DROP TABLE IF EXISTS password_credentials;
DROP TABLE IF EXISTS user_identities;
DROP TABLE IF EXISTS email_addresses;

ALTER TABLE users
    DROP COLUMN IF EXISTS terms_accepted_at,
    DROP COLUMN IF EXISTS mfa_enabled,
    DROP COLUMN IF EXISTS locked_until,
    DROP COLUMN IF EXISTS failed_login_count,
    DROP COLUMN IF EXISTS last_login_at,
    DROP COLUMN IF EXISTS account_status,
    DROP COLUMN IF EXISTS country,
    DROP COLUMN IF EXISTS timezone,
    DROP COLUMN IF EXISTS preferred_language,
    DROP COLUMN IF EXISTS phone,
    DROP COLUMN IF EXISTS email_verified_at;
