-- 000017_phase3_audit_immutability.down.sql
DROP TRIGGER IF EXISTS trg_auth_events_immutable ON authentication_events;
DROP TRIGGER IF EXISTS trg_audit_logs_immutable ON audit_logs;
DROP FUNCTION IF EXISTS prevent_audit_mutation();
