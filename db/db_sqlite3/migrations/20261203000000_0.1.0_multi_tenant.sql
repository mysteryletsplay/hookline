-- +goose Up
-- SQL in section 'Up' is executed when this migration is applied

-- Organizations are the top level of HookLine's multi-tenant hierarchy:
-- Organization > User > Campaign/Group/Template/Page/SendingProfile.
CREATE TABLE "organizations" (
    "id"            INTEGER PRIMARY KEY AUTOINCREMENT,
    "name"          VARCHAR(255) NOT NULL,
    "slug"          VARCHAR(255) NOT NULL UNIQUE,
    "created_date"  DATETIME,
    "modified_date" DATETIME
);

ALTER TABLE "users" ADD COLUMN "organization_id" INTEGER;

-- Create a default organization and backfill every existing user into it,
-- so that upgrading a pre-existing single-tenant database never leaves a
-- user without a tenant.
INSERT INTO "organizations" ("name", "slug", "created_date", "modified_date")
VALUES ("Default Organization", "default", CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

UPDATE "users" SET "organization_id" = (
    SELECT "id" FROM "organizations" WHERE "slug" = "default"
) WHERE "organization_id" IS NULL;

-- Super Admin is a new, global role: in addition to everything an Org
-- Admin can do, it can manage every organization (create, rename, delete,
-- and act across organizations it does not itself belong to).
INSERT INTO "roles" ("slug", "name", "description")
VALUES ("super_admin", "Super Admin", "Can manage every organization and everything within them");

INSERT INTO "permissions" ("slug", "name", "description")
VALUES ("manage_organizations", "Manage Organizations", "Create, modify, and delete organizations; act across organizations");

-- Grant Super Admin every permission that exists today (view_objects,
-- modify_objects, modify_system, manage_organizations), so it is always a
-- strict superset of the Admin (org admin) role. The pre-existing "admin"
-- role intentionally does NOT gain manage_organizations here; it remains
-- scoped to a single organization.
INSERT INTO "role_permissions" ("role_id", "permission_id")
SELECT (SELECT "id" FROM "roles" WHERE "slug" = "super_admin"), "id" FROM "permissions";

-- +goose Down
-- SQL section 'Down' is executed when this migration is rolled back
DELETE FROM "role_permissions" WHERE "role_id" = (SELECT "id" FROM "roles" WHERE "slug" = "super_admin");
DELETE FROM "permissions" WHERE "slug" = "manage_organizations";
DELETE FROM "roles" WHERE "slug" = "super_admin";
DROP TABLE "organizations";
