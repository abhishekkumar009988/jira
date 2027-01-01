-- 000017_phase3_audit_immutability.up.sql
-- Protects audit_logs and authentication_events from mutation (append-only security trail).

CREATE OR REPLACE FUNCTION prevent_audit_mutation()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'Audit and authentication event records are immutable and cannot be %d', lower(TG_OP);
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_audit_logs_immutable ON audit_logs;
CREATE TRIGGER trg_audit_logs_immutable
    BEFORE UPDATE OR DELETE ON audit_logs
    FOR EACH ROW EXECUTE FUNCTION prevent_audit_mutation();

DROP TRIGGER IF EXISTS trg_auth_events_immutable ON authentication_events;
CREATE TRIGGER trg_auth_events_immutable
    BEFORE UPDATE OR DELETE ON authentication_events
    FOR EACH ROW EXECUTE FUNCTION prevent_audit_mutation();
