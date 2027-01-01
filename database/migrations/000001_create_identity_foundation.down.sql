DROP TABLE IF EXISTS role_permissions;
DROP TABLE IF EXISTS permissions;
DROP TABLE IF EXISTS roles;
ALTER TABLE IF EXISTS organizations DROP CONSTRAINT IF EXISTS fk_organizations_deleted_by;
ALTER TABLE IF EXISTS users DROP CONSTRAINT IF EXISTS fk_users_deleted_by;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS organizations;
DROP FUNCTION IF EXISTS set_updated_at();
