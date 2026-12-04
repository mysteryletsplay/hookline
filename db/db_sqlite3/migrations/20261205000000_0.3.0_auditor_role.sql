-- +goose Up
-- SQL in section 'Up' is executed when this migration is applied
--
-- A read-only role for people who review campaigns and results of their
-- organization without being able to change anything. It only holds
-- view_objects; every write needs modify_objects. Ported from Gophish-NG.
INSERT INTO "roles" ("slug", "name", "description")
VALUES ('auditor', 'Auditor', 'Read-only access to the campaigns, results and reports of the organization');

INSERT INTO "role_permissions" ("role_id", "permission_id")
SELECT r."id", p."id" FROM "roles" r, "permissions" p
WHERE r."slug" = 'auditor' AND p."slug" = 'view_objects';

-- +goose Down
-- SQL section 'Down' is executed when this migration is rolled back
--
-- An account that still has the auditor role is deliberately left with a
-- role that no longer exists, and therefore without any permission, rather
-- than being moved to a role that can write.
DELETE FROM "role_permissions" WHERE "role_id" = (SELECT "id" FROM "roles" WHERE "slug" = 'auditor');
DELETE FROM "roles" WHERE "slug" = 'auditor';
